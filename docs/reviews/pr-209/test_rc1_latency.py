import json
from pathlib import Path
import unittest

from rc1_latency import replay


class ReplayTests(unittest.TestCase):
    def test_visibility_is_local_to_the_producer(self):
        rows = [dict(sent=0, admitted=0.1, seen=1.1)]
        slots = [dict(cut=1, target=4, peer=4.2, producer=1)]
        self.assertEqual(replay(rows, slots, 2, False)["pending"], 1)
        slots[0]["producer"] = 2
        self.assertEqual(replay(rows, slots, 2, False)["peak_ms"], 4200)

    def test_wait_floor_and_full_groups(self):
        rows = [dict(sent=0, admitted=0.1, seen=0.2)] * 3
        slots = [dict(cut=3.1, target=6, peer=6.2, producer=1)]
        self.assertEqual(replay(rows, slots, 2, True)["groups"], 0)
        self.assertEqual(replay(rows, slots, 3, True)["payloads"], {48: 1})
        slots.append(dict(cut=7, target=10, peer=10.2, producer=1))
        self.assertEqual(replay(rows, slots, 2, True)["pending"], 1)

    def test_deadline_is_strict_and_includes_peer_time(self):
        rows = [dict(sent=0, admitted=0.1, seen=0.2)]
        slots = [dict(cut=9, target=12, peer=12, producer=2)]
        self.assertEqual(replay(rows, slots, 2, True)["over_12s"], 0)
        slots[0]["peer"] += 0.001
        self.assertEqual(replay(rows, slots, 2, True)["over_12s"], 1)

    def test_reconcile_closed_evidence(self):
        results = json.loads(Path(__file__).with_name("rc1-latency.json").read_bytes())
        for pattern, run in results.items():
            self.assertEqual(sum(int(n)*v for n, v in run["sizes"].items()), 32768)
            self.assertEqual(sum(run["savings_bytes"].values()), run["net_bytes"])
            self.assertEqual(sum(run["operations"].values()), sum(run["sizes"].values()) - run["sizes"]["0"])
            if pattern != "irregular":
                self.assertEqual(run["transaction_ms"]["sent_to_peer"]["over_12s"], 0)
        run = results["irregular"]
        last = run["last_chance"]
        self.assertEqual(run["transaction_ms"]["sent_to_peer"]["over_12s"], run["late_groups"]*16)
        self.assertEqual(sum(last["group_weighted_pool"].values()), run["late_groups"])
        self.assertEqual(last["selected_32_due"], last["both_units_used"])
        worst = run["worst"]
        elapsed = worst["rpc_ms"] + worst["admission_to_slot_ms"] + worst["peer_ms"]
        self.assertAlmostEqual(elapsed, run["transaction_ms"]["sent_to_peer"]["max"], places=3)
        for model in run["sensitivity"].values():
            self.assertEqual(model["pending"], 0)
            self.assertEqual(sum(int(n)*v for n, v in model["payloads"].items()), 32768)
