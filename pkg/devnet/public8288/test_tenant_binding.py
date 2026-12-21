import hashlib
import socket
import ssl
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import tenant_binding as binding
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
