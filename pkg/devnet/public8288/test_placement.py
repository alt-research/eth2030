import unittest
from placement import BUILDER, GIB, VC, NODES, check_limits, check_masks, coverage


class PlacementTests(unittest.TestCase):
    def setUp(self):
        self.memory = {"high":14*GIB, "max":16*GIB, "current":GIB, "peak":2*GIB,
                       "swap.max":0, "swap.current":0}
        self.events = dict(high=0, max=0, oom=0, oom_kill=0)

    def test_thread_escape_or_disappearance(self):
        self.assertEqual(check_masks([{0}, BUILDER], BUILDER), 2)
        self.assertTrue(VC.isdisjoint(NODES))
        for masks in ([], [set()], [VC, {2,3}]):
            with self.assertRaises(ValueError):
                check_masks(masks, VC)

    def test_memory_faults(self):
        check_limits(self.memory, self.events)
        for k in ("swap.max", "swap.current", "max", "high", "peak"):
            with self.assertRaises(ValueError):
                check_limits({**self.memory, k:1}, self.events)
        for k in self.events:
            with self.assertRaises(ValueError):
                check_limits(self.memory, {**self.events, k:1})

    def test_both_hosts_cover_entire_window(self):
        rows = []
        for t in (0, 40, 80):
            rows += [dict(role="silver", time=t, vc=list(VC), nodes=list(NODES), available_kib=1),
                     dict(role="builder", time=t, cpus=list(BUILDER), memory=self.memory, events=self.events)]
        self.assertEqual(coverage(rows, 1, 79)["max_builder_bytes"], 2*GIB)
        for i in range(len(rows)):
            with self.assertRaises(ValueError):
                coverage(rows[:i]+rows[i+1:], 1, 79)
