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

    def test_watch_reset_after_finality_only(self):
        reset = "[Errno 54] Connection reset by peer"
        healthy = [357, 10, 9, "root", "0", False, False]
        last = json.dumps([100, [healthy]*3])
        lines = ["HTTP Error 503: Service Unavailable", last, reset, reset]
        self.assertEqual(q.silver_watch(lines, 9, "root"), lines[:2])
        self.assertEqual(len(lines), 4)
        for bad in ([reset], [last, reset, last], ["[broken", reset],
                    [json.dumps([100, [healthy]*2]), reset]):
            with self.assertRaises(ValueError):
                q.silver_watch(bad, 9, "root")
        for index, value in ((0, 287), (2, 8), (3, "other"), (4, "1"), (5, True), (6, True)):
            node = healthy.copy()
            node[index] = value
            with self.assertRaises(ValueError):
                q.silver_watch([json.dumps([100, [healthy, healthy, node]]), reset], 9, "root")

    def test_experimental_worker_requires_matching_bundle(self):
        setup = dict(self.setup, capacity_policy="adaptive", reduced_tenants=[],
                     cuda_worker=cuda_service.POLICY_WORKER,
                     sha256={**self.setup["sha256"], **cuda_service.POLICY_HASHES})
        self.assertEqual(q.validate_setup(setup), "sparse")
        for change in (dict(cuda_worker=None), dict(cuda_worker="unknown"), dict(sha256=self.setup["sha256"]),
                       dict(service=cuda_service.REVISION), dict(reduced_tenants=[1, 2])):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(setup, **change))
        del setup["cuda_worker"]
        with self.assertRaises(ValueError):
            q.validate_setup(setup)

    def test_rc3_worker_and_tenant_isolation(self):
        import tenant_ops
        setup = dict(self.setup, capacity_policy="adaptive", reduced_tenants=[],
                     cuda_worker=cuda_service.T4_WORKER,
                     sha256={**self.setup["sha256"], **cuda_service.T4_HASHES})
        self.assertEqual(q.validate_setup(setup), "sparse")
        policy = dict(json.loads(Path(__file__).with_name("tenants.example.json").read_text()),
                      cuda_worker=cuda_service.T4_WORKER, silver_gpu=3)
        self.assertEqual(tenant_ops.plan(policy)[1]["binaries"], cuda_service.T4_HASHES)
        for change in (dict(silver_gpu="separate-host"), dict(silver_gpu=2), dict(lanes=[1, 2]),
                       dict(cuda_worker="unknown"), dict(cuda_worker=None)):
            with self.assertRaises(ValueError):
                tenant_ops.plan(dict(policy, **change))
        for key, digest in cuda_service.POLICY_HASHES.items():
            with self.subTest(key=key), self.assertRaises(ValueError):
                q.validate_setup(dict(setup, sha256={**setup["sha256"], key: digest}))
        for worker in (None, cuda_service.POLICY_WORKER):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(setup, cuda_worker=worker))

    def single_capture(self, path, third, duplicate=False):
        with (path/"gpu-t4").open("w") as stream:
            for t in range(0, 21, 2):
                for i in (0, 1, third):
                    uid = 1 if duplicate and i == third else i + 1
                    stream.write(f"1970/01/01 00:00:{t:02d}.000, {i}, Tesla T4, 60, 4000, "
                                 f"GPU-11111111-2222-3333-4444-{uid:012x}\n")

    def test_rc3_single_host_mixed(self):
        from public_results import publish
        self.single_capture(self.root, 3)
        reports = self.reports()
        for report in reports:
            row = report["public8288"]
            row.update(gpu_layout="gcp-t4-single", devices=q.gpu_samples(self.root, 0, 20, "gcp-t4-single"))
            row["binaries"].update(cuda_service.T4_HASHES)
        self.assertIn("Silver on GPU 3", publish(reports))
        for report in reports:
            report["public8288"]["binaries"].update(cuda_service.POLICY_HASHES)
        with self.assertRaisesRegex(ValueError, "wrong CUDA bundle"):
            compare(reports)
        for third, duplicate in [(2, False), (3, True)]:
            self.single_capture(self.root, third, duplicate)
            with self.assertRaises(ValueError):
                q.gpu_samples(self.root, 0, 20, "gcp-t4-single")

    def test_rc3_single_host_short(self):
        from bundle_report import pair
        paths = [self.root/"raw", self.root/"recursive"]
        for mode, path in enumerate(paths):
            path.mkdir()
            self.single_capture(path, 2)
            result = dict(mode=mode, genesis_time=0, offsets=[0, 4, 8, 12], blocks=[dict(wait=8, count=1024)]*4,
                          source="abc", service=cuda_service.AGGREGATE_SPEED,
                          cuda_worker=cuda_service.T4_WORKER, genesis_validators_root=str(mode),
                          signing=dict(validator_fingerprints=list(range(mode*32, mode*32+32))),
                          sha256={**self.setup["sha256"], **cuda_service.T4_HASHES, "lcli": "9"*64})
            (path/"summary.json").write_text(json.dumps(result))
        self.assertEqual(len(pair(paths, "gcp-t4-single")["runs"]), 2)
        with self.assertRaisesRegex(ValueError, "wrong layout"):
            pair(paths, "gcp-t4")
        self.single_capture(paths[1], 3)
        with self.assertRaises(ValueError):
            pair(paths, "gcp-t4-single")
        self.single_capture(paths[1], 2)
        result["sha256"].update(cuda_service.POLICY_HASHES)
        (paths[1]/"summary.json").write_text(json.dumps(result))
        with self.assertRaisesRegex(ValueError, "wrong T4 bundle"):
            pair(paths, "gcp-t4-single")

    def test_pinned_setup(self):
        self.assertEqual(q.validate_setup(self.setup), "sparse")
        for change in (dict(users=16384), dict(staggered=True), dict(arrival_seed="2"),
                       dict(profile="legacy"), dict(cpu_split=dict(execution=[1], consensus=[1])),
                       dict(sha256={**self.setup["sha256"], "v6.proof": "0"*64})):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(self.setup, **change))

    def test_adaptive_capacity_requires_explicit_matching_controls(self):
        adaptive = dict(self.setup, capacity_policy="adaptive", reduced_tenants=[])
        self.assertEqual(q.validate_setup(adaptive), "sparse")
        for change in (dict(reduced_tenants=[]), dict(reduced_tenants=[True, 2]),
                       dict(capacity_policy="adaptive"), dict(reduced_tenants=[1]),
                       dict(capacity_policy="fixed", reduced_tenants=[])):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(self.setup, **change))

    def test_capacity_evidence(self):
        def group(*limits):
            return [{"plan": {"unit_limit": n}} for n in limits]
        self.assertEqual(q.adaptive_limits(group(5, 2, 0, 5)),
                         dict(normal=2, reduced=1, probing=1))
        for limits in ((), (0, 2), (5, None), (5, 3), (5, False)):
            with self.assertRaises(ValueError):
                q.adaptive_limits(group(*limits))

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

    def reports(self):
        trials = []
        digest="1"*64
        root="0x"+digest
        for i, pattern in enumerate(("sparse", "staggered", "irregular")):
            row = dict(
                source=self.setup["el_commit"],binaries=self.setup["sha256"],
                service=self.setup["service"],corpus=digest,profile=self.setup["profile"],pattern=pattern,
                seed="8288" if i==2 else None, gas=3300000 if i else 3000000, genesis=root,
                genesis_time=100,beacon_genesis=f"0x{i+1:064x}",users=32768,epochs=[2,205],finalized=root,
                tenants={str(j):dict(users=16384,blocks=300,configured=s,aggregates=300,
                         aggregate_us=dict(p95=999000,maximum=5000000),
                         builder_us=dict(p95=1100000,maximum=5100000),effective_sessions=dict(PIP3=0,LIV3=300))
                         for j,s in enumerate(("pip3","liv3"),1)},
                tenant_binding=dict(revision=1,plan_sha256=digest,instances=[digest,"b"*64]),
                proof_blocks=600,nonpositive_blocks=0,signature_bytes=185008128,proof_bytes=92504064,
                savings_pct=50,sent_to_peer_ms=dict(count=32768,p50=7000,p95=8000,over_8s=1,over_12s=0,max=12000),
                publication_ms=dict(maximum=20,p95=10),sample=dict(slot=2,block=root,beacon_root=root,
                    proof_sha256=digest,commitment=root,sample_sha256=digest),
                handoffs=[0,0],clock=dict(changes=[],sha256=digest),
                devices={name:dict(samples=1000,peak_memory_mib=1000,peak_utilization=90,sha256=digest)
                    for name in ("Tesla P40 #0","Tesla P40 #1","NVIDIA GeForce RTX 2080 Ti #0")},
                history=dict(validator_fingerprints=[f"{x:064x}" for x in range(i*32,i*32+32)]))
            trials.append(dict(public8288=row,silver=dict(genesis=1,slots=4096,positions=24576,final_epoch=129,
                finalized=root,ptc_expected=24500,duties=dict(payload_publications=24500,aggregate_headers=16384),
                signing_records=1344,ledger_sha256=digest)))
        return trials

    def gpu_capture(self, *, silver=3, name="Tesla T4", interval=2, idle=False):
        for host, ids in [("el", [1, 2]), ("silver", [silver])]:
            with (self.root / ("gpu-" + host)).open("w") as f:
                for t in range(0, 21, interval):
                    for i, ident in enumerate(ids):
                        busy = 0 if idle and host == "silver" else 80
                        f.write(f"1970/01/01 00:00:{t:02d}.000, {i}, {name}, {busy}, 4096, "
                                f"GPU-11111111-2222-3333-4444-{ident:012x}\n")

    def test_t4_utc_and_legacy_telemetry(self):
        self.gpu_capture()
        capture = q.gpu_samples(self.root, 0, 20, "gcp-t4")
        self.assertEqual(len(capture), 3)
        self.assertEqual(capture["silver Tesla T4 #0"]["samples"], 11)
        for host, names in [("16", ["Tesla P40"]*2), ("80", ["NVIDIA GeForce RTX 2080 Ti"])]:
            with (self.root / ("gpu-10.1.1." + host)).open("w") as f:
                for t in range(0, 21, 2):
                    for i, name in enumerate(names):
                        f.write(f"1970/01/01 08:00:{t:02d}.000, {i}, {name}, 70, 1024\n")
        lab = q.gpu_samples(self.root, 0, 20)
        self.assertEqual(set(lab), set(self.reports()[0]["public8288"]["devices"]))
        self.assertNotIn("uuid_sha256", lab["Tesla P40 #0"])

    def test_t4_telemetry_rejects_mismatch(self):
        for args in [dict(silver=1), dict(name="Tesla P40"), dict(interval=10), dict(idle=True)]:
            with self.subTest(args=args), self.assertRaises(ValueError):
                self.gpu_capture(**args)
                q.gpu_samples(self.root, 0, 20, "gcp-t4")
        self.gpu_capture()
        p = self.root/"gpu-el"
        original = p.read_text()
        for bad in [original.replace("000000000001", "000000000009", 1),
                    original.replace("GPU-", "gpu-", 1), original.replace("00:00:", "08:00:")]:
            p.write_text(bad)
            with self.assertRaises(ValueError):
                q.gpu_samples(self.root, 0, 20, "gcp-t4")

    def test_t4_short_pair(self):
        from bundle_report import pair
        paths = []
        for mode in [0, 1]:
            directory = self.root / str(mode)
            directory.mkdir()
            paths.append(directory)
            with patch.object(self, "root", directory):
                self.gpu_capture()
            result = dict(mode=mode, genesis_time=0, offsets=[0, 4, 8, 12], blocks=[dict(wait=8, count=1024)]*4,
                          source="abc", service=cuda_service.AGGREGATE_SPEED,
                          cuda_worker=cuda_service.POLICY_WORKER, genesis_validators_root=str(mode),
                          signing=dict(validator_fingerprints=list(range(mode*32, mode*32+32))),
                          sha256=dict.fromkeys(["el", "workload", "lighthouse", "lcli", "profile.json",
                                                "v6.proof", *cuda_service.POLICY_HASHES], "abc"))
            (directory/"summary.json").write_text(json.dumps(result))
        self.assertEqual(len(pair(paths, "gcp-t4")["runs"]), 2)
        with patch.object(self, "root", paths[1]):
            self.gpu_capture(silver=4)
        with self.assertRaisesRegex(ValueError, "changed GPU assignment"):
            pair(paths, "gcp-t4")

    def test_t4_joint_report(self):
        from public_results import publish
        self.gpu_capture()
        reports = self.reports()
        for trial in reports:
            trial["public8288"].update(gpu_layout="gcp-t4", devices=q.gpu_samples(self.root, 0, 20, "gcp-t4"))
        self.assertEqual(compare(reports)["gpu_layout"], "gcp-t4")
        public = publish(reports)
        self.assertIn("NVIDIA T4", public)
        lane = reports[1]["public8288"]["devices"]["silver Tesla T4 #0"]
        self.assertNotIn(lane["uuid_sha256"], public)
        lane["uuid_sha256"] = "a"*64
        with self.assertRaisesRegex(ValueError, "changed GPU assignment"):
            compare(reports)
        reports[1] = self.reports()[1]
        with self.assertRaisesRegex(ValueError, "mixed GPU layouts"):
            compare(reports)

    def test_public_tables(self):
        from public_results import publish
        trials=self.reports()
        for trial in trials:
            row=trial["public8288"]
            for extra in [row["tenants"]["1"], row["sample"],row["clock"],row["sent_to_peer_ms"],
                          row["publication_ms"],trial["silver"]["duties"],row["binaries"]]:
                extra["secret"]="PRIVATE"
        self.assertNotIn("PRIVATE",json.dumps(compare(trials)))
        text = publish(trials)
        self.assertNotIn("PRIVATE", text)
        self.assertNotIn("fingerprints", text)
        self.assertEqual(text.count("50.00%"),3)
        for bad in (5000001,0,False,float("nan"),"PRIVATE"):
            trials[1]["public8288"]["tenants"]["1"]["aggregate_us"]["maximum"]=bad
            with self.assertRaises(ValueError):
                publish(trials)

    def test_invalid_nested_measurements(self):
        for key,bad in [
            ("tenant_binding.plan_sha256","3"*64),("tenant_binding.instances",["2"*64]*2),
            ("devices",{}),("tenants.1.effective_sessions.LIV3",299),("tenants.2.users",True),
            ("tenants.1.builder_us.p95",-1),("publication_ms.maximum",500),
            ("sample.commitment","bad"),("sample.proof_sha256","bad"),("clock.changes",["PRIVATE"]),
            ("sent_to_peer_ms.over_12s",False),("sent_to_peer_ms.max",12000.1),
            ("tenants.1.aggregates",301),("handoffs",[301,0])]:
            trials=self.reports()
            d=trials[0]["public8288"]
            parts=key.split(".")
            for field in parts[:-1]:
                d=d[field]
            d[parts[-1]]=bad
            with self.subTest(key=key),self.assertRaises((TypeError,ValueError)):
                compare(trials)

    def test_worker_bundle_consistency_across_trials(self):
        trials = self.reports()
        for trial in trials:
            b = trial["public8288"]["binaries"]
            trial["public8288"]["binaries"] = {**b, **cuda_service.POLICY_HASHES}
        self.assertEqual(compare(trials)["binaries"]["profile-prover"], cuda_service.POLICY_HASHES["profile-prover"])
        trials[0]["public8288"]["binaries"].update(cuda_service.SPEED_HASHES)
        with self.assertRaises(ValueError):
            compare(trials)
        for trial in trials:
            trial["public8288"]["binaries"]["profile-prover"] = "0"*64
        with self.assertRaises(ValueError):
            compare(trials)

    def test_joint_report_excludes_signer_data(self):
        trials = self.reports()
        self.assertNotIn("fingerprints", json.dumps(compare(trials)))
        for key, value in (("beacon_genesis", trials[1]["public8288"]["beacon_genesis"]), ("service", "other"), ("users", 1), ("seed", "1"),
                           ("gas", 3300000), ("genesis_time", 20000), ("savings_pct", float("nan")),
                           ("proof_bytes", 1), ("history", trials[2]["public8288"]["history"])):
            with self.assertRaises(ValueError):
                compare([dict(trials[0], public8288=dict(trials[0]["public8288"], **{key: value})), *trials[1:]])

        for key, value in (("ptc_expected", 24499), ("final_epoch", 128), ("positions", 24575)):
            with self.assertRaises(ValueError):
                compare([dict(trials[0], silver=dict(trials[0]["silver"], **{key: value})), *trials[1:]])

    def test_handoff_requires_one_timely_partner_result_before_builder(self):
        block = dict(sha256="p", operation="aggregate", producer=1, height=17, trees=3, aggregate_us=1500000)
        trace = ('P0 aggregation timing proof_sha256=p stage=final configured=pip3 session=LIV3 success=true '
                 'ops=AGG3 restored=0 uploaded=0 small_cpu=false local_hit=false remote_hit=false trees=3 total_us=1300000')
        event = ('P8 paired handoff success=true proof_sha256=p reason=dial trees=3 '
                 'elapsed_us=1400000 remaining_us=2000000')
        build = 'P0 builder timing proof_sha256=p number=17'
        def check(lines):
            return q.check_handoffs(lines, 1, [block], "pip3")
        self.assertEqual(check([trace, event, build]), 1)
        self.assertEqual(check([trace, build]), 0)
        for bad in ([trace],[build,trace],[trace,build,build],[trace,build,event], [trace.replace("1300000","1500001"),build], [trace, event], [event, trace, build], [trace, event, event, build],
                    [trace, event.replace("2000000", "1949999"), build],
                    [trace, event.replace("1400000", "1299999"), build],
                    [trace, event, build.replace("17", "18")],
                    [trace.replace("pip3", "liv3"), event, build],
                    [trace.replace("trees=3", "trees=2"), event, build],
                    [trace.replace("local_hit=false", "local_hit=true"), event, build]):
            with self.assertRaises(ValueError):
                check(bad)

    def test_irregular_seed_is_fixed_for_qualification(self):
        setup = dict(self.setup, mixed_gas=3300000, arrival_seed="8288")
        self.assertEqual(q.validate_setup(setup), "irregular")
        for change in (dict(arrival_seed="8289"), dict(staggered=True), dict(session_control="paired")):
            with self.assertRaises(ValueError):
                q.validate_setup(dict(setup, **change))
