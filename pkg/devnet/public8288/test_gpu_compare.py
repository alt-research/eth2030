import hashlib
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

    def test_recorded_matrix(self):
        import json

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
