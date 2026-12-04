import copy
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from urllib.error import HTTPError

SCRIPTS = Path(__file__).resolve().parent


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


suite = load("feature_suite_test", "run-hegota-features.py")
genesis = suite.genesis


class GenesisSelectionTests(unittest.TestCase):
    def test_actual_joined_and_split_startup_arguments_select_owned_genesis(self):
        for joined in (True, False):
            with tempfile.TemporaryDirectory() as directory:
                original = Path(directory) / "genesis.json"
                original.write_text(json.dumps({"config": {"chainId": 3151908, "bogotaTime": 100}}))
                before = original.read_bytes()
                args = ["--override.genesis=" + str(original)] if joined else ["--override.genesis", str(original)]
                args += ["--authrpc.port=8551"]
                copies = []
                def invoke(proxy, arguments):
                    selected = arguments[0].split("=", 1)[1] if joined else arguments[1]
                    target = Path(selected)
                    copies.append(target)
                    self.assertNotEqual(target, original)
                    self.assertEqual(json.loads(target.read_text())["config"]["eip8250Time"], 100)
                    self.assertEqual(arguments[-1], "--authrpc.port=8551")
                    return 7
                with patch.dict(os.environ, {"ETH2030_QUALIFICATION_PROFILE": "keyed"}), patch.object(genesis.sys, "argv", ["geth", *args]), patch.object(genesis, "invoke_proxy", side_effect=invoke):
                    self.assertEqual(genesis.main(), 7)
                self.assertEqual(original.read_bytes(), before)
                self.assertTrue(copies)
                self.assertFalse(copies[0].exists())

    def test_version_passthrough_and_ambiguous_genesis_fail_closed(self):
        with patch.dict(os.environ, {"ETH2030_QUALIFICATION_PROFILE": "base"}):
            with patch.object(genesis.sys, "argv", ["geth", "--version"]), patch.object(genesis.os, "execv") as execute:
                genesis.main()
                self.assertEqual(execute.call_args.args[1][-1], "--version")
            for args in (["--override.genesis"], ["--override.genesis=a", "--override.genesis=b"]):
                with patch.object(genesis.sys, "argv", ["geth", *args]), self.assertRaises(ValueError):
                    genesis.main()

    def test_proxy_exit_and_signals_propagate_to_native_process_group(self):
        child = unittest.mock.Mock(pid=123)
        child.wait.return_value = 7
        handlers = {}
        def install(signum, handler):
            handlers[signum] = handler
            return None
        def wait():
            handlers[genesis.signal.SIGTERM](genesis.signal.SIGTERM, None)
            return 7
        child.wait.side_effect = wait
        with patch.object(genesis.subprocess, "Popen", return_value=child), patch.object(genesis.signal, "signal", side_effect=install), patch.object(genesis.os, "killpg") as kill:
            self.assertEqual(genesis.invoke_proxy("proxy", ["--override.genesis=fixture"]), 7)
            kill.assert_called_once_with(123, genesis.signal.SIGTERM)

    def test_selects_only_declared_existing_rules_without_mutating_input(self):
        for profile in genesis.PROFILES:
            original = {"config": {"chainId": 3151908, "bogotaTime": 100}, "alloc": {"fixture": {"balance": "1"}}}
            before = copy.deepcopy(original)
            selected = genesis.select_genesis(original, profile)
            self.assertEqual(original, before)
            self.assertEqual(selected["alloc"], before["alloc"])
            wanted = {"glamsterdamTime"} | ({"eip8151Time", "eip8298Time", "eip7906Time"} if profile == "extensions" else {"eip8250Time"} if profile == "keyed" else set())
            self.assertEqual(set(selected["config"]) - set(original["config"]), wanted)
            self.assertTrue(all(selected["config"][name] == 100 for name in wanted))
            self.assertNotIn("eip8504Time", selected["config"])

    def test_frame_prerequisite_is_preserved_and_late_or_conflicting_parent_rejected(self):
        for parent in (0, 100):
            original = {"config": {"chainId": 3151908, "bogotaTime": 100, "glamsterdamTime": parent}}
            self.assertEqual(genesis.select_genesis(original, "extensions")["config"]["glamsterdamTime"], parent)
        for fields in ({"glamsterdamTime": 101}, {"glamsterdamTime": True}, {"glamsterdamTime": 0, "glamsterdanTime": 1}):
            with self.assertRaises(ValueError):
                genesis.select_genesis({"config": {"chainId": 3151908, "bogotaTime": 100, **fields}}, "base")

    def test_rejects_ambiguous_unpinned_and_precomposed_genesis(self):
        good = {"config": {"chainId": 3151908, "bogotaTime": 100}}
        for change in ({"chainId": 1}, {"bogotaTime": None}, {"hogotaTime": 100}, {"eip8504Time": 100}, {"eip8250Time": 100}, {"bogotaTime": True}):
            value = copy.deepcopy(good)
            value["config"].update(change)
            with self.assertRaises(ValueError):
                genesis.select_genesis(value, "extensions")
        with self.assertRaises(ValueError):
            genesis.select_genesis(good, "proof-and-ssz")

    def test_generated_profiles_keep_private_rpc_and_mutually_exclusive_paymasters(self):
        for profile in genesis.PROFILES:
            text = suite.profile_text(profile, {"accounts": {"0xfixture": {"code": "0x00"}}})
            self.assertEqual(text.count('"--rpc.allow-insecure"'), 2)
            self.assertEqual(text.count("eth2030:feature-" + profile), 2)
            self.assertEqual(text.count("--experimental-frame-paymaster-v1"), 2 if profile == "local-v1" else 0)
            self.assertEqual(text.count("--experimental-frame-paymaster-12041"), 2 if profile == "pr12041" else 0)
            line = next(line for line in text.splitlines() if "additional_preloaded_contracts:" in line)
            self.assertIn("0xfixture", json.loads(line.split(":", 1)[1]))


class ReceiptAdmissionTests(unittest.TestCase):
    def test_cli_negative_controls_supply_other_required_authorization_fields(self):
        def run(arguments, **_):
            self.assertIn("--sponsor-max-fee", arguments)
            cap = arguments[arguments.index("--sponsor-max-fee")+1]
            if "--sponsor-grant" not in arguments:
                self.assertGreater(int(cap), 1)
                error = "requires an explicit uncompensated grant"
            else:
                self.assertEqual(cap, "1")
                error = "signed max_fee exceeds the sponsor grant"
            return subprocess.CompletedProcess(arguments, 1, "", error)
        with tempfile.TemporaryDirectory() as directory, patch.object(suite.subprocess, "run", side_effect=run), patch.object(suite.network, "rpc", return_value="0x0"):
            controls = suite.cli_authorization(["send-frame"], "rpc", "sender", Path(directory))
            self.assertEqual(len(controls), 2)
            self.assertEqual(set(json.loads((Path(directory)/"cli-authorization.json").read_text())), {"cli-missing-grant", "cli-insufficient-cap"})
        with tempfile.TemporaryDirectory() as directory, patch.object(suite.subprocess, "run", return_value=subprocess.CompletedProcess([], 1, "", "RPC unavailable")), patch.object(suite.network, "rpc", return_value="0x0"):
            with self.assertRaisesRegex(ValueError, "required authorization rejection"):
                suite.cli_authorization(["send-frame"], "rpc", "sender", Path(directory))
    def test_recent_root_waits_past_both_canonical_head_slots(self):
        for timestamps, expected in (((100, 100), False), ((101, 100), False), ((101, 102), True)):
            with patch.object(suite.network, "rpc", side_effect=[{"timestamp": hex(value)} for value in timestamps]):
                self.assertEqual(suite.root_is_aged(["a", "b"], 100, 0, 1), expected)

    def value(self, case="store"):
        signed = {"case": case, "transaction": "0xabc", "value": 42}
        statuses = suite.statuses(case, "extensions") or [1] * (3 if case in ("expiry", "recent-root", "assert-events", "sponsored-store") else 2)
        frames = [{"status": hex(status), "gasUsed": "0x0" if status == 2 else "0x64", "stateGasUsed": "0x0"} for status in statuses]
        logs = [{"address": "0x0000000000000000000000000000000000007400", "data": "0x2a"}] if case in ("store", "sponsored-store", "expiry", "recent-root", "assert-events", "keyed-store", "single-use") else []
        receipt = {"type": "0x6", "transactionHash": "0xabc", "blockHash": "0xdef", "frameResults": frames,
                   "status": "0x0" if 0 in statuses else "0x1", "gasUsed": "0x100", "logs": logs}
        return signed, receipt, {"hash": "0xdef", "transactions": ["0xabc"]}

    def test_accepts_real_outcome_shapes_including_paid_failure_and_skips(self):
        for case in ("store", "expiry", "recent-root", "assert-events", "atomic-revert", "assert-revert", "paid-revert"):
            signed, receipt, block = self.value(case)
            suite.check_receipt(receipt, block, signed, "extensions")

    def test_rejects_smoke_only_empty_foreign_or_unanchored_receipts(self):
        for field, value in (("type", "0x0"), ("transactionHash", "0xother"), ("blockHash", "0xother"), ("frameResults", []), ("gasUsed", "0x0"), ("logs", []), ("status", "0x0")):
            signed, receipt, block = self.value()
            receipt[field] = value
            with self.assertRaises(ValueError):
                suite.check_receipt(receipt, block, signed, "base")
        signed, receipt, block = self.value()
        block["transactions"].append("0xanother")
        with self.assertRaises(ValueError):
            suite.check_receipt(receipt, block, signed, "base")

    def test_rejects_refunded_state_gas_or_logs_leaking_after_rollback(self):
        for case in ("atomic-revert", "assert-revert"):
            for mutation in ("state", "logs", "skip"):
                signed, receipt, block = self.value(case)
                if mutation == "state":
                    receipt["frameResults"][1]["stateGasUsed"] = "0x1"
                elif mutation == "logs":
                    receipt["logs"] = [{"data": "0x2a"}]
                else:
                    receipt["frameResults"][-1]["gasUsed"] = "0x1"
                with self.assertRaises(ValueError):
                    suite.check_receipt(receipt, block, signed, "extensions")

    def test_paid_failure_and_non_logging_cases_reject_foreign_or_missing_logs(self):
        for case in ("paid-revert", "recover", "adopt", "publish-root"):
            for logs in (None, [{"data": "0x2a"}]):
                signed, receipt, block = self.value(case)
                receipt["logs"] = logs
                with self.subTest(case=case, logs=logs), self.assertRaises(ValueError):
                    suite.check_receipt(receipt, block, signed, "extensions")

    def test_negative_control_requires_error_and_absence_from_pool_and_chain(self):
        signed = {"case": "wrong-chain", "transaction": "0xabc", "raw": "0x06c0"}
        for response in ({"result": "0xabc"}, {"error": {}}, {"error": {"code": -32000, "message": "invalid"}}):
            def rpc(url, method, *params):
                if method == "eth_getTransactionCount":
                    return "0x1"
                return None
            with patch.object(suite.network, "fetch", return_value=response), patch.object(suite.network, "rpc", side_effect=rpc):
                if response.get("error", {}).get("message"):
                    self.assertTrue(suite.rejected(["a", "b"], signed, {"sender": "sender"})["both_rejected"])
                else:
                    with self.assertRaises(ValueError):
                        suite.rejected(["a", "b"], signed, {"sender": "sender"})
        with patch.object(suite.network, "fetch", return_value={"error": {"code": -32000, "message": "invalid"}}), patch.object(suite.network, "rpc", return_value="0x1"):
            with self.assertRaises(ValueError):
                suite.rejected(["a", "b"], signed, {"sender": "sender"})

    def test_peer_state_disagreement_is_not_accepted_as_one_peer_success(self):
        with patch.object(suite, "readback", side_effect=[{"root": "a"}, {"root": "b"}]), patch.object(suite.base, "wait_for", side_effect=lambda f, *_: f()):
            with self.assertRaises(ValueError):
                suite.await_both(["a", "b"], {}, "base", {})

    def test_rollback_readback_checks_changed_state_not_only_successful_prefix(self):
        signed, receipt, block = self.value("atomic-revert")
        receipt.update(blockNumber="0x2", payer="sender")
        block.update(number="0x2", baseFeePerGas="0x1", stateRoot="root", timestamp="0x64")
        manifest = {"sender": "sender", "sponsor": "sponsor", "paymaster": "pay", "store": "store", "reverter": "reverter", "reverter_initial_value": 7}
        for after in (42, 43):
            def rpc(_url, method, *args):
                if method == "eth_getTransactionReceipt": return receipt
                if method == "eth_getBlockByNumber": return block
                if method == "eth_getBalance": return hex(256 * 1000000001) if args[-1] == "0x1" else "0x0"
                if method == "eth_getTransactionCount": return "0x0" if args[-1] == "0x1" else "0x1"
                if method == "eth_getStorageAt": return "0x7" if args[0] == "reverter" else "0x2a" if args[-1] == "0x1" else hex(after)
                raise AssertionError(method)
            with patch.object(suite.network, "rpc", side_effect=rpc):
                if after == 42:
                    self.assertEqual(suite.readback("rpc", signed, "base", manifest)["application_storage"], ["42", "42"])
                else:
                    with self.assertRaisesRegex(ValueError, "state changed"):
                        suite.readback("rpc", signed, "base", manifest)


class LegacyRunnerTests(unittest.TestCase):
    def test_assertion_based_historical_reference_rejects_optimized_execution(self):
        program = "import importlib.util; s=importlib.util.spec_from_file_location('r'," + repr(str(SCRIPTS / "reference_fast_confirmation_window.py")) + "); m=importlib.util.module_from_spec(s); s.loader.exec_module(m); m.verify(None)"
        result = subprocess.run([sys.executable, "-O", "-c", program], capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("requires assertion-enabled Python", result.stderr)

    def isolated_runner(self, *, verifier, endpoint):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            scripts = root / "pkg/devnet/kurtosis/scripts"
            (scripts / "features").mkdir(parents=True)
            (scripts.parent / "configs/features").mkdir(parents=True)
            (scripts.parent / "configs/features/epbs.yaml").write_text("participants: []\n")
            shutil.copyfile(SCRIPTS / "run-feature-tests.sh", scripts / "run-feature-tests.sh")
            (scripts / "check-consensus.sh").write_text("exit 0\n")
            if verifier:
                (scripts / "features/verify-epbs.sh").write_text("exit 0\n")
            binaries = root / "bin"
            binaries.mkdir()
            for name, program in {
                "docker": "exit 0",
                "git": "echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
                "sleep": "exit 0",
                "kurtosis": '''echo "$*" >> "$COMMANDS_FILE"
if [[ "$1 $2" == "enclave inspect" ]]; then echo 'uuid el-1-geth-lighthouse'; fi
if [[ "$1 $2" == "port print" && "${@: -1}" == "rpc" && "$TEST_RPC" == "yes" ]]; then echo 127.0.0.1:8545; fi
exit 0''',
            }.items():
                path = binaries / name
                path.write_text("#!/usr/bin/env bash\n" + program + "\n")
                path.chmod(0o755)
            environment = {**os.environ, "PATH": str(binaries) + os.pathsep + os.environ["PATH"],
                           "TEST_RPC": "yes" if endpoint else "no", "COMMANDS_FILE": str(root / "commands")}
            result = subprocess.run(["bash", str(scripts / "run-feature-tests.sh"), "epbs"], capture_output=True, text=True, env=environment, timeout=10)
            commands = (root / "commands").read_text()
            summary = (scripts.parent / "results/summary.txt").read_text()
            return result, commands, summary

    def test_missing_endpoint_or_verifier_cannot_be_smoke_success(self):
        for verifier, endpoint, message in ((False, True, "Missing feature verifier"), (True, False, "Could not resolve RPC")):
            result, commands, summary = self.isolated_runner(verifier=verifier, endpoint=endpoint)
            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn(message, result.stdout)
            self.assertNotIn("SMOKE_PASS", summary)
            self.assertNotIn("enclave rm -f eth2030-epbs\n", commands)

    def test_smoke_result_never_claims_complete_feature_e2e(self):
        result, commands, summary = self.isolated_runner(verifier=True, endpoint=True)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("SMOKE_PASS", summary)
        self.assertIn("feature_e2e_qualified=false", summary)
        self.assertNotIn("enclave rm -f eth2030-epbs\n", commands)

    def test_unknown_feature_fails_before_launch_even_without_docker(self):
        result = subprocess.run(["bash", str(SCRIPTS / "run-feature-tests.sh"), "not-a-feature"], capture_output=True, text=True)
        self.assertEqual(result.returncode, 2)
        self.assertIn("unknown feature", result.stderr)

    def test_list_is_offline_and_labels_legacy_scope(self):
        result = subprocess.run(["bash", str(SCRIPTS / "run-feature-tests.sh"), "--list"], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0)
        self.assertIn("frame-mempool", result.stdout)


class FinalityProbeTests(unittest.TestCase):
    def test_only_provisional_slot_absence_is_recoverable(self):
        record = {"signed": {"transaction": "tx"}, "readback": {
            "timestamp": "0x6", "receipt": {"blockNumber": "0x1", "blockHash": "A"}}}
        for code in (404, 500):
            def fetch(url):
                if url.endswith("finalized"):
                    return {"execution_optimistic": False, "finalized": True, "data": {"message": {"slot": "1"}}}
                raise HTTPError(url, code, "missing/error", None, None)
            with patch.object(suite.network, "fetch", side_effect=fetch), patch.object(suite.network, "rpc", return_value={"number": "0x1"}):
                if code == 404:
                    self.assertIsNone(suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6, provisional=True))
                else:
                    with self.assertRaises(HTTPError):
                        suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6, provisional=True)
                with self.assertRaises(HTTPError):
                    suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6)

    def test_provisional_reorg_waits_but_final_campaign_rejects_orphan(self):
        record = {"signed": {"transaction": "tx"}, "readback": {
            "timestamp": "0x6", "receipt": {"blockNumber": "0x1", "blockHash": "A"}}}
        def proposal(block="A", optimistic=False):
            return {"execution_optimistic": optimistic, "finalized": True, "data": {"message": {
                "slot": "1", "body": {"signed_execution_payload_bid": {"message": {"block_hash": block}}}}}}
        for mismatch in ("bid", "canonical", "optimistic"):
            def fetch(url):
                return proposal("B" if mismatch == "bid" and not url.endswith("finalized") else "A",
                                mismatch == "optimistic")
            def rpc(endpoint, method, number, full):
                return {"number": "0x1", "hash": "B" if mismatch == "canonical" else "A"}
            with patch.object(suite.network, "fetch", side_effect=fetch), patch.object(suite.network, "rpc", side_effect=rpc):
                self.assertIsNone(suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6, provisional=True))
                if mismatch != "optimistic":
                    with self.assertRaises(ValueError):
                        suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6)
                else:
                    self.assertIsNone(suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6))
        with patch.object(suite.network, "fetch", return_value=proposal()), patch.object(suite.network, "rpc", return_value={"number": "0x1", "hash": "A"}):
            self.assertEqual(suite.finality_probe(["cl0", "cl1"], ["el0", "el1"], [record], 0, 6)["cases"][0]["slot"], 1)


class MatrixAdmissionTests(unittest.TestCase):
    manifest = {"sender": "0x1", "sponsor": "0x2", "paymaster": "0x3", "store": "store",
                "reverter": "reverter", "reverter_initial_value": 7, "coded_signer": "0x4", "adopter": "adopter",
                "adopted_code": "0x42", "accounts": {"adopter": {"code": "0x1234"}}}
    def complete(self, profile="base"):
        evidence = {"profile": profile, "source": "native", "consensus_source": suite.external.CL_REVISION,
                    "package_source": suite.base.PACKAGE_REV, "result": "pass", "enclave_removed": True, "public_complete": False, "remaining_containers": [], "remaining_volumes": []}
        cases = ["store", "sponsored-store", "paid-revert", "atomic-revert", "expiry", "recover", "adopt", "publish-root", "recent-root"]
        if profile == "extensions": cases += ["assert-events", "assert-revert"]
        if profile == "keyed": cases += ["keyed-store", "single-use", "keyed-store"]
        else: cases += ["sponsored-store", "paid-revert"]
        records, journals = [], [[], []]
        for i, case in enumerate(cases):
            signed, receipt, block = ReceiptAdmissionTests().value(case)
            signed["transaction"] = receipt["transactionHash"] = "tx" + str(i)
            receipt["blockHash"] = block["hash"] = "block" + str(i)
            receipt["blockNumber"] = block["number"] = hex(i + 1)
            block["transactions"] = [signed["transaction"]]
            if case == "adopt" and profile != "extensions":
                receipt["frameResults"][-1]["status"] = "0x0"
                receipt["status"] = "0x0"
            block.update(baseFeePerGas="0x1", stateRoot="root"+str(i), timestamp=hex(100+i))
            sponsor = case in ("sponsored-store", "paid-revert")
            receipt["payer"] = ("0x3" if profile in ("local-v1", "pr12041") else "0x2") if sponsor else "0x1"
            charge = 256 * 1000000001
            read = {"receipt": receipt, "block": block, "state_root": block["stateRoot"], "timestamp": block["timestamp"],
                    "payer_balances": [str(charge), "0"], "charge": str(charge), "sender_nonces": [i, i+1],
                    "sender_balances": ["0x0", "0x0"] if sponsor else [hex(charge), "0x0"], "application_storage": ["42", "42"]}
            if case in ("paid-revert", "atomic-revert"): read["reverter_storage"] = ["0x7", "0x7"]
            if case == "recover": read["recovered"] = "0x0" if profile == "extensions" else "0x4"
            if case == "adopt": read.update(adopter_codes=["0x1234", "0x42" if profile == "extensions" else "0x1234"], adopter_storage=["0x0", "0x2a" if profile == "extensions" else "0x0"])
            if case in ("keyed-store", "single-use"):
                sequence = 1 if i == 11 else 0
                signed["sequence"] = sequence
                read["sender_nonces"] = [i, i]
                read["nonce_words"] = [hex(2**64-1 if case == "single-use" else sequence+1)] * 2
            cli = profile != "keyed" and i >= len(cases)-2
            record = {"origin": "cli" if cli else "fixture", "signed": signed, "readback": read,
                      "peer_readbacks": [copy.deepcopy(read), copy.deepcopy(read)]}
            if cli:
                record.update(cli_report={"receipt": receipt}, cli_exit_code=1 if case == "paid-revert" else 0,
                              cli_error="Frame included and gas charged" if case == "paid-revert" else "")
            records.append(record)
            for journal in journals:
                journal.append({"method": "engine_newPayloadV6", "block_hash": block["hash"], "result": {"status": "VALID", "inclusionListSatisfied": True}})
        negatives = []
        required = {"bad-signature", "wrong-chain", "insufficient-fee", "no-payment", "expired", "wrong-root"}
        required |= {"store", "keyed-store", "single-use", "assert-events"} if profile == "keyed" else {"keyed-store", "cli-missing-grant", "cli-insufficient-cap"}
        if profile != "extensions": required.add("assert-events")
        if profile in ("base", "extensions"): required.add("sponsored-store")
        for case in sorted(required):
            negatives.append({"case": case, "nonce_unchanged": True, "both_rejected": True, "absent_from_pools_and_chain": True,
                              "errors": [{"code": -32000, "message": "rejected"}] * 2, "rejected_before_signing": True,
                              "exit_code": 1, "error": "explicit uncompensated grant" if case == "cli-missing-grant" else "exceeds",
                              "nonce_before": ["0x1", "0x1"], "nonce_after": ["0x1", "0x1"],
                              "peer_absence": [{"transaction": None, "receipt": None}] * 2})
        checkpoint = {"execution_optimistic": False, "finalized": True, "data": {"message": {"slot": "200"}}}
        bindings = []
        for i, record in enumerate(records):
            proposal = {"execution_optimistic": False, "finalized": True, "data": {"message": {"slot": str(100+i),
                        "body": {"signed_execution_payload_bid": {"message": {"block_hash": record["readback"]["receipt"]["blockHash"]}}}}}}
            bindings.append({"transaction": record["signed"]["transaction"], "slot": 100+i,
                             "beacon_blocks": [proposal, copy.deepcopy(proposal)]})
        details = {"schema_version": 3 if profile == "keyed" else 2, "manifest": self.manifest, "profile": profile, "positive_cases": records, "negative_cases": negatives,
                   "all_cases_finalized_on_both_pairs": True, "finalized_checkpoints": [checkpoint, copy.deepcopy(checkpoint)],
                   "finalized_cases": bindings, "execution_finalized_heads": [{"number": "0x20"}, {"number": "0x20"}],
                   "genesis_time": 0, "seconds_per_slot": 1,
                   "restart": {"before": {"execution_hash": "head"}, "after": {"execution_hash": "head"},
                               "all_tested_receipts_and_state_retained": True, "live_chain_catchup_qualified": False}}
        details["restart"]["retained_cases"] = [{"transaction": r["signed"]["transaction"], "readback": copy.deepcopy(r["readback"])} for r in records]
        if profile == "keyed":
            for i, record in enumerate(records):
                record["signed"]["raw"] = "0x"+bytes([i+1]).hex()
                digest = hashlib.sha256(bytes([i+1])).hexdigest()
                common = {"transaction": record["signed"]["transaction"], "raw_sha256": digest}
                record["confirmation"] = {"schema": 1, **common, "events": [
                    {**common, "event": kind, "peer": peer, "block_hash": record["readback"]["receipt"]["blockHash"]}
                    for kind in ("included", "finalized") for peer in (0, 1)],
                    "finality": {"confirmed": True, "scope": "independent-cl-finality", "checkpoints": copy.deepcopy(details["finalized_checkpoints"]),
                        "execution_finalized_heads": copy.deepcopy(details["execution_finalized_heads"]), "cases": [copy.deepcopy(bindings[i])]}}
        return evidence, details, journals

    def test_keyed_confirmation_omissions_and_false_finality_cannot_qualify(self):
        changes = [lambda r: r.pop("confirmation"),
                   lambda r: r["signed"].update(raw="0xffff"),
                   lambda r: r["confirmation"].update(events=[]),
                   lambda r: r["confirmation"]["events"][0].update(event="orphaned"),
                   lambda r: r["confirmation"]["events"][-1].update(block_hash="foreign"),
                   lambda r: r["confirmation"]["finality"].update(scope="native-el-harness-only"),
                   lambda r: r["confirmation"]["finality"]["checkpoints"][0].update(execution_optimistic=True),
                   lambda r: r["confirmation"]["finality"]["cases"][0].update(transaction="foreign")]
        for index, change in enumerate(changes):
            evidence, details, journals = self.complete("keyed")
            change(details["positive_cases"][0])
            with self.subTest(index=index), self.assertRaises(ValueError):
                suite.admit(evidence, details, journals, "keyed", "native", self.manifest)

    def test_complete_artifacts_and_required_cases_are_admitted(self):
        self.assertEqual(suite.admit(*self.complete(), "base", "native", self.manifest)["result"], "pass")

    def test_each_profile_requires_its_exact_scenarios_and_keyed_words(self):
        for profile in ("base", "extensions", "keyed", "local-v1", "pr12041"):
            with self.subTest(profile=profile):
                self.assertEqual(suite.admit(*self.complete(profile), profile, "native", self.manifest)["result"], "pass")
        for mutation in ("successor-substitution", "nonce-word"):
            evidence, details, journals = self.complete("keyed")
            if mutation == "successor-substitution": details["positive_cases"][-1]["signed"]["case"] = "store"
            else: details["positive_cases"][-1]["readback"]["nonce_words"] = ["0x1", "0x1"]
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                suite.admit(evidence, details, journals, "keyed", "native", self.manifest)

    def test_missing_case_negative_peer_finality_cleanup_or_source_cannot_pass(self):
        for mutation in ("positive", "negative", "peer", "finality", "cleanup", "source", "cli", "restart", "duplicate", "execution-finality", "unrelated-bid", "unfinalized-case", "missing-binding"):
            evidence, details, journals = self.complete()
            if mutation == "positive": details["positive_cases"].pop(0)
            if mutation == "negative": details["negative_cases"].pop(0)
            if mutation == "peer": journals[1] = []
            if mutation == "finality": details["finalized_checkpoints"][1]["execution_optimistic"] = True
            if mutation == "cleanup": evidence["enclave_removed"] = False
            if mutation == "source": evidence["source"] = "old"
            if mutation == "cli": details["positive_cases"][-1]["cli_exit_code"] = 0
            if mutation == "restart": details["restart"]["after"] = {"execution_hash": "different"}
            if mutation == "duplicate": details["positive_cases"][0] = details["positive_cases"][1]
            if mutation == "execution-finality": details["execution_finalized_heads"][1]["number"] = "0x0"
            if mutation == "unrelated-bid": details["finalized_cases"][0]["beacon_blocks"][1]["data"]["message"]["body"]["signed_execution_payload_bid"]["message"]["block_hash"] = "unrelated"
            if mutation == "unfinalized-case": details["finalized_cases"][0]["beacon_blocks"][1]["finalized"] = False
            if mutation == "missing-binding": details["finalized_cases"].pop(0)
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                suite.admit(evidence, details, journals, "base", "native", self.manifest)

    def test_substitution_and_raw_readback_tampering_fail_closed(self):
        for mutation in ("cli-substitution", "charge", "storage", "nonce", "sender", "payer", "root", "peers", "rollback", "recovery", "adoption", "restart-state", "pool", "negative-nonce", "volumes", "manifest", "schema"):
            evidence, details, journals = self.complete()
            read = details["positive_cases"][0]["readback"]
            if mutation == "cli-substitution":
                record = details["positive_cases"][-2]
                record["signed"]["case"] = "paid-revert"
            if mutation == "charge": read["charge"] = "0"
            if mutation == "storage": read["application_storage"] = ["0", "999"]
            if mutation == "nonce": read["sender_nonces"] = [0, 99]
            if mutation == "sender": read["sender_balances"] = ["0x0", "0x0"]
            if mutation == "payer": read["receipt"]["payer"] = "foreign"
            if mutation == "root": read["state_root"] = "foreign"
            if mutation == "peers": details["positive_cases"][0]["peer_readbacks"].pop()
            if mutation == "rollback": details["positive_cases"][2]["readback"]["reverter_storage"][1] = "0x1"
            if mutation == "recovery": details["positive_cases"][5]["readback"]["recovered"] = "0x0"
            if mutation == "adoption": details["positive_cases"][6]["readback"]["adopter_codes"][1] = "0x42"
            if mutation == "restart-state": details["restart"]["retained_cases"][0]["readback"]["charge"] = "0"
            if mutation == "pool": details["negative_cases"][0]["peer_absence"][0]["transaction"] = {}
            if mutation == "negative-nonce": details["negative_cases"][0]["nonce_after"] = ["0x2", "0x2"]
            if mutation == "volumes": evidence["remaining_volumes"] = ["leak"]
            if mutation == "manifest": details["manifest"] = {}
            if mutation == "schema": details["schema_version"] = 1
            with self.subTest(mutation=mutation), self.assertRaises(ValueError):
                suite.admit(evidence, details, journals, "base", "native", self.manifest)


if __name__ == "__main__":
    unittest.main()
