import json
import tempfile
import unittest
from copy import deepcopy
from pathlib import Path

import tenant_ops as ops

FINAL = (
    'msg="P0 aggregation timing" stage=final configured=pip3 session=LIV3 '
    "success=true local_hit=false total_us=5000000 gate_us=5 remote_us=50 verify_us=9"
)


class TenantOps(unittest.TestCase):
    def setUp(self):
        self.policy = ops.load(Path(__file__).with_name("tenants.example.json"))
        self.next = deepcopy(self.policy)
        self.next["revision"] += 1
        self.a, self.b = self.next["tenants"]

    def test_pair_preemption_is_not_a_final_failure(self):
        abort = ('msg="P0 aggregation timing" stage=prepare configured=pip3 job=1 '
                 'preempted=true success=false proof_sha256=""')
        result = ops.timings([abort, FINAL], "pip3")
        self.assertEqual((result["attempts"], result["pair_preemptions"], result["alerts"]), (1, 1, []))
        for bad in ("prepare", "job=1", "pip3", '""', "success=false"):
            with self.assertRaises(ValueError):
                ops.timings([abort.replace(bad, "bad"), FINAL], "pip3")
        for failure in (abort.replace("preempted=true", "preempted=false"),
                        abort.replace("preempted=true", ""), FINAL.replace("true", "false")):
            self.assertTrue(ops.timings([failure, FINAL], "pip3")["alerts"])

    def test_input_validation_tail(self):
        current = FINAL + " validate_us=1864042"
        report = ops.timings([current, FINAL], "pip3")
        self.assertEqual(report["latency_us"]["validate"], dict(maximum=1864042, p95=1864042, count=1))
        with self.assertRaises(ValueError):
            ops.timings([FINAL + " validate_us=5000001"], "pip3")

    def test_plan(self):
        registry, plan = ops.plan(self.policy)
        self.assertEqual(len(registry["routes"]), 2)
        self.assertEqual(registry["tenants"][0]["clients"][0]["routes"], ["alpha"])
        self.assertNotIn(self.a["certificates"][0], json.dumps(plan))
        for service in plan["services"]:
            args = service["argv"]
            self.assertNotIn("--region", args)
            self.assertEqual(args[args.index("--max-sessions") + 1], "8")
            self.assertEqual(args[args.index("--profiles") + 1], "6")
        self.assertEqual([r["CUDA_VISIBLE_DEVICES"] for r in plan["services"]], ["0", "1"])
        for i, (name, row) in enumerate(plan["builders"].items()):
            flags = row["el_flags"]
            self.assertEqual(
                flags[flags.index("--public8288.socket") + 1], f"/run/public8288/{name}/{i}.sock"
            )
            self.assertEqual(len(row["relays"]), 2)
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "plan"
            ops.emit(self.policy, None, out, None)
            with self.assertRaises(FileExistsError):
                ops.emit(self.policy, None, out, None)
            with self.assertRaises(FileNotFoundError):
                ops.emit(self.policy, None, Path(tmp) / "other", Path(tmp))
            self.assertFalse((Path(tmp) / "other").exists())

    def test_limits_and_isolation(self):
        for field, value in [
            ("lanes", [0, 0]),
            ("silver_gpu", 1),
            ("unknown", True),
            ("service", "old"),
            ("revision", True),
        ]:
            with self.assertRaises(ValueError):
                ops.validate(dict(self.policy, **{field: value}))
        for field, value in (
            ("peer_rate", 0),
            ("sessions_per_client", 17),
            ("upload_credits", 33),
            ("peer_jobs", False),
            ("peer_burst", 2**32),
        ):
            with self.assertRaises(ValueError):
                ops.validate(dict(self.policy, limits=dict(self.policy["limits"], **{field: value})))
        for field in ["name", "region", "certificates"]:
            with self.assertRaises(ValueError):
                ops.validate(dict(self.policy, tenants=[self.a, dict(self.b, **{field: self.a[field]})]))
        with self.assertRaises(ValueError):
            ops.unique([("a", 0), ("a", 0)])

    def test_reserved_server_identity(self):
        self.a["name"] = "server"
        with self.assertRaises(ValueError):
            ops.validate(self.next)

    def test_rotation_and_retirement(self):
        old = self.a["certificates"][0]
        self.a["certificates"].append("c" * 64)
        registry, _ = ops.plan(self.next, self.policy)
        self.assertEqual(len(registry["tenants"][0]["clients"]), 2)
        with self.assertRaises(ValueError):
            ops.plan(self.next)
        rotated = deepcopy(self.next)
        rotated["revision"] += 1
        rotated["tenants"][0]["certificates"].pop(0)
        with self.assertRaises(ValueError):
            ops.plan(rotated, self.next)
        rotated["revoked"] = [old]
        ops.plan(rotated, self.next)
        with self.assertRaises(ValueError):
            ops.plan(self.next, rotated)
        with self.assertRaises(ValueError):
            ops.plan(dict(rotated, revision=4, revoked=[]), rotated)
        with self.assertRaises(ValueError):
            ops.plan(dict(rotated, revision=4, tenants=[self.a, self.b]), rotated)
        retired = dict(rotated, revision=4, tenants=[self.b], revoked=[old, "c" * 64])
        with self.assertRaises(ValueError):
            ops.plan(retired, rotated)
        retired["retired_regions"] = [self.a["region"]]
        ops.plan(retired, rotated)
        with self.assertRaises(ValueError):
            ops.plan(
                dict(retired, revision=5, tenants=[self.b, dict(self.a, certificates=["d" * 64])]), retired
            )

    def test_rollback_or_movement(self):
        self.a["certificates"], self.b["certificates"] = self.b["certificates"], self.a["certificates"]
        with self.assertRaises(ValueError):
            ops.plan(self.next, self.policy)
        self.policy["tenants"][0]["generation"] = 3
        self.next["tenants"] = deepcopy(self.policy["tenants"])
        self.next["tenants"][0]["generation"] = 2
        with self.assertRaises(ValueError):
            ops.plan(self.next, self.policy)

    def test_faults(self):
        self.assertFalse(ops.timings([FINAL], "pip3")["alerts"])
        result = ops.timings(
            [
                FINAL.replace("5000000", "5000001"),
                'msg="P8 paired handoff" success=false error="private"',
                'msg="P3 worker recovery" success=true',
                FINAL.replace("final", "recovery"),
            ],
            "pip3",
        )
        self.assertEqual(result["over_5s"], 1)
        self.assertEqual(result["recoveries"], 1)
        self.assertEqual(len(result["alerts"]), 2)
        self.assertNotIn("private", str(result))
        for lines in (
            [],
            [FINAL + " success=false"],
            [FINAL.replace("pip3", "liv3")],
            [FINAL.replace("gate_us=5", "gate_us=-5")],
        ):
            with self.assertRaises(ValueError):
                ops.timings(lines, "pip3")
        with tempfile.TemporaryDirectory() as tmp:
            a, b = Path(tmp) / "a", Path(tmp) / "b"
            a.write_text(FINAL)
            b.write_text(FINAL.replace("pip3", "liv3").replace("success=true", "success=false"))
            self.assertFalse(ops.report(self.policy, {"alpha": a, "beta": b})["healthy"])
            with self.assertRaises(ValueError):
                ops.report(self.policy, {"alpha": a, "beta": a})
            with self.assertRaises(ValueError):
                ops.report(self.policy, {"alpha": a})
