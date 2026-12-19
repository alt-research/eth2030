import unittest
from tempfile import TemporaryDirectory
from unittest.mock import patch
from pathlib import Path

from cpu_affinity import install, layout, set_masks, unit_name


class AffinityTests(unittest.TestCase):
    def test_siblings(self):
        for cores in ({i: [i, i+8] for i in range(8)}, {i: [2*i, 2*i+1] for i in range(8)}):
            p = layout(cores, "p40")
            self.assertFalse(p["builder"] & p["mixed"])
            self.assertEqual(p["builder"] | p["mixed"], layout(cores, "silver")["silver"])
            for cpus in p.values():
                self.assertEqual(len(cpus), 6)
                for i, pair in cores.items():
                    self.assertIn(len(cpus.intersection(pair)), (0,) if i < 2 else (0, 2))

    def test_unknown_topology(self):
        for cores in ({}, {i: [0, 1] for i in range(8)}):
            with self.assertRaises(ValueError):
                layout(cores, "p40")

    @patch("cpu_affinity.os.sched_setaffinity", create=True)
    @patch("cpu_affinity.threads")
    def test_check_only_and_rollback(self, tasks, pin):
        tasks.return_value = {Path("/tmp/1"): {1, 2}}
        with self.assertRaises(RuntimeError):
            set_masks({"builder": {1}}, False)
        pin.assert_not_called()
        with patch.object(Path, "exists", return_value=True):
            with self.assertRaises(RuntimeError):
                set_masks({"builder": {1}}, True)
        self.assertEqual(pin.call_args_list[-1].args, (1, {1, 2}))

    @patch("cpu_affinity.reload_units")
    @patch("cpu_affinity.subprocess.check_output")
    def test_persist_only_managed_units(self, show, reload):
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            name = unit_name("builder")
            (root/name).touch()
            target = root/(name+".d")/"60-public8288-cpu.conf"
            roles = {"builder": {2, 3, 10, 11}}
            show.return_value = "0-15"
            with self.assertRaises(RuntimeError):
                install(roles, root)
            self.assertFalse(target.exists())
            show.return_value = "2-3,10-11"
            install(roles, root)
            install(roles, root)
            self.assertIn("CPUAffinity=2 3 10 11", target.read_text())
            target.write_text("external")
            with self.assertRaises(RuntimeError):
                install(roles, root)
            self.assertEqual(target.read_text(), "external")
