import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("external_heze", Path(__file__).with_name("run_external_heze.py"))
external = importlib.util.module_from_spec(spec)
spec.loader.exec_module(external)


class ExternalHezeTests(unittest.TestCase):
    def test_quiescent_restart_requires_matching_verified_heads(self):
        header = {"execution_optimistic": False, "data": {"root": "beacon"}}
        for headers, blocks, accepted in [
            ([header, header], [{"hash": "execution"}] * 2, True),
            ([header, {**header, "execution_optimistic": True}], [{"hash": "execution"}] * 2, False),
            ([header, {**header, "data": {"root": "other"}}], [{"hash": "execution"}] * 2, False),
            ([header, header], [{"hash": "execution"}, {"hash": "other"}], False),
            ([header, header], [{"hash": "execution"}, None], False),
        ]:
            with patch.object(external.focil, "fetch", side_effect=headers), patch.object(external.focil, "rpc", side_effect=blocks):
                self.assertEqual(bool(external.quiescent_heads(["cl1", "cl2"], ["el1", "el2"])), accepted)

    def test_restart_pauses_all_producers_and_resumes_on_failure(self):
        heads = {"beacon_root": "head", "execution_hash": "execution"}
        for fail in (False, True):
            actions = []
            def wait(probe, *_):
                # A stable interval must actually elapse before restart.
                for _ in range(5):
                    result = probe()
                    if result:
                        return result
                self.fail("restart prerequisite never became true")
            def run(*args, **kwargs):
                actions.append((args[2], args[4]))
                if fail and args[2] == "start" and args[4] == external.base.CL[0]:
                    raise RuntimeError("CL restart failed")
            with patch.object(external.base, "run", side_effect=run), \
                 patch.object(external.base, "wait_for", side_effect=wait), \
                 patch.object(external.base, "endpoint", return_value="restarted"), \
                 patch.object(external, "quiescent_heads", return_value=heads), \
                 patch.object(external, "unsatisfied_valid_root", return_value="retained"), \
                 patch.object(external.focil, "fetch", return_value={}), \
                 patch.object(external.time, "monotonic", side_effect=range(100)):
                if fail:
                    with self.assertRaisesRegex(RuntimeError, "CL restart failed"):
                        external.restart_omission_view("owned", ["cl1", "cl2"], ["el1", "el2"], "omitted", 1)
                else:
                    result = external.restart_omission_view("owned", ["cl1", "cl2"], ["el1", "el2"], "omitted", 1)
                    self.assertEqual(result["retained_beacon_root"], "retained")
                    self.assertEqual(result["before"], result["after"])
                    self.assertFalse(result["live_chain_catchup_qualified"])
            validators = list(external.VALIDATOR_SERVICES)
            self.assertEqual(actions[:2], [("stop", v) for v in validators])
            self.assertEqual(actions[2:4], [("stop", external.base.CL[0]), ("start", external.base.CL[0])])
            self.assertEqual(actions[-2:], [("start", v) for v in reversed(validators)])

    def test_peer_diagnostics_survive_one_unavailable_service(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory)
            with patch.object(external.base, "run", side_effect=[
                    subprocess.TimeoutExpired("kurtosis", 20), "actual CL fork-choice diagnostic"]) as run:
                errors = external.retain_service_logs("owned", ["el-1", "cl-1"], output)
            self.assertEqual(list(errors), ["cl-1"])
            self.assertIn("TimeoutExpired", errors["cl-1"])
            self.assertEqual((output / "el-1.log").read_text(), "actual CL fork-choice diagnostic\n")
            self.assertEqual(run.call_count, 2)
            for call in run.call_args_list:
                self.assertEqual(call.args[:5], ("kurtosis", "service", "logs", "--all", "owned"))
                self.assertEqual(call.kwargs["timeout"], 20)

    def test_private_profile_preserves_node_defaults_and_engine_authentication(self):
        profile = external.private_profile()
        self.assertEqual(profile.count('"--rpc.allow-insecure"'), 2)
        self.assertNotIn("--authrpc.jwtsecret", profile)
        self.assertNotIn("--engine.auth", profile)
        self.assertIn("el_image: eth2030:frame-control", profile)
        original = (external.SCRIPTS.parent / "configs/frame-heze-control.yaml").read_text()
        self.assertNotIn("--rpc.allow-insecure", original)

    def test_unsatisfied_root_requires_independent_execution_validity(self):
        node = {"root": "beacon", "execution_status": {"Valid": "execution"}}
        snapshot = {"data": {"nodes": [{"V29": node}], "unsatisfied_inclusion_lists": ["beacon"]}}
        self.assertEqual(external.unsatisfied_valid_root(snapshot, "execution"), "beacon")
        for state in [{"Invalid": "execution"}, {"Optimistic": "execution"}, {"Valid": "other"}]:
            candidate = json.loads(json.dumps(snapshot))
            candidate["data"]["nodes"][0]["V29"]["execution_status"] = state
            self.assertIsNone(external.unsatisfied_valid_root(candidate, "execution"))
        snapshot["data"]["unsatisfied_inclusion_lists"] = []
        self.assertIsNone(external.unsatisfied_valid_root(snapshot, "execution"))
        self.assertEqual(external.valid_root(snapshot, "execution", True), "beacon")

    def test_only_actual_native_valid_false_with_the_fixture_counts(self):
        record = {"method": "engine_newPayloadV6", "block_hash": "payload", "inclusion_list": ["0x01"], "result": {"status": "VALID", "inclusionListSatisfied": False}}
        self.assertEqual(external.native_omissions([record], "0x01"), [record])
        self.assertEqual(external.native_omissions([record], "0x01", "payload"), [record])
        self.assertEqual(external.native_omissions([record], "0x01", "other"), [])
        for status in ("INVALID", "SYNCING", "ACCEPTED"):
            changed = {**record, "result": {"status": status, "inclusionListSatisfied": False}}
            self.assertEqual(external.native_omissions([changed], "0x01"), [])
        self.assertEqual(external.native_omissions([{**record, "result": None}], "0x01"), [])
        self.assertEqual(external.native_omissions([record], "0x02"), [])
        satisfied = {**record, "result": {"status": "VALID", "inclusionListSatisfied": True}}
        self.assertEqual(external.native_verdicts([satisfied], "0x01", True, "payload"), [satisfied])
        self.assertEqual(external.native_omissions([satisfied], "0x01"), [])

    def observations(self):
        events, observations = [[], []], []
        for origin in (0, 1):
            for slot in range(1, 17):
                start = slot * 1000000000
                events[origin].append({"test_il_injected": True, "transactions": ["0xab"], "unix_ns": start, "end_ns": start})
                signed = {"message": {"slot": str(slot), "dependent_root": "root", "validator_index": str(128 * origin), "transactions": ["0xab"]}, "signature": "signature"}
                observations.extend([(origin, start + 1000000, signed), (1-origin, start + 2000000, signed)])
        return observations, events

    def test_bidirectional_measurements_require_exact_signed_peer_messages(self):
        observations, events = self.observations()
        result = external.network_measurements(observations, events, ["0xab"], 0, 1)
        self.assertEqual(result["samples"], 32)
        self.assertEqual(result["producer_directions"], [16, 16])
        self.assertEqual((result["genesis_time"], result["seconds_per_slot"]), (0, 1))
        self.assertEqual(result["latency_ms"]["p99"], 2)
        self.assertEqual(result["signed_ssz_bytes"], 157)
        self.assertFalse(result["public_network_tail_qualified"])
        delayed = [(peer, at + 9000000, signed) for peer, at, signed in observations]
        repeated = external.network_measurements(observations + delayed, events, ["0xab"], 0, 1)
        self.assertEqual(repeated["latency_ms"], result["latency_ms"])
        with self.assertRaisesRegex(ValueError, "did not reach"):
            external.network_measurements(observations[:-1], events, ["0xab"], 0, 1)
        changed = json.loads(json.dumps(observations))
        changed[-1][2]["signature"] = "different"
        with self.assertRaisesRegex(ValueError, "differ"):
            external.network_measurements(changed, events, ["0xab"], 0, 1)

    def test_missing_sources_or_insufficient_samples_cannot_pass(self):
        observations, events = self.observations()
        for records in ([[], []], [events[0], []]):
            with self.assertRaisesRegex(ValueError, "insufficient"):
                external.network_measurements(observations, records, ["0xab"], 0, 1)
        self.assertEqual(external.percentile([3, 1, 2], .95), 3)

    def test_pending_collection_probe_never_replaces_strict_peer_admission(self):
        observations, events = self.observations()
        self.assertIsNone(external.network_measurements(observations, [[], []], ["0xab"], 0, 1, pending=True))
        # Enough complete pairs make collection ready, but one lost peer event
        # must still fail the final admission after the stream is drained.
        extra = {"message": {"slot": "17", "dependent_root": "root", "validator_index": "0", "transactions": ["0xab"]}, "signature": "signature"}
        events[0].append({"test_il_injected": True, "transactions": ["0xab"], "unix_ns": 17000000000, "end_ns": 17000000000})
        observations.append((0, 17001000000, extra))
        self.assertEqual(external.network_measurements(observations, events, ["0xab"], 0, 1, pending=True)["samples"], 32)
        with self.assertRaisesRegex(ValueError, "did not reach"):
            external.network_measurements(observations, events, ["0xab"], 0, 1)

    def test_failed_transport_admission_preserves_raw_capture(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory)
            with patch.object(external, "containers", return_value=["one", "two"]), \
                 patch.object(external.base, "endpoint", side_effect=["cl1", "cl2"]), \
                 patch.object(external.base, "run", return_value=json.dumps({"raw": "0xab"})), \
                 patch.object(external.focil, "fetch", side_effect=[{"data": {"SECONDS_PER_SLOT": "1"}}, {"data": {"genesis_time": "0"}}]), \
                 patch.object(external.threading, "Thread"), \
                 patch.object(external.time, "sleep"), \
                 patch.object(external.time, "monotonic", side_effect=[0, 33]), \
                 patch.object(external, "configure"), \
                 patch.object(external, "journals", return_value=[[], []]):
                with self.assertRaisesRegex(ValueError, "directions=\\[0, 0\\], total=0"):
                    external.resources("owned", Path("fixture"), output)
            self.assertEqual(json.loads((output / "pq-gossip-observations.json").read_text()), [])
            self.assertEqual(json.loads((output / "pq-gossip-engine.json").read_text()), [[], []])
            self.assertFalse((output / "pq-gossip-measurements.json").exists())


if __name__ == "__main__":
    unittest.main()
