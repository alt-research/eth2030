import copy
from pathlib import Path
from types import SimpleNamespace
import tempfile
import unittest
from unittest.mock import patch

import t4_fresh as fresh
import t4_matrix as matrix
import t4_policy


class FreshTests(unittest.TestCase):
    def test_rc3_claim_order_and_signature_boundaries(self):
        data = b"a"*36 + b"b"*36 + b"x"*5646 + b"y"*5646
        messages = b"1"*32 + b"2"*32
        self.assertEqual(fresh.unpack(data, messages, 2, 1), [
            b"a"*36 + b"1"*32 + bytes(4) + b"x"*5646,
            b"b"*36 + b"2"*32 + bytes(4) + b"y"*5646,
        ])
        for source, hashes in ((data[:-1], messages), (data, messages[1:]),
                               (b"b"*36 + data[36:], messages), (b"z"*36 + data[36:], messages)):
            with self.assertRaises(ValueError):
                fresh.unpack(source, hashes, 2, 1)

    def test_check_before_executing_workload(self):
        with tempfile.TemporaryDirectory() as tmp, patch("t4_fresh.subprocess.check_output") as call:
            root = Path(tmp)
            (root/"users.bin").write_bytes(b"")
            with self.assertRaises(ValueError):
                fresh.batches(root)
            call.assert_not_called()

    def test_fixed_host_plan(self):
        plan = dict(candidate="shared", checks=8, threads=0, lanes=2, pack="auto", sizes=[4096], rounds=9)
        fresh.check_config(SimpleNamespace(**plan))
        for key, value in dict(candidate="device", checks=1, threads=1, lanes=1, sizes=[512], rounds=8).items():
            with self.assertRaises(ValueError):
                fresh.check_config(SimpleNamespace(**{**plan, key: value}))

    def pair(self):
        base = next(v for v in t4_policy.reference()["matrix"] if v["profile"] == "6" and v["n"] == 4096)
        leaves = [dict(device=i//2, lane=i%2, trees=5) for i in range(8)]*2
        rows = [dict(base, trial=i, leaves=leaves, root_trees=5, leaf_s=1, root_s=1, verify_s=0.1,
                     return_s=2, input_sha256=base["input_sha256"] if i == 8 else f"{i:064x}") for i in range(9)]
        rows[0].update(return_s=7, leaf_s=6)
        inv = dict.fromkeys(["7/cpu", "7/profile-prover", "7/liblean_pq_native.so", "leanvm-sidecar", "leanvm-profiles"], "x")
        inv.update({"registry": fresh.CONTROL, "6/cpu": fresh.CPU})
        old = dict(devices=list(range(4)), worker=matrix.CANDIDATE, service=matrix.SERVICE, inventory=inv,
                   host_plan=vars(matrix.HostPlan(8, 0, "shared")), telemetry=[dict(mib=6000, utilization=80)]*4,
                   resident=True, registered=False, layout="el", profile="6", lanes=2, packing="auto",
                   corpus=fresh.USERS, kernel_worker=matrix.CANDIDATE, samples=rows)
        new = copy.deepcopy(old)
        new["kernel_worker"] = fresh.REVISION
        new["inventory"]["registry"] = fresh.REGISTRY
        return old, new

    def test_paired_work_and_proofs(self):
        old, new = self.pair()
        stats = fresh.compare(old, new)["candidate"]
        self.assertEqual((stats["cold_s"], stats["warm"]["return_s"], stats["misses"]), (7, 2, 1))
        for mutate in (lambda r: r["samples"].pop(),
                       lambda r: r["samples"][2].update(proof_sha256="different"),
                       lambda r: r["samples"][3].update(input_sha256=r["samples"][1]["input_sha256"]),
                       lambda r: r["samples"][4]["leaves"][2].update(trees=0),
                       lambda r: r["samples"][4]["leaves"][1].update(lane=0),
                       lambda r: r["samples"][5].update(root_trees=0),
                       lambda r: r["samples"][6].update(verify_s=0),
                       lambda r: r["inventory"].update({"6/cpu": "other"}),
                       lambda r: r["inventory"].update({"leanvm-sidecar": "other"})):
            broken = copy.deepcopy(new)
            mutate(broken)
            with self.assertRaises(ValueError):
                fresh.compare(old, broken)

    def test_pipeline_preserves_pair_checks(self):
        old, new = self.pair()
        new.update(kernel_worker=fresh.PIPELINE, fleet_sha256=fresh.PIPELINE_FLEET, precheck=2,
                   host_plan=vars(matrix.HostPlan(16, 0, "shared")))
        new["inventory"]["registry"] = fresh.PIPELINE_REGISTRY
        for row in new["samples"]:
            row.update(root_device=1, root_call_s=0.9)
        self.assertEqual(fresh.compare(old, new)["candidate"]["warm"]["return_s"], 2)
        offset = dict(new, offset_ms=300, fleet_sha256=fresh.OFFSET_FLEET)
        self.assertEqual(fresh.compare(old, offset)["candidate"]["warm"]["return_s"], 2)
        with self.assertRaises(ValueError):
            fresh.compare(old, dict(offset, offset_ms=0))
        for mutate in (lambda r: r["samples"][1].update(root_device=4),
                       lambda r: r["samples"][2].update(root_call_s=5),
                       lambda r: r["samples"][3].update(proof_sha256="wrong"),
                       lambda r: r.update(fleet_sha256="wrong"),
                       lambda r: r.update(precheck=1),
                       lambda r: r["host_plan"].update(checks=8)):
            broken = copy.deepcopy(new)
            mutate(broken)
            with self.assertRaises(ValueError):
                fresh.compare(old, broken)

    def test_recursive_worker_needs_exact_registry_and_offset(self):
        old, new = self.pair()
        new.update(kernel_worker=fresh.RECURSION, pack_root=True, fleet_sha256=fresh.OFFSET_FLEET,
                   offset_ms=300, precheck=2, host_plan=vars(matrix.HostPlan(16, 0, "shared")))
        new["inventory"]["registry"] = fresh.RECURSION_REGISTRY
        for row in new["samples"]:
            row.update(root_device=0, root_call_s=0.75)
        self.assertEqual(fresh.compare(old, new)["candidate"]["warm"]["root_s"], 1)
        for change in (dict(pack_root=False), dict(kernel_worker=fresh.PIPELINE),
                       dict(offset_ms=0, fleet_sha256=fresh.PIPELINE_FLEET),
                       dict(inventory=dict(new["inventory"], registry=fresh.PIPELINE_REGISTRY))):
            with self.assertRaises(ValueError):
                fresh.compare(old, dict(new, **change))
        tiled = dict(new, kernel_worker=fresh.TILES)
        with self.assertRaises(ValueError):
            fresh.compare(old, tiled)
        tiled["inventory"]["registry"] = fresh.TILES_REGISTRY
        self.assertEqual(fresh.compare(old, tiled)["candidate"]["warm"]["root_s"], 1)
        with self.assertRaises(ValueError):
            fresh.compare(old, dict(tiled, pack_root=False))

    def test_batch_release_and_dispatch(self):
        import t4_batch
        old, new = self.pair()
        new.update(kernel_worker=t4_batch.DUAL, pack_root=True, fleet_sha256=fresh.OFFSET_FLEET,
                   offset_ms=300, precheck=2, host_plan=vars(matrix.HostPlan(16, 0, "shared")), batch="shared")
        new["inventory"]["registry"] = t4_batch.DUAL_REGISTRY
        for row in new["samples"]:
            row.update(root_device=0, root_call_s=0.75)
        new["batch_cards"] = [
            dict(processes=1, lanes=2, leaf=36, root=9 if i == 0 else 0, builds=5, same=85,
                 shared=135 if i == 0 else 90) for i in range(4)
        ]
        self.assertEqual(fresh.compare(old, new)["candidate"]["warm"]["return_s"], 2)
        with self.assertRaises(ValueError):
            fresh.compare(old, dict(new, batch="tables"))
        with self.assertRaises(ValueError):
            fresh.compare(old, dict(new, batch_cards=new["batch_cards"][::-1]))
        new["inventory"]["registry"] = t4_batch.WIDE_REGISTRY
        with self.assertRaises(ValueError):
            fresh.compare(old, new)
        import t4_overlap
        new.update(kernel_worker=t4_overlap.REVISION,
                   overlap=dict(fusion="compact", wait_us=3500, hits=[],
                                launches=[dict(single=520, pair=10)]+[dict(single=432, pair=0)]*3))
        with self.assertRaises(ValueError):
            fresh.compare(old, new)
        new["inventory"]["registry"] = t4_overlap.REGISTRY
        self.assertEqual(fresh.compare(old, new)["candidate"]["warm"]["return_s"], 2)
        new["overlap"]["launches"][0]["single"] -= 1
        with self.assertRaises(ValueError):
            fresh.compare(old, new)
        import t4_workload
        new.pop("overlap")
        new.update(kernel_worker=t4_workload.REVISION, work=dict(mode="host",
                   cards=[dict(builds=1, uses=45 if i == 0 else 36, merged=0, retries=0) for i in range(4)]))
        with self.assertRaises(ValueError):
            fresh.compare(old,new)
        new["inventory"]["registry"] = t4_workload.REGISTRY
        self.assertEqual(fresh.compare(old,new)["candidate"]["warm"]["return_s"],2)
        new["work"]["cards"][0]["uses"] -= 1
        with self.assertRaises(ValueError):
            fresh.compare(old,new)
