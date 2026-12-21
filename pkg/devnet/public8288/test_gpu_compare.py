import hashlib
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import gpu_compare as bench


class ComparisonTests(unittest.TestCase):
    def test_two_lane_layout(self):
        for n in bench.SIZES:
            devices = bench.layout(n)
            self.assertEqual(len(devices)*256, n)
            self.assertEqual(devices.count(0), devices.count(1))
            self.assertEqual(devices.count(2), n//512 if n > 512 else 0)
        with self.assertRaises(ValueError):
            bench.layout(8192)

    def test_measured_work(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            verifier = root/"target/protocols/6/cuda/profile-prover"
            verifier.parent.mkdir(parents=True)
            verifier.write_bytes(b"test binary")
            pins = {"6": dict(guest=bench.GUESTS["6"])}
            class Client:
                trees = 0
                work = 3

                def __init__(self, path):
                    self.instance = path
                    self.socket = self

                def open(self, *args, **kwargs):
                    pass

                def close(self):
                    pass

                def call(self, op, body):
                    self.trees += self.work
                    return b"proof"

            api = SimpleNamespace(ROW=1, LEAF=256, claims=lambda data, _: data,
                                  blob=bytes, PINS=pins, Session=Client)
            def run(routes):
                return bench.measure(api, root, routes, bytes(32), "6", bytes(4096), 2)

            with self.assertRaises(ValueError):
                run("abc")
            with patch.dict(bench.PROVERS, {"6": hashlib.sha256(verifier.read_bytes()).hexdigest()}), \
                    patch.object(bench.subprocess, "run") as verify:
                with self.assertRaises(ValueError):
                    run("aba")
                row = run("abc")
                self.assertEqual(len(row["leaves"]), 16)
                self.assertEqual(row["root_trees"], 3)
                self.assertTrue(verify.call_args.kwargs["check"])
                Client.work = 0
                with self.assertRaises(ValueError):
                    run("abc")

    def test_candidate_binds_local_files_and_guest(self):
        pins = {name: {"guest": guest} for name, guest in bench.GUESTS.items()}
        with tempfile.TemporaryDirectory() as tmp, patch.dict(bench.PROVERS, {"7": bench.digest(b"7")}):
            root = Path(tmp)
            builds = {}
            for n in pins:
                folder = root/n/"cuda"
                folder.mkdir(parents=True)
                (folder/"fixture.proof").write_bytes(b"fixture")
                (folder/"profile-prover").write_bytes(n.encode())
                builds[n] = dict(profile=pins[n], backend="cuda", worker="LPW1",
                                 claim=72, record=5718, children=16,
                                 files={"profile-prover": bench.digest(n.encode())},
                                 fixture=bench.digest(b"fixture"))
            builds["6"]["gpu_trees"] = {"v6_cuda": "2c5a2af0d69f66d025ee824c581af7a2c27485dd"}
            path = root/"cuda-qualified.json"
            def run():
                path.write_text(json.dumps(dict(builds=builds)))
                return bench.candidate(path, pins)
            with self.assertRaises(ValueError):
                run()
            with patch.object(bench, "V6_FIXTURE", bench.digest(b"fixture")):
                self.assertEqual(run(), (builds, bench.digest(path.read_bytes())))
                for key, value in (("children", 32), ("claim", 80), ("backend", "cpu"),
                                   ("gpu_trees", {"v6_cuda": "unreviewed"}),
                                   ("profile", pins["7"])):
                    with patch.dict(builds["6"], {key: value}), self.assertRaises(ValueError):
                        run()
                (root/"6/cuda/profile-prover").write_bytes(b"stale")
                with self.assertRaises(ValueError):
                    run()

    def test_recorded_matrix(self):
        worktree = Path(__file__).resolve().parents[3]
        evidence = json.loads((worktree/"docs/reviews/pr-209/p0-gpu-compare.json").read_text())
        for host, count in (("16", 2), ("80", 1)):
            capture = evidence["hosts"][host]
            for i in range(count):
                device = capture[f"gpu{i}"]
                self.assertGreater(device["sample"]["busy_samples"], 0)
                self.assertEqual(sorted(w["profile"] for w in device["workers"]), list("6677"))
                for worker in device["workers"]:
                    self.assertEqual(worker["device"], str(i))
                    self.assertEqual(worker["worker"], bench.PROVERS[worker["profile"]])
        rows = evidence["matrix"]
        self.assertEqual(len(rows), 24)
        self.assertEqual(bench.digest("".join(json.dumps(r)+"\n" for r in rows).encode()),
                         evidence["matrix_sha256"])
        for n in bench.SIZES:
            group = [r for r in rows if r["n"] == n]
            self.assertEqual(len({r["input_sha256"] for r in group}), 1)
            self.assertEqual(len({r["claims_sha256"] for r in group}), 1)
            for profile in ("6", "7"):
                series = [r for r in group if r["profile"] == profile]
                self.assertEqual(sorted(r["trial"] for r in series), [0, 1, 2])
                self.assertEqual(len({r["proof_sha256"] for r in series}), 1)
                for r in series:
                    self.assertEqual(r["guest"], bench.GUESTS[profile])
                    self.assertEqual(r["prover"], bench.PROVERS[profile])
                    self.assertTrue(r["verified"] and r["root_trees"] > 0)
                    self.assertEqual(tuple(l["device"] for l in r["leaves"]), bench.layout(n))
                    self.assertTrue(all(l["trees"] > 0 and l["seconds"] > 0 for l in r["leaves"]))
                    self.assertAlmostEqual(r["leaf_s"] + r["root_s"], r["return_s"])

    def test_policy_fleet_against_p0(self):
        root = Path(__file__).resolve().parents[3]/"docs/reviews/pr-209"
        original = json.loads((root/"p0-gpu-compare.json").read_bytes())["matrix"]
        report = json.loads((root/"p1-gpu-compare.json").read_bytes())
        rows = report["matrix"]
        self.assertEqual(len(rows), 24)
        self.assertEqual(bench.digest("".join(json.dumps(r)+"\n" for r in rows).encode()),
                         report["matrix_sha256"])
        self.assertEqual(report["script_sha256"], bench.digest(Path(bench.__file__).read_bytes()))
        self.assertNotEqual(report["workers"]["6"], bench.PROVERS["6"])
        self.assertEqual(report["workers"]["7"], bench.PROVERS["7"])
        for old, row in zip(original, rows):
            for field in ("profile", "trial", "n", "guest", "input_sha256", "claims_sha256",
                          "proof_sha256", "proof_bytes", "lanes"):
                self.assertEqual(row[field], old[field], field)
            self.assertEqual(row["registry"], report["registry_sha256"])
            self.assertEqual(row["verifier"], bench.PROVERS[row["profile"]])
            self.assertEqual(row["prover"], report["workers"][row["profile"]])
            self.assertTrue(row["verified"] and row["root_trees"] > 0 and row["verify_s"] > 0)
            self.assertEqual(len(row["leaves"]), row["n"]//256)
            self.assertTrue(all(l["trees"] > 0 and l["seconds"] > 0 and
                                l["lane"] in (0, 1) for l in row["leaves"]))
            self.assertEqual({l["device"] for l in row["leaves"]} | {2}, {0, 1, 2})
            self.assertAlmostEqual(row["return_s"], row["leaf_s"] + row["root_s"])
        self.assertEqual(len(report["devices"]), 3)
        self.assertEqual(len({d["transfer"]["proof_sha256"] for d in report["devices"]}), 1)
        for d in report["devices"]:
            log = d["qualification"]["lines"]
            self.assertEqual(log[-1], "Profile checks passed")
            self.assertEqual(bench.digest(("\n".join(log) + "\n").encode()),
                             d["qualification"]["log_sha256"])
            self.assertIn(d["device"][0].split(" capability")[0], log[0])
            self.assertGreater(d["sample"]["busy"], 0)
            self.assertEqual(sorted(w["profile"] for w in d["workers"]), list("6677"))
            for w in d["workers"]:
                self.assertEqual(w["sha256"], report["workers"][w["profile"]])
                self.assertEqual(w["env"]["CUDA_VISIBLE_DEVICES"], str(d["index"]))
            self.assertEqual(d["transfer"]["prover"], report["workers"]["6"])
            self.assertEqual(d["transfer"]["verifier"], bench.PROVERS["6"])
            self.assertEqual([r["mode"] for r in d["transfer"]["runs"]], ["auto", "0", "1"])
            self.assertEqual(d["max_counters"]["grinds"], 0)
            for key in ("layers", "reused", "oods", "forms", "evals", "step_sums", "slot_slices"):
                self.assertGreater(d["max_counters"][key], 0)
            if "pack_witness=false" in d["device"][0]:
                self.assertGreater(d["max_counters"]["pins"], 0)
