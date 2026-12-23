import unittest

import t4_split
from t4_split_receipt import carries
from t4_timeline import peer_counts, peer_links
from t4_workload import configure, SERVICE_OPTIONS


class SplitTests(unittest.TestCase):
    def test_separate_listeners(self):
        links = peer_links(True)
        for d in range(4):
            env = {"LEANVM_GPU_PCS_PEER": ",".join(links[d])}
            t4_split.configure(env, d, links, "duplex")
            self.assertEqual("LEANVM_GPU_PCS_PEER" in env, d >= 2)
            self.assertEqual("LEANVM_GPU_GKR_PEER" in env, d < 2)
            self.assertEqual(env.get("T4_GKR_LINK"), links[1][0] if d==3 else None)
            self.assertEqual(env["T4_ROOT_ONLY"], "1")
        t4_split.configure(env, 3, links, "missing")
        self.assertNotIn(env["T4_GKR_LINK"], {a for a,_ in links})

    def test_no_mode_leak(self):
        env = dict(T4_GKR_LINK="x", T4_ROOT_ONLY="1")
        self.assertFalse(SERVICE_OPTIONS.keys() & t4_split.OPTIONS.keys())
        configure(env, "combo")
        self.assertEqual(set(env), {"T4_PLAN","T4_BULK","T4_CHILD_LOOP","T4_FIVE","T4_CARRY"})
        configure(env, "control")
        self.assertFalse(env)

    def test_missing_versus_used(self):
        pcs = "CUDA peer PCS opened=18 recovered=0 input_bytes=303169536"
        idle = "CUDA peer GKR sums consumed=0 dual=0 waited=0 recovered=0 blocks=0"
        active = idle.replace("consumed=0","consumed=2").replace("blocks=0","blocks=348")
        lines = [pcs,pcs.replace("18","0").replace("303169536","0"),idle,idle]
        self.assertEqual(t4_split.counters("duplex",lines+[active],peer_counts)[1]["blocks"],348)
        self.assertIsNone(t4_split.counters("missing",lines+[idle],peer_counts)[1])
        for mode, records in (("duplex",lines),("duplex",lines+[idle]),("missing",lines+[active]),
                              ("missing",lines+[idle, idle]),("duplex",lines+["wrong"])):
            with self.assertRaises(ValueError):
                t4_split.counters(mode,records,peer_counts)

    def test_carry_checks_full_roots(self):
        events = ["lane|12|0|other"]
        for i in reversed(range(6)):
            events.extend([f"carry_walk|{i}|{3 if i == 5 else 2}|0|1|0",f"child_walk|{i}|complete"])
        events.extend(["carry_commit|13","segments|12|6|1"])
        trace = "\n".join(events)
        self.assertEqual(carries(trace+"\n"+trace,2)["forwarded"],26)
        for bad in (events[1:], events[:-1], events[:2]+events[1:], events[:-2]+events[-1:],
                    events+events[-2:], events[:-1]+["segments|12|6|0"]):
            with self.assertRaises(ValueError):
                carries("\n".join(bad),1)
        for old, new in (("13","12"),("segments|12","segments|14"),("complete","token"),("|0|1|0","|1|1|0")):
            with self.assertRaises(ValueError):
                carries(trace.replace(old,new),1)

    def test_sample_scope(self):
        from pathlib import Path
        from tempfile import TemporaryDirectory
        from t4_split_receipt import telemetry
        with TemporaryDirectory() as tmp:
            path = Path(tmp)/"heat.csv"
            rows = [f"date, {d}, 910, 72.22, 69, {u}, Active, Not Active, Not Active"
                    for d in range(4) for u in (49,50)]
            path.write_text("\n".join(rows))
            for card in telemetry(path)["cards"]:
                self.assertEqual((card["samples"],card["power_limited"],card["thermal_limited"]), (1,1,0))
            for bad in (rows[:-1],rows+["truncated"],[x.replace("Not Active","Unknown") for x in rows]):
                path.write_text("\n".join(bad))
                with self.assertRaises(ValueError):
                    telemetry(path)
