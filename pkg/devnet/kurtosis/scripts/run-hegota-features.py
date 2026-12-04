#!/usr/bin/env python3
"""Exercise selected Hegota features on actual two-pair independent Heze devnets.

Only public keys 1/2 are used. Both native ELs execute real CL payloads. An
optional profile selects existing fork rules in test genesis, never a new rule.
"""
import argparse
from collections import Counter
from contextlib import ExitStack
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import time
from urllib.error import HTTPError
from uuid import uuid4

ROOT = Path(__file__).resolve().parents[4]
SCRIPTS = Path(__file__).resolve().parent


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


external = load("feature_external_heze", ROOT / "tools/hegota/run_external_heze.py")
confirmation = load("feature_transaction_confirmation", ROOT / "tools/hegota/transaction_confirmation.py")
genesis = load("feature_genesis", SCRIPTS / "hegota_feature_genesis.py")
base, network = external.base, external.focil
KEY1, KEY2 = "0x" + "0" * 63 + "1", "0x" + "0" * 63 + "2"


def need(condition, message):
    if not condition:
        raise ValueError(message)


def profile_text(profile, manifest):
    need(profile in genesis.PROFILES, "unknown private profile")
    text = external.private_profile()
    need(text.count("eth2030:frame-control") == 2, "unexpected EL profile layout")
    text = text.replace("eth2030:frame-control", "eth2030:feature-" + profile)
    lines = text.splitlines()
    indices = [i for i, line in enumerate(lines) if "additional_preloaded_contracts:" in line]
    need(len(indices) == 1, "missing/ambiguous fixture allocation")
    i = indices[0]
    prefix, allocation = lines[i].split("additional_preloaded_contracts:", 1)
    accounts = json.loads(allocation)
    # These explicit ordinary deployments are test fixtures, not predeploys
    # introduced by activating the EIPs.
    accounts.update(manifest["accounts"])
    lines[i] = prefix + "additional_preloaded_contracts: " + json.dumps(accounts)
    text = "\n".join(lines) + "\n"
    flag = {"local-v1": "--experimental-frame-paymaster-v1",
            "pr12041": "--experimental-frame-paymaster-12041"}.get(profile)
    if flag:
        need(text.count('"--rpc.allow-insecure"') == 2, "missing private RPC marker")
        text = text.replace('"--rpc.allow-insecure"', '"--rpc.allow-insecure", "' + flag + '"')
    return text


def statuses(case, profile):
    if case == "paid-revert":
        return [1, 1, 0]
    if case in ("atomic-revert", "assert-revert"):
        return [1, 1, 0, 2]
    if case == "adopt" and profile != "extensions":
        return [1, 0]
    return None


def check_receipt(receipt, block, signed, profile):
    need(isinstance(receipt, dict) and receipt.get("type") == "0x6", "missing canonical Frame receipt")
    need(receipt.get("transactionHash", "").lower() == signed["transaction"].lower(), "foreign receipt")
    need(block and block["hash"] == receipt["blockHash"], "receipt not bound to canonical block")
    need(block["transactions"] == [signed["transaction"]], "fee accounting requires one fixture per payload")
    frames = receipt.get("frameResults")
    count = 4 if signed["case"] in ("atomic-revert", "assert-revert") else 3 if signed["case"] in ("sponsored-store", "paid-revert", "expiry", "recent-root", "assert-events") else 2
    need(isinstance(frames, list) and len(frames) == count, "empty/incomplete frame results")
    actual = [int(frame["status"], 16) for frame in frames]
    expected = statuses(signed["case"], profile) or [1] * len(frames)
    need(actual == expected, "unexpected frame outcomes: " + str(actual))
    need(receipt["status"] == ("0x0" if 0 in actual else "0x1"), "aggregate reporting disagrees with frame failure")
    need(int(receipt["gasUsed"], 16) > 0, "missing paid inclusion")
    if signed["case"] in ("store", "sponsored-store", "expiry", "recent-root", "assert-events", "keyed-store", "single-use"):
        logs = receipt.get("logs")
        need(isinstance(logs, list) and len(logs) == 1, "application event missing or duplicated")
        need(logs[0]["address"].lower() == "0x0000000000000000000000000000000000007400" and int(logs[0]["data"], 16) == signed.get("value", 42), "wrong application event")
    else:
        need(receipt.get("logs") == [], "unrelated or reverted application logs leaked")
    if signed["case"] in ("atomic-revert", "assert-revert"):
        need(not receipt.get("logs"), "rolled-back body logs leaked")
        need(int(frames[1]["stateGasUsed"], 16) == 0, "rolled-back state gas retained")
        need(int(frames[-1]["gasUsed"], 16) == 0 and int(frames[-1]["stateGasUsed"], 16) == 0,
             "skipped frame consumed gas")
    return frames


def readback(rpc, signed, profile, manifest):
    receipt = network.rpc(rpc, "eth_getTransactionReceipt", signed["transaction"])
    if not receipt:
        return None
    at = receipt["blockNumber"]
    parent = hex(int(at, 16) - 1)
    block = network.rpc(rpc, "eth_getBlockByNumber", at, False)
    check_receipt(receipt, block, signed, profile)
    case = signed["case"]
    sponsor = case in ("sponsored-store", "paid-revert")
    payer = manifest["paymaster"] if sponsor and profile in ("local-v1", "pr12041") else manifest["sponsor"] if sponsor else manifest["sender"]
    result = {"receipt": receipt, "block": block, "state_root": block["stateRoot"], "timestamp": block["timestamp"]}
    result["payer_balances"] = [str(int(network.rpc(rpc, "eth_getBalance", payer, height), 16)) for height in (parent, at)]
    result["charge"] = str(int(receipt["gasUsed"], 16) * (int(block["baseFeePerGas"], 16) + 1000000000))
    result["sender_nonces"] = [int(network.rpc(rpc, "eth_getTransactionCount", manifest["sender"], height), 16) for height in (parent, at)]
    result["sender_balances"] = [network.rpc(rpc, "eth_getBalance", manifest["sender"], height) for height in (parent, at)]
    result["application_storage"] = [str(int(network.rpc(rpc, "eth_getStorageAt", manifest["store"], "0x0", height), 16)) for height in (parent, at)]
    if case in ("paid-revert", "atomic-revert"):
        result["reverter_storage"] = [network.rpc(rpc, "eth_getStorageAt", manifest["reverter"], "0x0", height) for height in (parent, at)]
    if case == "recover":
        result["recovered"] = network.rpc(rpc, "eth_getStorageAt", manifest["recoverer"], "0x0", at)
    if case == "adopt":
        result["adopter_codes"] = [network.rpc(rpc, "eth_getCode", manifest["adopter"], height) for height in (parent, at)]
        result["adopter_storage"] = [network.rpc(rpc, "eth_getStorageAt", manifest["adopter"], "0x0", height) for height in (parent, at)]
    if case in ("keyed-store", "single-use"):
        keys = ("17", "18") if case == "single-use" else ("7", "8")
        result["nonce_words"] = [network.rpc(rpc, "eth_getStorageAt", manifest["nonce_manager"], manifest["nonce_slots"][key], at) for key in keys]
    validate_readback(result, signed, profile, manifest)
    return result


def validate_readback(read, signed, profile, manifest):
    """Apply the same state/fee rules to live RPC and independently saved artifacts."""
    receipt, block, case = read["receipt"], read["block"], signed["case"]
    check_receipt(receipt, block, signed, profile)
    need(block["number"] == receipt["blockNumber"] and int(block["number"], 16) > 0,
         "receipt height is not the captured canonical block")
    need(read["state_root"] == block["stateRoot"] and read["timestamp"] == block["timestamp"], "foreign root or timestamp")
    sponsor = case in ("sponsored-store", "paid-revert")
    payer = manifest["paymaster"] if sponsor and profile in ("local-v1", "pr12041") else manifest["sponsor"] if sponsor else manifest["sender"]
    need(receipt.get("payer", "").lower() == payer.lower(), "wrong gas payer")
    charge = int(receipt["gasUsed"], 16) * (int(block["baseFeePerGas"], 16) + 1000000000)
    balances = list(map(int, read["payer_balances"]))
    need(len(balances) == 2 and balances[0] - balances[1] == int(read["charge"]) == charge > 0,
         "payer balance does not reconcile with actual charge")
    nonces, sender = read["sender_nonces"], [int(value, 16) for value in read["sender_balances"]]
    need(len(nonces) == len(sender) == 2 and nonces[1] - nonces[0] == (0 if case in ("keyed-store", "single-use") else 1), "wrong nonce domain consumed")
    need(sender[0] - sender[1] == (0 if sponsor else charge), "sender balance does not reconcile with sponsorship")
    storage = list(map(int, read["application_storage"]))
    need(len(storage) == 2, "missing parent/current storage")
    if case in ("store", "sponsored-store", "expiry", "recent-root", "assert-events", "keyed-store", "single-use"):
        need(storage[1] == signed.get("value", 42), "application storage not committed")
    else:
        need(storage[0] == storage[1], "reverted/unrelated application state changed")
    if case in ("paid-revert", "atomic-revert"):
        need([int(value, 16) for value in read["reverter_storage"]] == [manifest["reverter_initial_value"]] * 2,
             "reverting contract storage did not roll back")
    if case == "recover":
        need(int(read["recovered"], 16) == (0 if profile == "extensions" else int(manifest["coded_signer"], 16)), "wrong code-restricted recovery")
    if case == "adopt":
        codes, words = read["adopter_codes"], [int(value, 16) for value in read["adopter_storage"]]
        old_code = manifest["accounts"][manifest["adopter"]]["code"]
        need(codes == [old_code, manifest["adopted_code"] if profile == "extensions" else old_code], "wrong adoption activation")
        need(words == [0, 42 if profile == "extensions" else 0], "adopted code not visible to same-transaction self-call")
    if case in ("keyed-store", "single-use"):
        expected = 2**64 - 1 if case == "single-use" else signed["sequence"] + 1
        need([int(word, 16) for word in read["nonce_words"]] == [expected, expected], "keyed replay state not committed")


def rejected(rpcs, signed, manifest):
    before = [network.rpc(rpc, "eth_getTransactionCount", manifest["sender"], "latest") for rpc in rpcs]
    errors, observations = [], []
    for rpc in rpcs:
        response = network.fetch(rpc, {"jsonrpc": "2.0", "id": 1, "method": "eth_sendRawTransaction", "params": [signed["raw"]]})
        error = response.get("error")
        need(isinstance(error, dict) and isinstance(error.get("code"), int) and bool(error.get("message")), "invalid stimulus accepted or malformed RPC error")
        observation = {"transaction": network.rpc(rpc, "eth_getTransactionByHash", signed["transaction"]),
                       "receipt": network.rpc(rpc, "eth_getTransactionReceipt", signed["transaction"])}
        need(observation["transaction"] is None and observation["receipt"] is None, "rejected stimulus entered pool/chain")
        observations.append(observation)
        errors.append(error)
    after = [network.rpc(rpc, "eth_getTransactionCount", manifest["sender"], "latest") for rpc in rpcs]
    need(before == after, "rejected stimulus consumed nonce")
    return {"case": signed["case"], "transaction": signed["transaction"], "errors": errors, "nonce_before": before, "nonce_after": after, "peer_absence": observations,
            "both_rejected": True, "absent_from_pools_and_chain": True, "nonce_unchanged": True}


def await_both(rpcs, signed, profile, manifest):
    def equal():
        values = [readback(rpc, signed, profile, manifest) for rpc in rpcs]
        if not all(values):
            return None
        need(values[0] == values[1], "native peers disagree on receipts, roots or historical state")
        return values
    return base.wait_for(equal, 120, "fixture was not imported identically by both actual ELs")


def finality_probe(beacons, rpcs, records, genesis_time, seconds, *, provisional=False):
    last_slot = max((int(record["readback"]["timestamp"], 16) - genesis_time) // seconds for record in records)
    checkpoints = [network.fetch(cl + "/eth/v2/beacon/blocks/finalized") for cl in beacons]
    if any(item.get("execution_optimistic") is not False or item.get("finalized") is not True or int(item["data"]["message"]["slot"]) < last_slot for item in checkpoints):
        return None
    execution_heads = [network.rpc(rpc, "eth_getBlockByNumber", "finalized", False) for rpc in rpcs]
    last_number = max(int(record["readback"]["receipt"]["blockNumber"], 16) for record in records)
    if any(not head or int(head["number"], 16) < last_number for head in execution_heads):
        return None
    bindings = []
    for record in records:
        receipt = record["readback"]["receipt"]
        slot = (int(record["readback"]["timestamp"], 16) - genesis_time) // seconds
        try:
            proposals = [network.fetch(cl + f"/eth/v2/beacon/blocks/{slot}") for cl in beacons]
        except HTTPError as exc:
            # A provisional inclusion's slot can disappear on the canonical
            # branch. Only this explicit absence permits a fresh observation.
            if provisional and exc.code == 404:
                return None
            raise
        if any(proposal.get("finalized") is not True or proposal.get("execution_optimistic") is not False for proposal in proposals):
            return None
        bound = all(proposal["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["block_hash"] == receipt["blockHash"] for proposal in proposals)
        if provisional and not bound:
            return None
        need(bound, "tested execution payload is not the exact finalized beacon bid")
        for rpc in rpcs:
            block = network.rpc(rpc, "eth_getBlockByNumber", receipt["blockNumber"], False)
            if provisional and (not block or block["hash"] != receipt["blockHash"]):
                return None
            need(block and block["hash"] == receipt["blockHash"], "tested transaction was reorged out before finality")
        bindings.append({"transaction": record["signed"]["transaction"], "slot": slot, "beacon_blocks": proposals})
    return {"checkpoints": checkpoints, "execution_finalized_heads": execution_heads, "cases": bindings}


def finalized(beacons, rpcs, records, genesis_time, seconds):
    deadline = time.monotonic()+600
    while time.monotonic() < deadline:
        result = finality_probe(beacons, rpcs, records, genesis_time, seconds)
        if result is not None:
            return result
        time.sleep(2)
    raise TimeoutError("tested transactions did not reach actual non-optimistic finality")


def confirm_keyed_case(beacons, rpcs, signed, manifest, genesis_time, seconds):
    def fence(values):
        provisional = [{"signed": signed, "readback": values[0]}]
        result = finality_probe(beacons, rpcs, provisional, genesis_time, seconds, provisional=True)
        return {"confirmed": True, "scope": "independent-cl-finality", **result} if result is not None else None
    return confirmation.confirm(rpcs, signed, network.rpc, fence,
                                lambda rpc, value: readback(rpc, value, "keyed", manifest))


def restart(enclave, beacons, rpcs, records, profile, manifest, seconds):
    with ExitStack() as resume:
        for service in external.VALIDATOR_SERVICES:
            base.run("kurtosis", "service", "stop", enclave, service, timeout=75)
            resume.callback(base.run, "kurtosis", "service", "start", enclave, service, timeout=75)
        previous, since = None, time.monotonic()
        def settled():
            nonlocal previous, since
            current = external.quiescent_heads(beacons, rpcs)
            if current != previous:
                previous, since = current, time.monotonic()
            return current if current and time.monotonic() - since >= seconds else None
        before = base.wait_for(settled, 90, "pairs did not settle after stopping validators")
        base.run("kurtosis", "service", "stop", enclave, base.EL[1], timeout=75)
        base.run("kurtosis", "service", "start", enclave, base.EL[1], timeout=75)
        rpcs[1] = base.endpoint(enclave, base.EL[1], "rpc")
        base.wait_for(lambda: external.quiescent_heads(beacons, rpcs) == before, 90, "EL restart lost the verified head")
        retained = []
        for record in records:
            read = readback(rpcs[1], record["signed"], profile, manifest)
            need(read == record["readback"], "EL restart changed historical feature results")
            retained.append({"transaction": record["signed"]["transaction"], "readback": read})
        return {"before": before, "after": external.quiescent_heads(beacons, rpcs),
                "all_tested_receipts_and_state_retained": True, "live_chain_catchup_qualified": False, "retained_cases": retained}


def run_cases(enclave, fixture, frame_tool, profile, manifest, output):
    rpcs = [base.endpoint(enclave, name, "rpc") for name in base.EL]
    beacons = [base.endpoint(enclave, name, "http") for name in base.CL]
    def ready():
        heads = [network.fetch(cl + "/eth/v2/beacon/blocks/head") for cl in beacons]
        return all(head.get("version") == "heze" and head.get("execution_optimistic") is False for head in heads)
    base.wait_for(ready, 420, "both independent CLs did not activate Heze")
    need(all(int(network.rpc(rpc, "eth_chainId"), 16) == 3151908 for rpc in rpcs), "wrong fixture chain")
    need(all(int(network.rpc(rpc, "net_peerCount"), 16) == 0 for rpc in rpcs), "expected isolated EL pools")
    spec = network.fetch(beacons[0] + "/eth/v1/config/spec")["data"]
    genesis_time = int(network.fetch(beacons[0] + "/eth/v1/beacon/genesis")["data"]["genesis_time"])
    seconds = int(spec["SECONDS_PER_SLOT"])
    records, negatives = [], []
    root_slot = 0

    def signed(case, *, selected=None, sequence=None, value=42):
        nonce = int(network.rpc(rpcs[0], "eth_getTransactionCount", manifest["sender"], "latest"), 16)
        args = [str(fixture), "--profile", selected or profile, "--case", case, "--nonce", str(nonce if sequence is None else sequence),
                "--expiry", str(int(time.time()) + 300 if case != "expired" else 1), "--value", str(value), "--root-slot", str(root_slot)]
        result = json.loads(base.run(*args))
        result.update(value=value, sequence=sequence)
        return result

    names = ["store", "sponsored-store", "paid-revert", "atomic-revert", "expiry", "recover", "adopt", "publish-root", "recent-root"]
    if profile == "extensions":
        names += ["assert-events", "assert-revert"]
    if profile == "keyed":
        names += ["keyed-store", "single-use"]
    for index, case in enumerate(names):
        # A rollback must undo a value different from the existing slot. Reusing
        # 42 everywhere could conceal a missing state rollback behind valid logs.
        application_value = 42 if case == "assert-events" else 100 + index
        value = signed(case, sequence=0 if case in ("keyed-store", "single-use") else None, value=application_value)
        confirmed = None
        if profile == "keyed":
            confirmed = confirm_keyed_case(beacons, rpcs, value, manifest, genesis_time, seconds)
            peers = confirmed["peers"]
        else:
            for rpc in rpcs:
                need(network.rpc(rpc, "eth_sendRawTransaction", value["raw"]) == value["transaction"], "submission hash changed")
            peers = await_both(rpcs, value, profile, manifest)
        result = peers[0]
        records.append({"origin": "fixture", "signed": value, "readback": result, "peer_readbacks": peers})
        if confirmed is not None:
            records[-1]["confirmation"] = confirmed["confirmation"]
        (output / ("case-" + case + ".json")).write_text(json.dumps(records[-1], indent=2) + "\n")
        if case == "publish-root":
            root_slot = (int(result["timestamp"], 16) - genesis_time) // seconds
            # Public admission validates against the current head, where a
            # root published at that very slot is not recent yet (strict <).
            base.wait_for(lambda: root_is_aged(rpcs, root_slot, genesis_time, seconds), 30,
                          "published root did not age past both canonical head slots")
        print(profile, case, "actual peer execution passed", flush=True)
    for case in ("bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "expired", "wrong-root"):
        negatives.append(rejected(rpcs, signed(case), manifest))
    if profile != "keyed":
        negatives.append(rejected(rpcs, signed("keyed-store", selected="keyed", sequence=0), manifest))
    else:
        negatives.append(rejected(rpcs, signed("store", selected="base"), manifest))
        negatives.append(rejected(rpcs, signed("keyed-store", sequence=0, value=43), manifest))
        negatives.append(rejected(rpcs, signed("single-use", value=43), manifest))
        value = signed("keyed-store", sequence=1, value=44)
        confirmed = confirm_keyed_case(beacons, rpcs, value, manifest, genesis_time, seconds)
        peers = confirmed["peers"]
        records.append({"origin": "fixture", "signed": value, "readback": peers[0], "peer_readbacks": peers,
                        "confirmation": confirmed["confirmation"]})
    if profile != "extensions":
        negatives.append(rejected(rpcs, signed("assert-events"), manifest))
    if profile in ("base", "extensions"):
        negatives.append(rejected(rpcs, signed("sponsored-store", selected="pr12041"), manifest))
    if profile != "keyed":
        cli = [str(frame_tool), "--rpc", rpcs[0], "--key", KEY1, "--sponsor-key", KEY2,
               "--to", manifest["store"], "--data", "0x" + "00" * 31 + "2a", "--gas", "50000", "--state-gas", "200000"]
        if profile in ("local-v1", "pr12041"):
            cli += ["--paymaster", manifest["paymaster"]]
            if profile == "pr12041":
                cli += ["--paymaster-12041"]
        negatives.extend(cli_authorization(cli, rpcs[0], manifest["sender"], output))
        for case in ("sponsored-store", "paid-revert"):
            command = list(cli)
            if case == "paid-revert":
                command[command.index("--to") + 1] = "0x0000000000000000000000000000000000007401"
            result = subprocess.run(command + ["--sponsor-grant", "--sponsor-max-fee", "1000000000000000000"], capture_output=True, text=True, timeout=180)
            need(result.returncode == (1 if case == "paid-revert" else 0), "wrong CLI result: " + result.stderr)
            if case == "paid-revert":
                need("included and gas charged" in result.stderr, "CLI lost the paid-failure distinction")
            report = json.loads(result.stdout)
            value = {"case": case, "transaction": report["transaction"], "raw": report["raw"], "value": 42}
            peers = await_both(rpcs, value, profile, manifest)
            read = peers[0]
            need(read["receipt"] == report["receipt"], "CLI changed the actual included receipt")
            records.append({"origin": "cli", "signed": value, "readback": read, "peer_readbacks": peers, "cli_report": report,
                            "cli_exit_code": result.returncode, "cli_error": result.stderr.strip()})
    finality = finalized(beacons, rpcs, records, genesis_time, seconds)
    restarted = restart(enclave, beacons, rpcs, records, profile, manifest, seconds)
    events = external.journals(external.containers(enclave))
    for record in records:
        block_hash = record["readback"]["receipt"]["blockHash"]
        need(all(any(e.get("block_hash") == block_hash and e.get("result", {}).get("status") == "VALID" for e in peer if isinstance(e.get("result"), dict)) for peer in events), "missing independent native Engine acceptance")
    result = {"schema_version": 3 if profile == "keyed" else 2, "manifest": manifest, "profile": profile, "positive_cases": records, "negative_cases": negatives,
              "genesis_time": genesis_time, "seconds_per_slot": seconds,
              "finalized_checkpoints": finality["checkpoints"], "finalized_cases": finality["cases"],
              "execution_finalized_heads": finality["execution_finalized_heads"], "all_cases_finalized_on_both_pairs": True,
              "all_cases_actual_engine_valid_on_both_pairs": True, "restart": restarted}
    (output / "features.json").write_text(json.dumps(result, indent=2) + "\n")
    return {"positive_cases": len(records), "negative_cases": len(negatives), "all_cases_finalized_on_both_pairs": True,
            "all_cases_actual_engine_valid_on_both_pairs": True, "all_history_retained_after_el_restart": True}


def root_is_aged(rpcs, root_slot, genesis_time, seconds):
    heads = [network.rpc(rpc, "eth_getBlockByNumber", "latest", False) for rpc in rpcs]
    return all(head and (int(head["timestamp"], 16) - genesis_time) // seconds > root_slot for head in heads)


def cli_authorization(cli, rpc, sender, output):
    nonce = network.rpc(rpc, "eth_getTransactionCount", sender, "latest")
    reports, controls = {}, []
    for case, options, expected in (
        ("cli-missing-grant", ["--dry-run", "--sponsor-max-fee", "1000000000000000000"], "explicit uncompensated grant"),
        ("cli-insufficient-cap", ["--dry-run", "--sponsor-grant", "--sponsor-max-fee", "1"], "exceeds"),
    ):
        result = subprocess.run(cli + options, capture_output=True, text=True, timeout=30)
        reports[case] = {"exit_code": result.returncode, "stdout": result.stdout, "stderr": result.stderr}
        (output / "cli-authorization.json").write_text(json.dumps(reports, indent=2) + "\n")
        need(result.returncode != 0 and not result.stdout and expected in result.stderr,
             case + " did not reach the required authorization rejection: " + result.stderr)
        need(network.rpc(rpc, "eth_getTransactionCount", sender, "latest") == nonce, "unauthorized CLI consumed nonce")
        controls.append({"case": case, "rejected_before_signing": True, "nonce_unchanged": True,
                         "exit_code": result.returncode, "error": result.stderr.strip(),
                         "nonce_before": nonce, "nonce_after": network.rpc(rpc, "eth_getTransactionCount", sender, "latest")})
    return controls


def admit_keyed_confirmation(record, genesis_time, seconds):
    signed, receipt = record["signed"], record["readback"]["receipt"]
    value = record.get("confirmation", {})
    digest = hashlib.sha256(bytes.fromhex(signed["raw"][2:])).hexdigest()
    need(value.get("schema") == 1 and value.get("transaction") == signed["transaction"] and
         value.get("raw_sha256") == digest, "keyed confirmation does not bind the original signed bytes")
    events = value.get("events")
    need(isinstance(events, list) and 4 <= len(events) <= 256, "keyed confirmation observations missing")
    active, completed = [None, None], [False, False]
    for event in events:
        peer = event.get("peer")
        need(type(peer) is int and peer in (0, 1) and not completed[peer] and
             event.get("transaction") == signed["transaction"] and event.get("raw_sha256") == digest,
             "foreign, changed or post-finality confirmation event")
        kind = event.get("event")
        if kind == "included":
            need(active[peer] is None and event.get("block_hash"), "duplicate/incomplete provisional inclusion")
            active[peer] = event["block_hash"]
        elif kind == "orphaned":
            need(active[peer] is not None and active[peer] == event.get("block_hash"), "orphan without an observed inclusion")
            active[peer] = None
        elif kind == "finalized":
            need(active[peer] == event.get("block_hash") == receipt["blockHash"], "wrong finalized confirmation block")
            completed[peer] = True
        else:
            need(kind in ("submitted", "resubmitted", "submission-raced-presence") and active[peer] is None,
                 "invalid submission observation")
            if kind == "submission-raced-presence":
                error = event.get("error", {})
                need(type(error.get("code")) is int and any(word in error.get("message", "").lower()
                     for word in ("nonce", "already known")), "unexplained submission failure")
    need(all(completed), "keyed case advanced before both finality confirmations")
    fence = value.get("finality", {})
    need(fence.get("confirmed") is True and fence.get("scope") == "independent-cl-finality",
         "keyed case lacks independent CL finality")
    slot = (int(record["readback"]["timestamp"], 16)-genesis_time)//seconds
    checkpoints, heads, bindings = fence.get("checkpoints", []), fence.get("execution_finalized_heads", []), fence.get("cases", [])
    need(len(checkpoints) == len(heads) == 2 and all(c.get("execution_optimistic") is False and
         c.get("finalized") is True and int(c["data"]["message"]["slot"]) >= slot for c in checkpoints) and
         all(h and int(h["number"], 16) >= int(receipt["blockNumber"], 16) for h in heads), "keyed finality fence is stale/optimistic")
    need(len(bindings) == 1 and bindings[0].get("transaction") == signed["transaction"] and bindings[0].get("slot") == slot,
         "keyed finality fence belongs to another case")
    proposals = bindings[0].get("beacon_blocks", [])
    need(len(proposals) == 2 and all(p.get("execution_optimistic") is False and p.get("finalized") is True and
         int(p["data"]["message"]["slot"]) == slot and
         p["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["block_hash"] == receipt["blockHash"]
         for p in proposals), "keyed confirmation is not bound to both exact finalized bids")


def admit(evidence, details, engine_events, expected_profile, expected_source, expected_manifest):
    """Require complete source-bound artifacts; booleans/smoke output alone fail."""
    need(expected_profile in genesis.PROFILES and evidence.get("profile") == details.get("profile") == expected_profile, "wrong profile evidence")
    need(evidence.get("source") == expected_source and evidence.get("consensus_source") == external.CL_REVISION
         and evidence.get("package_source") == base.PACKAGE_REV, "wrong source evidence")
    need(evidence.get("result") == "pass" and evidence.get("enclave_removed") is True
         and evidence.get("public_complete") is False, "failed/incomplete/unowned qualification")
    need(details.get("schema_version") == (3 if expected_profile == "keyed" else 2) and details.get("manifest") == expected_manifest, "unqualified artifact schema or fixture manifest")
    need(evidence.get("remaining_containers") == [] and evidence.get("remaining_volumes") == [], "owned resources remain after cleanup")
    positives, negatives = details["positive_cases"], details["negative_cases"]
    required = {"store", "sponsored-store", "paid-revert", "atomic-revert", "expiry", "recover", "adopt", "publish-root", "recent-root"}
    required |= {"assert-events", "assert-revert"} if expected_profile == "extensions" else {"keyed-store", "single-use"} if expected_profile == "keyed" else set()
    need(required == {record["signed"]["case"] for record in positives}, "required positive feature omitted or unselected")
    need(len(positives) == (12 if expected_profile == "keyed" else 13 if expected_profile == "extensions" else 11), "missing/duplicate positive occurrence")
    wanted = Counter(("fixture", case, 0 if case == "keyed-store" else None) for case in required)
    if expected_profile == "keyed":
        wanted[("fixture", "keyed-store", 1)] += 1
    else:
        wanted.update(("cli", case, None) for case in ("sponsored-store", "paid-revert"))
    actual = Counter((record.get("origin"), record["signed"]["case"], record["signed"].get("sequence") if record["signed"]["case"] == "keyed-store" else None) for record in positives)
    need(actual == wanted, "required fixture/CLI scenario or keyed successor substituted")
    hashes = [record["signed"]["transaction"] for record in positives]
    need(len(set(hashes)) == len(hashes), "replayed evidence counted twice")
    need(len(engine_events) == 2, "missing actual peer Engine journals")
    for record in positives:
        signed, read = record["signed"], record["readback"]
        validate_readback(read, signed, expected_profile, expected_manifest)
        peers = record["peer_readbacks"]
        need(len(peers) == 2 and all(peer == read for peer in peers), "missing/divergent saved peer readbacks")
        if expected_profile == "keyed":
            admit_keyed_confirmation(record, details["genesis_time"], details["seconds_per_slot"])
        need((record["origin"] == "cli") == ("cli_report" in record), "CLI origin does not match actual report")
        block_hash = read["receipt"]["blockHash"]
        need(all(any(event.get("method") == "engine_newPayloadV6" and event.get("block_hash") == block_hash
                     and isinstance(event.get("result"), dict) and event["result"].get("status") == "VALID"
                     and event["result"].get("inclusionListSatisfied") is True for event in peer) for peer in engine_events),
             "native VALID/satisfied response missing from an actual peer journal")
    need(details.get("all_cases_finalized_on_both_pairs") is True, "feature finality missing")
    checkpoints = details["finalized_checkpoints"]
    last_slot = max((int(record["readback"]["timestamp"], 16) - details["genesis_time"]) // details["seconds_per_slot"] for record in positives)
    need(len(checkpoints) == 2 and all(item.get("execution_optimistic") is False and item.get("finalized") is True
         and int(item["data"]["message"]["slot"]) >= last_slot for item in checkpoints), "unfinalized/optimistic or stale peer checkpoint")
    heads = details["execution_finalized_heads"]
    need(len(heads) == 2 and all(head and int(head["number"], 16) >= max(int(record["readback"]["receipt"]["blockNumber"], 16) for record in positives) for head in heads), "execution finality does not cover the tested payloads")
    bindings = details["finalized_cases"]
    need(len(bindings) == len(positives) and {item["transaction"] for item in bindings} == set(hashes), "missing/duplicate exact finalized payload bindings")
    by_hash = {record["signed"]["transaction"]: record for record in positives}
    for item in bindings:
        record = by_hash[item["transaction"]]
        wanted_slot = (int(record["readback"]["timestamp"], 16) - details["genesis_time"]) // details["seconds_per_slot"]
        proposals = item["beacon_blocks"]
        need(item["slot"] == wanted_slot and len(proposals) == 2 and all(proposal.get("execution_optimistic") is False and proposal.get("finalized") is True
             and int(proposal["data"]["message"]["slot"]) == wanted_slot
             and proposal["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["block_hash"] == record["readback"]["receipt"]["blockHash"] for proposal in proposals),
             "tested payload is not bound to both exact finalized beacon bids")
    required_negative = {"bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "expired", "wrong-root"}
    required_negative |= {"store", "keyed-store", "single-use", "assert-events"} if expected_profile == "keyed" else {"keyed-store", "cli-missing-grant", "cli-insufficient-cap"}
    if expected_profile != "extensions":
        required_negative.add("assert-events")
    if expected_profile in ("base", "extensions"):
        required_negative.add("sponsored-store")
    need({record["case"] for record in negatives} == required_negative and len(negatives) == len(required_negative), "missing/duplicate negative feature")
    for record in negatives:
        need(record.get("nonce_unchanged") is True and record["nonce_before"] == record["nonce_after"], "rejected feature changed nonce")
        if record["case"].startswith("cli-"):
            need(record.get("rejected_before_signing") is True and record.get("exit_code", 0) != 0
                 and ("explicit uncompensated grant" if record["case"] == "cli-missing-grant" else "exceeds") in record.get("error", ""), "CLI authorization control missing")
        else:
            need(len(record["nonce_before"]) == 2 and record["peer_absence"] == [{"transaction": None, "receipt": None}] * 2,
                 "missing raw peer rejection observations")
            need(record.get("both_rejected") is True and record.get("absent_from_pools_and_chain") is True
                 and len(record["errors"]) == 2 and all(isinstance(e.get("code"), int) and e.get("message") for e in record["errors"]), "missing independent rejection")
    restart = details["restart"]
    need(restart.get("before") and restart.get("before") == restart.get("after")
         and restart.get("all_tested_receipts_and_state_retained") is True
         and restart.get("live_chain_catchup_qualified") is False, "restart lost history or overclaimed isolation scope")
    retained = restart["retained_cases"]
    need(len(retained) == len(positives) and {item["transaction"] for item in retained} == set(hashes)
         and all(item["readback"] == by_hash[item["transaction"]]["readback"] for item in retained), "restart did not retain every raw historical readback")
    if expected_profile != "keyed":
        cli = [record for record in positives if "cli_report" in record]
        need(len(cli) == 2, "missing real CLI submissions")
        for record in cli:
            failed = record["signed"]["case"] == "paid-revert"
            need(record.get("cli_exit_code") == (1 if failed else 0), "wrong paid-failure CLI exit")
            need(record["cli_report"]["receipt"] == record["readback"]["receipt"], "lost CLI receipt")
            if failed:
                need("included and gas charged" in record["cli_error"], "lost paid-failure explanation")
    return {"result": "pass", "profile": expected_profile, "positive_cases": len(positives), "negative_cases": len(negatives)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profile", choices=genesis.PROFILES, required=True)
    parser.add_argument("--package", type=Path, required=True)
    parser.add_argument("--fixture-tool", type=Path, required=True)
    parser.add_argument("--frame-tool", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    package, output = args.package.resolve(), args.output.resolve()
    need(base.run("git", "-C", str(package), "rev-parse", "HEAD") == base.PACKAGE_REV, "unqualified network package")
    base.run("git", "-C", str(package), "diff", "--quiet", "HEAD")
    need(not base.enclave_networks(), "another devnet enclave is active")
    output.mkdir(parents=True, exist_ok=False)
    fixture, frame_tool = args.fixture_tool.resolve(), args.frame_tool.resolve()
    manifest = json.loads(base.run(str(fixture), "--profile", args.profile, "--manifest"))
    profile = output / "private-profile.yaml"
    profile.write_text(profile_text(args.profile, manifest))
    enclave = "hegota-features-" + uuid4().hex[:8]
    was_running = base.engine_running()
    signal.signal(signal.SIGTERM, base.interrupt)
    evidence = {"source": base.run("git", "-C", str(ROOT), "rev-parse", "HEAD"), "profile": args.profile,
                "consensus_source": external.CL_REVISION, "package_source": base.PACKAGE_REV,
                "profile_sha256": hashlib.sha256(profile.read_bytes()).hexdigest(), "enclave": enclave,
                "public_complete": False, "scope": "selected private profiles; unresolved composition and release gates remain open"}
    try:
        for image, field, expected in (("eth2030:feature-" + args.profile, "commit", evidence["source"]),
                                       ("eth2030cl:frame-control", "source_commit", external.CL_REVISION)):
            need(base.run("docker", "image", "inspect", image, "--format", '{{index .Config.Labels "' + field + '"}}') == expected, "wrong source image")
        need(base.run("docker", "image", "inspect", "eth2030:feature-" + args.profile, "--format", '{{index .Config.Labels "feature_profile"}}') == args.profile, "wrong feature image")
        with (output / "launch.log").open("w") as log:
            base.run_job(["kurtosis", "run", str(package), "--args-file", str(profile), "--enclave", enclave], log, 600, env=dict(os.environ))
        evidence["enclave_id"] = base.enclave_id("kt-" + enclave)
        evidence["nodes"] = base.collect_images(enclave)
        evidence["features"] = run_cases(enclave, fixture, frame_tool, args.profile, manifest, output)
        evidence["result"] = "pass"
    except BaseException as error:
        evidence["result"] = "fail"
        evidence["error"] = type(error).__name__ + ": " + str(error)
        raise
    finally:
        try:
            evidence["service_log_errors"] = external.retain_service_logs(enclave, evidence.get("nodes", {}), output)
            if "enclave_id" in evidence:
                for i, events in enumerate(external.journals(external.containers(enclave))):
                    (output / f"engine-{i}.json").write_text(json.dumps(events) + "\n")
        finally:
            try:
                base.cleanup(enclave, evidence, was_running)
            finally:
                (output / "evidence.json").write_text(json.dumps(evidence, indent=2) + "\n")
    need(evidence.get("result") == "pass" and evidence.get("enclave_removed") is True, "incomplete devnet qualification")
    try:
        admission = admit(evidence, json.loads((output / "features.json").read_text()),
                          [json.loads((output / f"engine-{i}.json").read_text()) for i in range(2)], args.profile, evidence["source"], manifest)
        (output / "admission.json").write_text(json.dumps(admission, indent=2) + "\n")
    except BaseException as error:
        evidence.update(result="fail", error=type(error).__name__ + ": " + str(error))
        (output / "evidence.json").write_text(json.dumps(evidence, indent=2) + "\n")
        raise
    print(json.dumps(evidence))


if __name__ == "__main__":
    main()
