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
            self.assertLess(int(env["LEANVM_GPU_LIMIT_MB"])*2, 15360)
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
