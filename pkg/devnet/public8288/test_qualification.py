import base64
import io
import json
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

import cuda_service
import qualification as q
from joint_report import compare
from soak import check_block


class QualificationTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.setup = dict(profile="eth2030-8288-p0-v6", service=cuda_service.AGGREGATE_SPEED,
                          sessions=["pip3", "liv3"], paired=True, scheduled=True, economic=True,
                          mixed=True, fresh_test_keys=True, users=32768, reduced_tenants=[1, 2],
                          preload=False, lookahead_ms=3000, wave=0, mode=1, el_commit="a"*40,
                          groups_sha256="1"*64, cpu_split=dict(execution=[1], consensus=[0]),
                          mixed_gas=3000000, genesis_validators_root="0x"+"a"*64, backend="cuda", sha256={
                              **cuda_service.SPEED_HASHES, "profile.json": q.sha(q.CORPUS/"profile.json"),
                              "v6.proof": q.sha(q.CORPUS/"fixtures/v6.proof"),
                              "lighthouse": "2"*64, "el": "3"*64, "workload": "4"*64})

    def test_pinned_setup(self):
        self.assertEqual(q.validate_setup(self.setup), "sparse")
        for change in (dict(users=16384), dict(staggered=True), dict(arrival_seed="2"),
                       dict(profile="legacy"), dict(cpu_split=dict(execution=[1], consensus=[1])),
                       dict(sha256={**self.setup["sha256"], "v6.proof": "0"*64})):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(self.setup, **change))

    def test_host_trace(self):
        p = self.root/"clock"
        row = dict(current=[1, 0, 1])
        step = dict(previous=[100, 100, 100], current=[101, 10000101, 101], step_ns=[10000000]*2)
        p.write_text(json.dumps(row)+"\n"+json.dumps(step))
        self.assertEqual(len(q.host_clock(p, 0, .010000101)["changes"]), 1)
        with self.assertRaises(ValueError):
            q.host_clock(p, 0, 1)
        p.write_text(json.dumps(row)+"\n"+json.dumps(dict(step, step_ns=[0, 0])))
        with self.assertRaises(ValueError):
            q.host_clock(p, 0, .010000101)

    def test_sample_after_verification_only(self):
        sample = self.root/"sample.json"
        ids = [str(i) for i in range(48)]
        block = dict(slot=1, number=1, block="A", transactions=ids, deps="d", commitment="c")
        def rpc(_, method, tx):
            return dict(transactionHash=tx, blockHash="A", blockNumber="0x1",
                        transactionIndex=hex(int(tx)), status="0x1")
        def verify(answer):
            verifier = SimpleNamespace(stdin=io.StringIO(), stdout=io.StringIO(answer))
            return check_block(block, 0, bytes(576), [dict(tx=tx) for tx in ids], rpc,
                               lambda *_: dict(dependencyProof="0x1234"),
                               lambda *_: dict(message=dict(payload=dict(block_hash="A", dependency_proof="0x1234"))),
                               verifier, multi=True, sample=sample)
        with self.assertRaises(ValueError):
            verify("rejected")
        self.assertFalse(sample.exists())
        checked = verify("c")
        self.assertEqual(base64.b64decode(q.read(sample)["proof"]), bytes.fromhex("1234"))
        with self.assertRaises(FileExistsError):
            verify("c")
        (self.root/"canonical").write_text(json.dumps(checked))
        self.setup["public_keys"] = bytes(576).hex()
        result = dict(blocks=[dict(sha256=checked["proof_sha256"], signatures=48, saved=1,
                                   operation="aggregate", slot=1, block="A", beacon_root="B")])
        def replay():
            return q.verify_sample(self.root, self.setup, result, sample, sample)
        with patch.object(q, "sha", side_effect=lambda _: "4"*64), patch.object(q, "read", wraps=q.read) as read, \
                patch.object(q.subprocess, "run", return_value=SimpleNamespace(stdout="c\n")) as run:
            read.side_effect = lambda path: (dict(nuget_sha256="4"*64) if path.name == "profile.json"
                                             else json.loads(path.read_text()))
            self.assertEqual(replay()["slot"], 1)
            sample.write_text(json.dumps(dict(json.loads(sample.read_text()), transactions=ids[::-1])))
            with self.assertRaises(ValueError):
                replay()
            self.assertEqual(run.call_count, 1)

    def test_joint_report_excludes_signer_data(self):
        trials = []
        for i, pattern in enumerate(("sparse", "staggered", "irregular")):
            row = dict(source="a", binaries={}, service="s", corpus="c", profile="p", pattern=pattern,
                       seed=None, gas=1, genesis=0, beacon_genesis=i, users=32768, epochs=[], finalized="f", tenants={},
                       proof_blocks=1, nonpositive_blocks=0, signature_bytes=2, proof_bytes=1, savings_pct=50,
                       sent_to_peer_ms=dict(count=32768, over_12s=0, max=12000), publication_ms=dict(maximum=20),
                       sample={}, handoffs=[], clock={}, devices=[1, 2, 3],
                       history=dict(validator_fingerprints=list(range(i*32, i*32+32))))
            trials.append(dict(public8288=row, silver=dict(genesis=1, slots=64, positions=384, final_epoch=3,
                                                          finalized="f", duties={}, signing_records=1344)))
        self.assertNotIn("fingerprints", json.dumps(compare(trials)))
        for key, value in (("beacon_genesis", 1), ("service", "other"), ("users", 1), ("history", trials[2]["public8288"]["history"])):
            with self.assertRaises(ValueError):
                compare([dict(trials[0], public8288=dict(trials[0]["public8288"], **{key: value})), *trials[1:]])
