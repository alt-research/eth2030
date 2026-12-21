import unittest
from cuda_service import split_cpus
import hashlib

from signed import native_library, workload_seeds
from pathlib import Path

from cuda_service import AGGREGATE_SPEED, SPEED_HASHES, service_revision
from cuda_service import HASHES, REVISION, bundle_files, genesis_lead, local_workers, validate_capture


class DeploymentTests(unittest.TestCase):
    def setUp(self):
        self.meta = dict(backend="cuda", service=REVISION,
                         sessions=["liv3", "pip3"], sha256=HASHES.copy())

    def test_cpu_split(self):
        default = dict(paired=True, mixed=True)
        self.assertIsNone(split_cpus(None, [], paired=False, mixed=False))
        self.assertEqual(split_cpus("8,0", [0, 1, 8, 9], **default),
                         dict(consensus=[0, 8], execution=[1, 9]))
        for invalid in ("", "0,", "0,0", "0,1", "2", "-1", "0-1", "0, 1"):
            with self.assertRaises(ValueError):
                split_cpus(invalid, [0, 1], **default)
        for paired, mixed in [(False, True), (True, False)]:
            with self.assertRaises(ValueError):
                split_cpus("0", [0, 1], paired=paired, mixed=mixed)

    def test_independent_test_keys(self):
        legacy = [hashlib.sha256(b"public8288-test-only"+bytes([i])).digest() for i in range(16)]
        self.assertEqual(workload_seeds(False), legacy)
        self.assertEqual(len(set(legacy + workload_seeds(True) + workload_seeds(True))), 48)

    def test_pinned_native_library(self):
        for cpu, path in [("x86_64", "x64"), ("aarch64", "arm64")]:
            self.assertEqual(native_library("Linux", cpu), f"runtimes/linux-{path}/native/liblean_pq_native.so")
        self.assertEqual(native_library("Darwin", "arm64"), "runtimes/osx/native/liblean_pq_native.dylib")
        for os, arch in [("Linux", "i686"), ("Windows", "arm64")]:
            with self.assertRaises(ValueError):
                native_library(os, arch)

    def test_genesis_lead(self):
        self.assertEqual(genesis_lead(None, None, 0, False), 40)
        self.assertEqual(genesis_lead("120", "bundle", 12, False), 120)
        for value in ["", "39", "301", "nan", "-1"]:
            with self.assertRaises(ValueError):
                genesis_lead(value, "bundle", 12, False)
        for args in [(None, 12, False), ("bundle", 1, False), ("bundle", 12, True)]:
            with self.assertRaises(ValueError):
                genesis_lead("120", *args)

    def test_local_worker_bounds(self):
        self.assertEqual(local_workers(None, None, 0, False), {})
        self.assertEqual(local_workers("2", "bundle", 2084, False),
                         dict(RAYON_NUM_THREADS="2", TOKIO_WORKER_THREADS="2", GOMAXPROCS="2"))
        for args in [("2", None, 32, False), ("2", "bundle", 32, True),
                     ("2", "bundle", 0, False), ("0", "bundle", 32, False),
                     ("5", "bundle", 32, False)]:
            with self.assertRaises(ValueError):
                local_workers(*args)

    def test_opt_in_aggregate_speed(self):
        self.assertEqual(service_revision(None, "cuda"), REVISION)
        self.assertEqual(service_revision(AGGREGATE_SPEED, "cuda"), AGGREGATE_SPEED)
        validate_capture(dict(self.meta, service=AGGREGATE_SPEED, sha256=SPEED_HASHES))
        for bad in ("", "020d0412c", "0"*40, "HEAD"):
            with self.assertRaises(ValueError):
                service_revision(bad, "cuda")
        with self.assertRaises(ValueError):
            service_revision(AGGREGATE_SPEED, None)
        for revision, hashes in [(AGGREGATE_SPEED, HASHES), (REVISION, SPEED_HASHES)]:
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, service=revision, sha256=hashes))

    def test_both_orders(self):
        validate_capture(self.meta)
        self.meta["sessions"].reverse()
        validate_capture(self.meta)
        self.assertEqual(set(bundle_files("dir", 2)), {Path("dir") / k for k in HASHES})

    def test_no_implicit_downgrade(self):
        for change in [dict(backend="cpu"), dict(backend="metal"), dict(service="0"*40),
                       dict(sessions=["liv3"]*2), dict(sha256={})]:
            with self.assertRaises(ValueError):
                validate_capture({**self.meta, **change})
        for key in HASHES:
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, sha256={**HASHES, key: "0"*64}))
        for path, n in [("", 2), ("dir", 0), ("dir", 1)]:
            with self.assertRaises(ValueError):
                bundle_files(path, n)

    def test_explicit_control_only(self):
        for mode in ("pip3", "liv3"):
            validate_capture(dict(self.meta, sessions=[mode]*2, session_control=mode))
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, sessions=[mode]*2))
            with self.assertRaises(ValueError):
                validate_capture(dict(self.meta, session_control=mode))
        with self.assertRaises(ValueError):
            validate_capture(dict(self.meta, sessions=["rsm3"]*2, session_control="rsm3"))

    def test_reduced_tenants(self):
        from cuda_service import reduced_tenants
        self.assertEqual(reduced_tenants(None, False), [])
        self.assertEqual(reduced_tenants("1", True), [1])
        self.assertEqual(reduced_tenants("1,2", True), [1, 2])
        for invalid in ("0", "", "1,1", "2,1", "1, 2", "both"):
            with self.assertRaises(ValueError):
                reduced_tenants(invalid, True)
        with self.assertRaises(ValueError):
            reduced_tenants("2", False)

    def test_paired_control_requires_distinct_routes(self):
        for pair in [self.meta["sessions"], self.meta["sessions"][::-1]]:
            validate_capture(dict(self.meta, sessions=pair, session_control="paired"))
        with self.assertRaises(ValueError):
            validate_capture(dict(self.meta, sessions=["pip3"]*2, session_control="paired"))

    def test_old_capture(self):
        old = Path(__file__).with_name("silver-service.txt").read_text().strip()
        validate_capture(dict(service=old))
        with self.assertRaises(ValueError):
            validate_capture(dict(service=REVISION))
