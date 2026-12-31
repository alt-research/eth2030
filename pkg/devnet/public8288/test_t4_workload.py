import unittest

import t4_workload as work


class WorkloadTests(unittest.TestCase):
    def test_clean_environment(self):
        env = {"T4_PLAN":"1","T4_EARLY":"1"}
        work.configure(env, "sparse")
        self.assertEqual(env, {"T4_SPARSE":"1","T4_EARLY":"1"})
        work.configure(env, "control")
        self.assertNotIn("T4_SPARSE", env)
        with self.assertRaises(KeyError):
            work.configure(env, "bad")

    def test_one_build_per_card_and_retries(self):
        cards = [dict(leaf=1,root=0)]*3+[dict(leaf=1,root=1)]
        logs = [f"index|{d}|1|8192|7\n" for d in range(1,5)]
        with self.assertRaises(ValueError):
            work.events("host",logs,cards)
        logs[-1] += "index|4|0|8192|7\n"
        self.assertEqual(work.events("host",logs,cards)["cards"][-1]["uses"],2)
        logs[-1] += "segments|4|6|0\nindex|4|0|8192|7\n"
        self.assertEqual(work.events("recursive",logs,cards)["cards"][-1]["retries"],1)
        for mode in ("host","control","short"):
            with self.assertRaises(ValueError):
                work.events(mode,logs,cards)
        for change in ("index|4|1|8192|7", "index|4|0|2048|3", "segments|4|7|1"):
            with self.assertRaises(ValueError):
                work.events("recursive", logs[:-1]+[logs[-1]+change], cards)

    def test_serial_fallback_only_once(self):
        root = "lane|91|0|other"
        trace = [root]+[f"child_walk|{i}|unwritten" for i in reversed(range(6))]
        trace += ["segments|91|6|0",root,root,root]
        self.assertEqual(work.fallback_log(trace),["unwritten"]*6)
        for broken in (trace[1:],trace[:1]+trace[2:],trace+["segments|91|6|0"],
                       trace+["child_walk|5|fault"],trace[:-1]):
            with self.assertRaises(ValueError):
                work.fallback_log(broken)
