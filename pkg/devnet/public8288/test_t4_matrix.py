import os
import unittest
from unittest.mock import patch

from t4_matrix import bind, peaks, placement, topology


class T4Tests(unittest.TestCase):
    def test_host_mapping(self):
        cards = [[str(i), f"GPU-{i}", "Tesla T4", "7.5", "15360"] for i in range(4)]
        cores = list(range(16))*2
        self.assertEqual(len(set(topology(cards, cores, range(32)))), 4)
        for bad in (cards[1:], cards[::-1], cards[:3]+[cards[1]]):
            with self.assertRaises(ValueError):
                topology(bad, cores, range(32))
        with self.assertRaises(ValueError):
            topology(cards, list(range(32)), range(32))
        cards[1][2] = "Tesla P40"
        with self.assertRaises(ValueError):
            topology(cards, cores, range(32))

    def test_isolated_siblings_and_limits(self):
        used = set()
        for i in range(4):
            cpus, env = placement(i, 2, "1")
            self.assertFalse(used & cpus)
            self.assertEqual({c+16 for c in cpus if c<16}, {c for c in cpus if c>=16})
            self.assertEqual(env["LEANVM_GPU_LIMIT_MB"], "13312")
            self.assertEqual(env["LEANVM_GPU_PACK_WITNESS"], "1")
            used.update(cpus)
        self.assertEqual(used, set(range(32)))
        _, cl = placement(3, 1, "auto", True)
        self.assertNotIn("LEANVM_GPU_LIMIT_MB", cl)
        self.assertNotIn("LEANVM_GPU_PACK_WITNESS", cl)
        for args in [(1,1,"auto",True), (3,2,"auto",True), (3,1,"0",True), (4,1,"0",False)]:
            with self.assertRaises(ValueError):
                placement(*args)

    def test_restore_on_start_failure(self):
        with patch.object(os, "sched_getaffinity", return_value={1,2}, create=True), \
                patch.object(os, "sched_setaffinity", create=True) as setmask, \
                patch.dict(os.environ, {"LEANVM_GPU_PACK_WITNESS":"1","LEANVM_GPU_GKR_PEER":"on"}):
            with self.assertRaises(RuntimeError), bind(3, 1, "auto", True):
                self.assertNotIn("LEANVM_GPU_GKR_PEER", os.environ)
                self.assertNotIn("LEANVM_GPU_PACK_WITNESS", os.environ)
                raise RuntimeError()
            setmask.assert_called_with(0, {1,2})
            self.assertEqual(os.environ["LEANVM_GPU_GKR_PEER"], "on")

    def test_activity_required(self):
        lines = [f"{i}, 52, 100" for i in range(4)]
        self.assertEqual(peaks(lines)[1]["mib"], 100)
        for bad in [lines[:3], lines[:3]+["3, 0, 12"], lines+["0, 125, 4"]]:
            with self.assertRaises(ValueError):
                peaks(bad)


class PolicyTests(unittest.TestCase):
    def test_bounded_audit(self):
        from concurrent.futures import Future
        from t4_matrix import drain
        waiting = [(Future(), {}) for _ in range(4)]
        with self.assertRaisesRegex(RuntimeError, "backlog"):
            drain(waiting)
        job, row = waiting[0]
        job.set_result(2.5)
        drain(waiting)
        self.assertEqual(row["verify_s"], 2.5)
        self.assertEqual(len(waiting), 2)
        waiting[0][0].set_exception(ValueError("invalid proof"))
        with self.assertRaisesRegex(ValueError, "invalid proof"):
            drain(waiting, finish=True)

    def test_rank_prefers_deadlines(self):
        from t4_policy import rank
        def samples(*values):
            return rank([dict(n=1024, return_s=v) for v in values], [1024])
        self.assertLess(samples(4, 4, 5), samples(1, 1, 5.01))
        self.assertLess(samples(2, 2, 3), samples(1, 2, 4))

    def test_tuning_guards(self):
        import json
        from pathlib import Path
        from tempfile import TemporaryDirectory
        import t4_policy as policy
        baseline = policy.reference()
        identity = dict(devices=["a", "b", "c", "d"], inventory={"registry":"x"})
        refs = {r["n"]:r for r in baseline["matrix"] if r["profile"] == "6"}
        with TemporaryDirectory() as tmp:
            folder = Path(tmp)
            for lanes in (1, 2):
                rows = [dict(refs[n], trial=t, return_s=3/lanes, leaves=[dict(device=0, lane=0, trees=1)]*(n//256))
                        for t in range(3) for n in policy.SIZES]
                run = dict(**identity, lanes=lanes, packing="auto", profile="6", layout="mixed",
                           telemetry=[dict(mib=12000, utilization=99)]*4, samples=rows,
                           silver=[dict(slot=0, seconds=0.2, trees=1, verify_s=2)])
                path = folder/f"mixed-{lanes}-auto-6-3.json"
                path.write_text(json.dumps(run))

            def pick():
                return policy.choose(folder, "mixed", [1024], identity, baseline)[0]

            self.assertEqual(pick(), 2)
            for changed in (dict(devices=["other"]), dict(inventory={}), dict(samples=rows[:-1]),
                            dict(silver=[]), dict(silver=[dict(run["silver"][0], seconds=1.01)]),
                            dict(samples=[dict(rows[0], proof_sha256="foreign")]+rows[1:]),
                            dict(samples=[dict(rows[0], root_trees=0)]+rows[1:]),
                            dict(telemetry=[dict(mib=13313, utilization=1)]*4)):
                path.write_text(json.dumps(dict(run, **changed)))
                with self.assertRaises(ValueError):
                    pick()

    def test_resident_rejects_stale_or_failed_reply(self):
        from io import BytesIO
        import struct
        from t4_matrix import GUESTS, resident
        hello = f"LPW1 6 {GUESTS['6']} 36 36 5646 16 cpu leanSPHINCS rate=2 CHK3,VFY3,AGG3\n".encode()
        ok = struct.pack(">4sIII", b"OKW1", 0, 0, 0)
        for reply in (ok, b"ERR1"+bytes(12), b"", b"OKW1"+struct.pack(">III", 1, 1, 0)):
            with patch("t4_matrix.subprocess.Popen") as popen:
                proc = popen.return_value.__enter__.return_value
                proc.stdout = BytesIO(hello+ok+reply)
                proc.stdin = BytesIO()
                proc.poll.return_value = None
                with self.assertRaisesRegex(ValueError, "CPU verification failed"), resident("cpu", "6") as verify:
                    verify(b"one")
                    verify(b"two")
                proc.kill.assert_called_once()


class LaunchTests(unittest.TestCase):
    def test_isolated_routes(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        import t4_launch
        with TemporaryDirectory() as tmp:
            path = Path(tmp)/"routes.json"
            def command(device):
                return t4_launch.launch_args("service", "root", {"silver/cuda":"p9"}, device,
                                              True, 2, path, "tls", 9555)
            path.write_text('{"routes":[{"profile":"6"}]}')
            args, workers, cl = command(0)
            self.assertEqual((workers, cl), (2, False))
            self.assertIn("127.0.0.1:9555", args)
            self.assertNotIn("--silver-worker-sha256", args)
            with self.assertRaises(ValueError):
                command(3)
            path.write_text('{"routes":[{"profile":"9"}]}')
            args, workers, cl = command(3)
            self.assertEqual((workers, cl), (1, True))
            self.assertIn("9=p9", args)
            with self.assertRaises(ValueError):
                command(1)
            path.write_text('{"routes":[{"profile":"9"},{"profile":"6"}]}')
            with self.assertRaises(ValueError):
                command(3)


class ReportTests(unittest.TestCase):
    def test_separate_verification_and_deadlines(self):
        from t4_report import summarize
        row = dict(n=1024, proof_sha256="proof", input_sha256="records", proof_bytes=100,
                   leaf_s=4, root_s=1, return_s=5, verify_s=0.04)
        sample = summarize(dict(lanes=1, samples=[row, dict(row, return_s=5.01)],
                                telemetry=[dict(mib=100)]*4,
                                silver=[dict(seconds=0.16, verify_s=2.5, trees=1)]))
        self.assertEqual(sample["el"]["1024"]["over_5s"], 1)
        self.assertEqual(sample["silver"]["max_s"], 0.16)
        self.assertEqual(sample["silver"]["max_verify_s"], 2.5)


class LatencyTests(unittest.TestCase):
    def test_plan_is_el_only(self):
        from t4_matrix import HostPlan
        with patch.object(os, "sched_getaffinity", return_value=set(range(32)), create=True), \
                patch.object(os, "sched_setaffinity", create=True) as affinity, \
                patch.dict(os.environ, {"LEANVM_V6_CHILD_CHECKS":"16","LEANVM_V6_PROVER_THREADS":"9"}):
            with bind(1, 2, "auto"):
                self.assertNotIn("LEANVM_V6_CHILD_CHECKS", os.environ)
                self.assertNotIn("LEANVM_V6_PROVER_THREADS", os.environ)
            with bind(1, 2, "auto", plan=HostPlan(8, 2, "shared")):
                affinity.assert_called_with(0, set(range(32)))
                self.assertEqual(os.environ["LEANVM_V6_PROVER_THREADS"], "2")
                self.assertEqual(os.environ["LEANVM_V6_CHILD_CHECKS"], "8")
            self.assertEqual(os.environ["LEANVM_V6_CHILD_CHECKS"], "16")
            with self.assertRaises(ValueError), bind(3, 1, "auto", True, HostPlan()):
                pass
            for bad in (HostPlan(9), HostPlan(0), HostPlan(1,-1), HostPlan(2,2,"other")):
                with self.assertRaises(ValueError), bind(0, 1, "auto", plan=bad):
                    pass

    def test_compare_requires_fresh_complete_work(self):
        import json
        from dataclasses import asdict
        from t4_matrix import HostPlan
        import t4_latency
        import t4_policy
        baseline = t4_policy.reference()
        row = next(r for r in baseline["matrix"] if r["n"] == 4096 and r["profile"] == "6")
        leaves = [dict(trees=5, device=i%4, lane=i%2) for i in range(16)]
        samples = [dict(row, trial=i, leaves=leaves, leaf_s=4, root_s=2, return_s=6) for i in range(4)]
        identity = dict(inventory={"cpu":"same"}, devices=["a","b","c","d"])
        data = dict(**identity, layout="el", profile="6", packing="auto", resident=True,
                    lanes=2, host_plan=asdict(HostPlan(8,0,"shared")), registered=False, calibration={},
                    telemetry=[dict(mib=9000, utilization=99)]*4, silver=[], samples=samples)

        def check(**changed):
            t4_latency.check(json.dumps(dict(data, **changed)), identity, baseline, "shared-8-0-2-4")

        check()
        for changed in (dict(samples=samples[:3]), dict(inventory={}), dict(host_plan={}),
                        dict(registered=True), dict(devices=identity["devices"][::-1])):
            with self.assertRaises(ValueError):
                check(**changed)
        for changed in (dict(leaf_s=3), dict(root_s=0), dict(proof_sha256="different"),
                        dict(leaves=[dict(l,device=0) for l in leaves])):
            with self.assertRaises(ValueError):
                check(samples=[dict(samples[0], **changed)]+samples[1:])
        self.assertEqual(t4_latency.score(samples), (3, 6, 6, 6))


class StagedTests(unittest.TestCase):
    def test_pin_before_loading(self):
        import tempfile
        from pathlib import Path
        from t4_matrix import load_staged
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"cuda_fleet.py"
            path.write_bytes(b"raise RuntimeError()")
            with self.assertRaisesRegex(ValueError, "unexpected staged"):
                load_staged(path)

    def test_full_work_and_no_hidden_preparation(self):
        import t4_matrix
        from t4_staged import coverage, times
        from types import SimpleNamespace

        class Fake:
            done = 0

            def __init__(self, clients):
                pass

            def prepare(self, records, deadline):
                target = len(records)//(256*5718)
                old, self.done = self.done, target
                return dict(leaf_s=0.2, computed=list(range(old, target)), reused=old,
                            leaves=[dict(trees=1, device=3)]*(target-old))

            def finish(self, records, deadline):
                return b"root", dict(root_s=0.4, leaf_s=0.1, computed=list(range(self.done, 16)),
                                     reused=self.done, leaves=[dict(trees=1, device=2)]*(16-self.done), root_trees=1)

        with patch("t4_matrix.time.monotonic", side_effect=[0, 4, 4.6]):
            _, row = t4_matrix.staged_round(SimpleNamespace(V6Candidate=Fake), range(4), range(4096*5718), [8, 15], 5, 2)
        self.assertEqual(len(row["leaves"]), 16)
        self.assertEqual(row["root_device"], 2)
        self.assertEqual([l["device"] for l in row["leaves"]], [2]*15+[3])
        self.assertAlmostEqual(coverage(row, [8, 15]), .6)
        self.assertEqual(coverage(dict(return_s=4.6), []), 4.6)
        self.assertEqual(times([8, 2, 1])["above_two"], 1)
        for change in (dict(prepared=16), dict(final_s=.1), dict(return_s=.6),
                       dict(stages_s=[2, 3]), dict(preparation_s=0)):
            with self.assertRaises(ValueError):
                coverage(dict(row, **change), [8, 15])
        for counts in ([], [15], [15, 8], [8, 8, 15]):
            with self.assertRaises(ValueError):
                coverage(row, counts)

    def test_staged_summary_binds_every_round(self):
        import json
        from pathlib import Path
        import tempfile
        import t4_policy
        import t4_staged
        baseline = t4_policy.reference()
        ref = next(r for r in baseline["matrix"] if r["n"] == 4096 and r["profile"] == "6")
        samples = [dict(ref, trial=i, root_device=i, leaf_s=4, root_s=1.6, return_s=5.6, verify_s=.05,
                        prepared=16, root_trees=1, final_leaf_s=.01, preparation_s=3.98, final_s=1.62,
                        stages_s=[3.9], leaves=[dict(device=j%4, lane=j%2, trees=1) for j in range(16)])
                   for i in range(3)]
        trial = dict(samples=samples, staged_fleet_sha256=t4_staged.STAGED_FLEET,
                     root_order=[0, 1, 2], layout="el", profile="6", prefixes=[16], registered=True,
                     lanes=2, resident=True, host_plan={}, packing="auto", silver=[],
                     telemetry=[dict(mib=9000, utilization=99)]*4)
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)/"candidate.json"

            def check(**change):
                path.write_text(json.dumps(dict(trial, **change)))
                return t4_staged.summarize(path, {"profile": "6"}, baseline)

            report = check()
            self.assertEqual(report["full"]["above_two"], 3)
            self.assertEqual(report["final_with_cpu"]["above_two"], 0)
            for bad in (dict(registered=False), dict(root_order=[3]), dict(staged_fleet_sha256="stale"),
                        dict(samples=[dict(s, proof_sha256="wrong") for s in samples]),
                        dict(samples=[dict(s, root_trees=0) for s in samples])):
                with self.assertRaises(ValueError):
                    check(**bad)
