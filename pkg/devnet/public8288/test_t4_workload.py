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
