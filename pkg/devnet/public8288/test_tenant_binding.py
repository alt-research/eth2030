import hashlib
import json
import socket
import ssl
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import cuda_service
import tenant_binding as binding
import tenant_recovery
from tenant_ops import emit, load


class RouteBinding(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory(dir="/tmp")
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.plan = self.root / "plan"
        self.sessions = ["pip3", "liv3"]
        self.policy = load(Path(__file__).with_name("tenants.example.json"))
        for i, t in enumerate(self.policy["tenants"]):
            der = bytes([i])
            t["generation"] = i + 5
            t["certificates"] = [hashlib.sha256(der).hexdigest()]
            folder = self.root / t["name"]
            folder.mkdir()
            (folder / "cert.pem").write_text(ssl.DER_cert_to_PEM_cert(der))
            for lane in range(2):
                sock = socket.socket(socket.AF_UNIX)
                self.addCleanup(sock.close)
                sock.bind(str(folder / f"{lane}.sock"))
        (self.root / "admission").mkdir()
        emit(self.policy, None, self.plan, self.root, self.root)

    def bind(self):
        return binding.bind(self.plan, self.root, self.sessions)

    def test_explicit_worker_binding(self):
        worker = cuda_service.POLICY_WORKER
        with self.assertRaises(ValueError):
            binding.bind(self.plan, self.root, self.sessions, worker=worker)
        self.plan = self.root / "candidate"
        emit(dict(self.policy, cuda_worker=worker), None, self.plan, self.root, self.root)
        with self.assertRaises(ValueError):
            self.bind()
        with patch.object(binding, "handshake", side_effect=lambda path, *args: path.stem.encode() * 16):
            _, evidence = binding.bind(self.plan, self.root, self.sessions, worker=worker)
        binding.check_archive(self.plan, self.sessions, evidence, worker=worker)
        with self.assertRaises(ValueError):
            binding.check_archive(self.plan, self.sessions, evidence)
        with self.assertRaises(ValueError):
            binding.check_archive(self.plan, self.sessions, evidence, legacy_cap=True, worker=worker)

    def test_launch_flags(self):
        with patch.object(
            binding, "handshake", side_effect=lambda path, *args: path.stem.encode() * 16
        ) as probe:
            flags, evidence = self.bind()
        binding.check_binding(evidence)
        binding.check_archive(self.plan, self.sessions, evidence)
        with self.assertRaises(ValueError):
            binding.check_archive(self.plan, self.sessions, dict(evidence, plan_sha256="c" * 64))
        self.assertEqual(probe.call_count, 12)
        self.assertEqual(sum(call.args[-1] for call in probe.call_args_list), 4)
        for i, args in enumerate(flags):
            self.assertNotIn("--public8288.pair-low-capacity", args)
            t = self.policy["tenants"][i]
            for key, value in {
                "generation": str(i + 5),
                "region": t["region"],
                "session": t["session"],
                "socket": str(self.root / t["name"] / f"{i}.sock"),
                "pair-socket": str(self.root / t["name"] / f"{1 - i}.sock"),
            }.items():
                self.assertEqual(args[args.index("--public8288." + key) + 1], value)
        self.assertNotIn("alpha", str(evidence))
        with self.assertRaises(ValueError):
            binding.check_binding(dict(evidence, instances=["a" * 64] * 2))

    def test_fixed_cap_archive_only(self):
        policy, plan, _ = binding.read_plan(self.plan, self.root, self.sessions)
        registry = load(self.plan / "routes.json")
        for b in plan["builders"].values():
            b["el_flags"].insert(3, "--public8288.pair-low-capacity")
        (self.plan / "plan.json").write_text(json.dumps(plan))
        evidence = dict(revision=policy["revision"], instances=["a"*64, "b"*64],
                        plan_sha256=binding.digest([policy, registry, plan]))
        binding.check_archive(self.plan, self.sessions, evidence, legacy_cap=True)
        with self.assertRaises(ValueError):
            binding.check_archive(self.plan, self.sessions, evidence)
        with self.assertRaises(ValueError):
            binding.read_plan(self.plan, self.root, self.sessions)

    def test_recovery_plan(self):
        package = self.root / "local"
        package.write_bytes(b"verifier")
        original = load

        def local(path):
            if path.name == "profile.json":
                return {"nuget_sha256": hashlib.sha256(b"verifier").hexdigest()}
            return original(path)

        with patch.object(tenant_recovery, "load", side_effect=local):
            _, env = tenant_recovery.live_environment(self.plan, self.root, package, package)
        self.assertEqual(env["P3_RECOVERY_REGION"], self.policy["tenants"][0]["region"])
        self.assertEqual(env["P3_RECOVERY_GENERATION"], "5")
        self.assertEqual(env["P8_HANDOFF_SOCKET"], str(self.root / "alpha/1.sock"))
        self.assertEqual(env["P3_RECOVERY_SOCKET"], str(self.root / "alpha/0.sock"))

    def test_recovery_receipt(self):
        row = {"plan_sha256": "a" * 64, "source": "b" * 40, "passed": sorted(tenant_recovery.TESTS)}
        tenant_recovery.check_receipt(row, row, row["source"])
        for bad in (dict(row, source="x"), dict(row, plan_sha256="z"), dict(row, passed=row["passed"][:1])):
            with self.assertRaises(ValueError):
                tenant_recovery.check_receipt(bad, row, row["source"])

    def test_no_silent_skips(self):
        passed = [json.dumps({"Test": t, "Action": "pass"}) for t in tenant_recovery.TESTS]
        self.assertEqual(len(tenant_recovery.checked_actions(passed)), 2)
        for bad in (passed[:1], passed * 2, [passed[0], passed[1].replace("pass", "skip")]):
            with self.assertRaises(ValueError):
                tenant_recovery.checked_actions(bad)

    def test_wrong_lane_or_alias(self):
        with patch.object(binding, "handshake", return_value=b"a" * 16), self.assertRaises(ValueError):
            self.bind()
        with (
            patch.object(binding, "handshake", side_effect=lambda path, *args: str(path).encode()),
            self.assertRaises(ValueError),
        ):
            self.bind()
        path = self.root / "alpha/1.sock"
        path.unlink()
        with patch.object(binding, "handshake", return_value=b"a" * 16), self.assertRaises(ValueError):
            self.bind()

    def test_wrong_certificate_or_stale_plan(self):
        with self.assertRaises(ValueError):
            binding.read_plan(self.plan, self.root, self.sessions[::-1])
        (self.root / "beta/cert.pem").write_bytes((self.root / "alpha/cert.pem").read_bytes())
        with self.assertRaises(ValueError):
            self.bind()

    def test_mismatched_registry(self):
        for name in ("routes", "plan", "policy"):
            path = self.plan / f"{name}.json"
            original = path.read_bytes()
            path.write_bytes(original.replace(b"alpha", b"delta"))
            with self.assertRaises((ValueError, FileNotFoundError)):
                self.bind()
            path.write_bytes(original)
