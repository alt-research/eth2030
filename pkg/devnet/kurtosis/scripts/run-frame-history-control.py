#!/usr/bin/env python3
"""Qualify coded sponsorship, blob Frames and a new CL's historical envelopes."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import time
from uuid import uuid4
from urllib.request import Request, urlopen

import importlib.util
SCRIPTS = Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("frame_control", SCRIPTS / "run-frame-control.py")
base = importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)
control, verifier = base.control, base.verifier
PAYMASTER = "0x0000000000000000000000000000000000007300"
BLOB_TARGET = "0x0000000000000000000000000000000000007101"
KEY1, KEY2 = "0x" + "0" * 63 + "1", "0x" + "0" * 63 + "2"
HISTORY_CL_REVISION = "a4ceb86ebcb8925a195ad575605ae3748e302af5"


def require_sources(evidence):
    if evidence.get("execution_source") != evidence.get("source") or not evidence.get("source"):
        raise ValueError("history execution image does not match the tested source")
    if evidence.get("consensus_source") != HISTORY_CL_REVISION:
        raise ValueError("history requires the pinned trusted-checkpoint-capable CL")


def private_history_profile():
    text = (SCRIPTS.parent / "configs/frame-paymaster-history.yaml").read_text()
    marker = '"--rpc.rate_limit=0"'
    if text.count(marker) != 2:
        raise ValueError("unexpected private history profile")
    if text.count("eth2030:frame-control") != 2:
        raise ValueError("unexpected history execution image")
    text = text.replace("eth2030:frame-control", "eth2030:feature-local-v1")
    return text.replace(marker, marker + ', "--rpc.allow-insecure", "--experimental-frame-paymaster-v1"')


def payload(record):
    return record["data"]["message"]["payload"]


def check_historical_envelope(record, block_hash, tx_hash, expected_commitments, beacon_root):
    if record.get("execution_optimistic") is not False or record.get("finalized") is not True:
        raise ValueError("historical envelope is optimistic or unfinalized")
    message = payload(record)
    if record["data"]["message"]["beacon_block_root"] != beacon_root:
        raise ValueError("historical envelope is bound to a different beacon block")
    if message["block_hash"] != block_hash:
        raise ValueError("historical execution hash differs")
    transactions = message["transactions"]
    matches = [raw for raw in transactions if verifier.command("cast", "keccak", raw) == tx_hash]
    if len(matches) != 1:
        raise ValueError("historical envelope lost the original Frame bytes")
    return {"envelope": record, "raw_transaction": matches[0], "commitments": expected_commitments}


def find_proposal(beacon, block_hash):
    head = verifier.fetch(beacon + "/eth/v2/beacon/blocks/head")
    current = int(head["data"]["message"]["slot"])
    for slot in range(current, max(-1, current - 12), -1):
        try:
            block = verifier.fetch(beacon + f"/eth/v2/beacon/blocks/{slot}")
        except OSError:
            continue
        bid = block["data"]["message"]["body"].get("signed_execution_payload_bid", {}).get("message", {})
        if bid.get("block_hash") == block_hash:
            return slot, block
    return None


def verify_blob(rpcs, beacons, frame_tool, output):
    blob = output / "blob.bin"
    # Nonzero valid field elements ensure proof-index tests are not degenerate.
    data = bytearray(131072)
    data[31] = 1
    blob.write_bytes(data)
    report = json.loads(control.run(str(frame_tool), "--rpc", rpcs[0], "--key", KEY1,
        "--sponsor-key", KEY2, "--sponsor-grant", "--sponsor-max-fee", "1000000000000000000",
        "--paymaster", PAYMASTER, "--to", BLOB_TARGET,
        "--gas", "30000", "--state-gas", "97920", "--blob", str(blob), timeout=150))
    receipt = report["receipt"]
    tx_hash = report["transaction"]
    (output / "blob-submission.json").write_text(json.dumps(report, indent=2) + "\n")
    if receipt.get("payer", "").lower() != PAYMASTER or int(receipt.get("blobGasUsed", "0x0"), 16) != 131072:
        raise ValueError("blob Frame payer or blob charge missing")
    if len(receipt.get("frameResults", [])) != 3 or any(frame["status"] != "0x1" for frame in receipt["frameResults"]):
        raise ValueError("blob Frame execution failed")
    if int(receipt["frameResults"][2].get("stateGasUsed", "0x0"), 16) != 97920:
        raise ValueError("blob application did not create the expected slot")
    control.wait_for(lambda: control.rpc(rpcs[1], "eth_getTransactionReceipt", tx_hash) == receipt, 90, "second EL did not import blob Frame")
    proposal = control.wait_for(lambda: find_proposal(beacons[0], receipt["blockHash"]), 30, "blob proposal missing")
    slot, block = proposal
    commitments = block["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["blob_kzg_commitments"]
    tx = control.rpc(rpcs[0], "eth_getTransactionByHash", tx_hash)
    hashes = []
    for commitment in commitments:
        value = bytearray(hashlib.sha256(bytes.fromhex(commitment[2:])).digest())
        value[0] = 1
        hashes.append("0x" + value.hex())
    if len(hashes) != 1 or tx.get("blobVersionedHashes") != hashes:
        raise ValueError("Frame versioned hashes differ from ordered CL commitments")
    execution_block = control.rpc(rpcs[0], "eth_getBlockByNumber", receipt["blockNumber"], False)
    parent = hex(int(receipt["blockNumber"], 16) - 1)
    balances = [int(control.rpc(rpcs[0], "eth_getBalance", PAYMASTER, at), 16) for at in (parent, receipt["blockNumber"])]
    charge = int(receipt["gasUsed"], 16) * (int(execution_block["baseFeePerGas"], 16) + 1000000000)
    charge += int(receipt["blobGasUsed"], 16) * int(receipt["blobGasPrice"], 16)
    if balances[0] - balances[1] != charge:
        raise ValueError("blob sponsor balance does not reconcile with both resource fees")
    result = {"transaction": tx_hash, "slot": slot, "block_hash": receipt["blockHash"],
              "receipt": receipt, "commitments": commitments, "balances": balances, "charge": str(charge)}
    (output / "blob-inclusion.json").write_text(json.dumps(result, indent=2) + "\n")
    def finalized():
        for beacon in beacons:
            checkpoint = verifier.fetch(beacon + "/eth/v2/beacon/blocks/finalized")
            if int(checkpoint["data"]["message"]["slot"]) < slot or checkpoint["execution_optimistic"]:
                return None
        return True
    control.wait_for(finalized, 600, "blob Frame did not reach common finality")
    return result


def start_observer(enclave, beacon, output):
    joins = verifier.fetch(beacon + "/eth/v2/beacon/blocks/head")
    checkpoint = verifier.fetch(beacon + "/eth/v1/beacon/headers/finalized")
    bootnodes = [verifier.fetch(control.endpoint(enclave, name, "http") + "/eth/v1/node/identity")["data"]["enr"] for name in control.CL]
    with (output / "observer-launch.log").open("w") as log:
        control.run_job(["kurtosis", "run", str(SCRIPTS / "frame-history-observer.star"), "--enclave", enclave,
                         json.dumps({"bootnodes": ",".join(bootnodes)})], log, 360)
    observer = control.endpoint(enclave, "frame-history-observer", "http")
    ids = control.run("docker", "ps", "-q", "--filter", "network=kt-" + enclave,
                      "--filter", "name=frame-history-observer--").splitlines()
    if len(ids) != 1:
        raise RuntimeError("observer resource ownership missing")
    item = json.loads(control.run("docker", "inspect", ids[0]))[0]
    memory = item["HostConfig"]["Memory"]
    if not 0 < memory <= 2048 * 1024 * 1024:
        raise RuntimeError("observer memory cap missing")
    return observer, {"join_slot": joins["data"]["message"]["slot"], "checkpoint": checkpoint,
                      "image_id": item["Image"], "memory": memory}


def blob_readback(execution, original):
    receipt = control.rpc(execution, "eth_getTransactionReceipt", original["transaction"])
    if receipt is None:
        return None
    if receipt != original["receipt"]:
        raise RuntimeError("blob receipt changed after restart")
    before = hex(int(receipt["blockNumber"], 16) - 1)
    at = receipt["blockNumber"]
    storage = [int(control.rpc(execution, "eth_getStorageAt", BLOB_TARGET, "0x0", block), 16) for block in (before, at)]
    balances = [int(control.rpc(execution, "eth_getBalance", PAYMASTER, block), 16) for block in (before, at)]
    if storage != [0, 1] or balances != original["balances"]:
        raise RuntimeError("blob historical storage or settlement changed after restart")
    return {"receipt": receipt, "storage": storage, "balances": balances}


def verify_history(enclave, evidence, rpcs, beacons, frame_tool, output):
    evidence["blob"] = verify_blob(rpcs, beacons, frame_tool, output)
    # Preserve real public consensus fixtures for the service-codec cutover.
    checkpoint = verifier.fetch(beacons[0] + "/eth/v1/beacon/headers/finalized")
    state_root = checkpoint["data"]["header"]["message"]["state_root"]
    state_url = beacons[0] + "/eth/v2/debug/beacon/states/" + state_root
    request = Request(state_url, headers={"Accept": "application/octet-stream"})
    with urlopen(request, timeout=30) as response:
        state_ssz = response.read(16 * 1024 * 1024 + 1)
        if len(state_ssz) > 16 * 1024 * 1024:
            raise RuntimeError("unexpectedly large observer state fixture")
        (output / "heze-finalized.ssz").write_bytes(state_ssz)
    state_json = verifier.fetch(state_url)
    if state_json["data"]["slot"] != checkpoint["data"]["header"]["message"]["slot"]:
        raise RuntimeError("consensus fixture and finalized header slots differ")
    (output / "heze-finalized.json").write_text(json.dumps(state_json, indent=2) + "\n")
    (output / "heze-finalized-header.json").write_text(json.dumps(checkpoint, indent=2) + "\n")
    (output / "consensus-spec.json").write_text(json.dumps(verifier.fetch(beacons[0] + "/eth/v1/config/spec"), indent=2) + "\n")
    evidence["state_fixture"] = {"ssz_bytes": len(state_ssz), "fork": state_json["version"], "slot": state_json["data"]["slot"], "state_root": state_root}
    verify_observer_history(enclave, evidence, beacons, output)


def verify_observer_history(enclave, evidence, beacons, output):
    observer, evidence["observer"] = start_observer(enclave, beacons[0], output)
    histories = []
    for item in (evidence["sponsored"], evidence["blob"]):
        slot = item.get("proposal_slot", item.get("slot"))
        def history():
            response = verifier.fetch(observer + f"/eth/v1/beacon/execution_payload_envelopes/{slot}")
            block = verifier.fetch(observer + f"/eth/v2/beacon/blocks/{slot}")
            bid = block["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]
            if bid["blob_kzg_commitments"] != item.get("commitments", []):
                raise ValueError("observer historical commitment ordering changed")
            original_header = verifier.fetch(beacons[0] + f"/eth/v1/beacon/headers/{slot}")
            historical_header = verifier.fetch(observer + f"/eth/v1/beacon/headers/{slot}")
            if original_header["data"]["root"] != historical_header["data"]["root"]:
                raise ValueError("observer returned a competing historical beacon block")
            return check_historical_envelope(response, item["block_hash"], item["transaction"], bid["blob_kzg_commitments"], original_header["data"]["root"])
        histories.append(control.wait_for(history, 300, "new CL did not backfill original Frame envelope"))
    evidence["observer"]["historical_envelopes"] = histories
    control.run("kurtosis", "service", "stop", enclave, control.EL[1], timeout=75)
    control.run("kurtosis", "service", "start", enclave, control.EL[1], timeout=75)
    evidence["after_restart"] = control.wait_for(lambda: verifier.frame_readback(control.endpoint(enclave, control.EL[1], "rpc"), evidence["sponsored"]["transaction"], PAYMASTER), 120, "paymaster history missing after restart")
    if evidence["after_restart"] != evidence["sponsored"]["frame"]:
        raise RuntimeError("paymaster history changed across restart")
    evidence["blob_after_restart"] = control.wait_for(lambda: blob_readback(control.endpoint(enclave, control.EL[1], "rpc"), evidence["blob"]), 120, "blob history missing after restart")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--package", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--frame-tool", type=Path, required=True)
    args = parser.parse_args()
    if control.run("git", "-C", str(args.package), "rev-parse", "HEAD") != control.PACKAGE_REV:
        raise ValueError("history control requires the pinned package")
    control.run("git", "-C", str(args.package), "diff", "--quiet", "HEAD")
    if control.enclave_networks():
        raise RuntimeError("finish other enclaves before running this control")
    args.output.mkdir(parents=True, exist_ok=False)
    enclave = "eth2030-paymaster-history-" + uuid4().hex[:8]
    was_running = control.engine_running()
    signal.signal(signal.SIGTERM, control.interrupt)
    evidence = {"enclave": enclave, "source": control.run("git", "-C", str(base.REPO), "rev-parse", "HEAD"), "package": control.PACKAGE_REV}
    try:
        profile = args.output / "private-history-profile.yaml"
        profile.write_text(private_history_profile())
        with (args.output / "launch.log").open("w") as log:
            control.run_job(["kurtosis", "run", str(args.package.resolve()), "--args-file", str(profile), "--enclave", enclave], log, 600,
                env=dict(os.environ))
        evidence["enclave_id"] = control.enclave_id("kt-" + enclave)
        evidence["nodes"] = control.collect_images(enclave)
        evidence["execution_source"] = control.run("docker", "image", "inspect", "eth2030:feature-local-v1", "--format", '{{index .Config.Labels "commit"}}')
        evidence["consensus_source"] = control.run("docker", "image", "inspect", "eth2030cl:frame-control", "--format", '{{index .Config.Labels "source_commit"}}')
        require_sources(evidence)
        rpcs = [control.endpoint(enclave, name, "rpc") for name in control.EL]
        beacons = [control.endpoint(enclave, name, "http") for name in control.CL]
        evidence["sponsored"] = verifier.verify(enclave, 900, args.frame_tool.resolve(), args.output, PAYMASTER)
        verify_history(enclave, evidence, rpcs, beacons, args.frame_tool.resolve(), args.output)
        evidence["result"] = "pass"
    except BaseException as error:
        evidence["result"] = "fail"
        evidence["error"] = type(error).__name__ + ": " + str(error)
        raise
    finally:
        try:
            # Docker inspection never starts a stopped Kurtosis engine. Preserve
            # bounded failure traces before the owned services are removed.
            for container in control.run("docker", "ps", "-aq", "--filter", "network=kt-" + enclave).splitlines():
                try:
                    name = control.run("docker", "inspect", container, "--format", "{{.Name}}").lstrip("/")
                    logs = subprocess.run(["docker", "logs", "--tail", "1500", container], capture_output=True, text=True, timeout=15)
                    (args.output / (name + ".log")).write_text(logs.stdout + logs.stderr)
                except (OSError, RuntimeError, subprocess.TimeoutExpired):
                    pass
        except (OSError, RuntimeError):
            pass
        finally:
            try:
                control.cleanup(enclave, evidence, was_running)
            finally:
                (args.output / "evidence.json").write_text(json.dumps(evidence, indent=2) + "\n")
    if evidence.get("result") != "pass" or evidence.get("enclave_removed") is not True:
        raise RuntimeError("incomplete Frame history qualification")
    print("Verified paymaster, blob and observer history; removed", enclave, flush=True)


if __name__ == "__main__":
    main()
