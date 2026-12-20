import unittest

from paired_report import cold_pair, delays, plans


class PairReportTests(unittest.TestCase):
    def fixture(self, offset, degraded=False):
        def clock(s):
            return f"time=2026-12-20T00:00:{s+offset:02d}Z"

        lines = []
        if degraded:
            lines.append("P3 subtree failed lane=1 index=1")
        for i in range(5):
            stamp = clock(1+(i if degraded else i//2))
            digest = f"{i:064x}"
            lane = 0 if degraded else i % 2
            part = f"{stamp} proof_sha256={digest} trees=1 "
            lines.append(part+"P0 aggregation timing success=true uploaded=0 small_cpu=false ops=AGG3")
            lines.append(part+f"P3 verified subtree elapsed_us=800000 cached=false lane={lane} "
                         + (f"index={i} inputs=16 claims=256" if i < 4 else "index=-1 inputs=4 claims=1024"))
        calls = 5+int(degraded)
        lines.append(clock(5)+f" P3 preparation elapsed_us=5000000 calls={calls} wait_us=1 "
                     "success=true children=64 compacted=64 trees=5")
        return lines, dict(elapsed_us=4999999, trees=5, calls=calls, sha256=digest)

    def test_both_leases_and_repair(self):
        for degraded in (False, True):
            first, root = self.fixture(0, degraded)
            second, _ = self.fixture(6, degraded)
            def check(other):
                return cold_pair([first, other], [root, root])
            for b in check(second):
                self.assertEqual(b["overlap_us"], 0 if degraded else 1600000)
                self.assertEqual(b["repairs"], int(degraded))
            with self.assertRaises(ValueError):
                check(self.fixture(3, degraded)[0])
            for i in range(len(second)):
                with self.assertRaises(ValueError):
                    check(second[:i]+second[i+1:])
            for key, value in [("lane=1", "lane=0"), ("cached=false", "cached=true"),
                               ("ops=AGG3", "ops=PRE3"), ("inputs=4", "inputs=16"),
                               ("index=1", "index=2"), ("claims=256", "claims=255")]:
                with self.assertRaises(ValueError):
                    check([l.replace(key, value) for l in second])

    def test_two_route_outage(self):
        first, root = self.fixture(40, True)
        second, _ = self.fixture(46, True)
        failure = ["time=2026-12-20T00:00:05Z P3 subtree failed lane=0 index=0",
                   "time=2026-12-20T00:00:05Z P3 subtree failed lane=1 index=1",
                   "time=2026-12-20T00:00:06Z P3 preparation elapsed_us=1000000 calls=2 wait_us=1 "
                   "success=false children=64 compacted=64 trees=0"]
        def check(extra):
            return cold_pair([extra+first, second], [root, root])
        self.assertGreater(check(failure)[0]["retry_delay_us"], 30000000)
        for source, bad in [("06Z", "13Z"), ("trees=0", "trees=5"), ("calls=2", "calls=1"),
                            ("lane=0", "lane=1"), ("success=false", "success=true")]:
            with self.assertRaises(ValueError):
                check([l.replace(source, bad) for l in failure])

    def test_age_exception_requires_selected_due_work(self):
        plan = dict(pool=32, units=2, aged=True, estimated_saved=-100)
        block = dict(plan=plan, slot=1, producer=2, signatures=16)
        log = "P3 wait policy timestamp=104 kept=16 due_selected=1 oldest_due_ms=8000"
        plans([block], [[], [log]], 100)
        self.assertEqual(plan["due_selected"], 1)
        for logs in ([], [log, log], [log+" unit_limit=0"], [log+" unit_limit=3"], [log.replace("=1 ", "=0 ")], [log.replace("8000", "7999")],
                     [log.replace("=16", "=15")], [log.replace("104", "105")]):
            with self.assertRaises(ValueError):
                plans([block], [[], logs], 100)

    def test_split_and_preload_wait(self):
        inputs = [dict(sent=95, admitted=96, tx=["a", "b"])]
        entries = [dict(block=i, transactions=[tx]) for i, tx in enumerate("ab")]
        chain = [dict(block=0, slot=1, peer_envelope_import_ms=100),
                 dict(block=1, slot=2, peer_envelope_import_ms=200)]
        result = delays(100, inputs, entries, chain)
        self.assertEqual(result["sent_to_peer"]["max"], 13200)
        self.assertEqual(result["active_to_peer"]["over_8s"], 1)
        self.assertEqual(result["admission_to_slot"]["max"], 12000)
        for bad in (94, float("nan"), 105):
            with self.assertRaises(ValueError):
                delays(100, [dict(inputs[0], admitted=bad)], entries, chain)
