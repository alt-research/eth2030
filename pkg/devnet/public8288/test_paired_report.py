import unittest

from paired_report import cold_pair, delays, paired_trace, plans


class PairReportTests(unittest.TestCase):
    def test_paired_trace_order_and_binding(self):
        def row(n, **kw):
            return dict(time=f"2026-12-20T00:00:0{n}Z", proof_sha256="a"*64, **kw)

        first = row(1, trees="3", small_cpu="false", uploaded="0", ops="AGG3")
        last = row(4, trees="0", small_cpu="false", uploaded="0", ops='""', local_hit="true")
        node = row(2, inputs="2", claims="32", trees="3", cached="false")
        check = lambda nodes, end=5: paired_trace([first, last], nodes, row(end), 32)
        self.assertEqual(check([node]), (last, "verified_subtree"))
        after = row(6, inputs="2", claims="32", trees="0", cached="true")
        self.assertEqual(check([after], 3), (first, "aggregate"))
        first.update(job="2", stage="prepare", preempted="false")
        last.update(job="0", stage="final", preempted="false")
        node["job"] = "2"
        self.assertEqual(check([node]), (last, "verified_subtree"))
        for wrong in ("0", "1", ""):
            with self.assertRaises(ValueError):
                check([dict(node, job=wrong)])
        first.update(job="0", stage="final")
        last.update(job="2", stage="prepare")
        self.assertEqual(check([dict(after, job="2")], 3), (first, "aggregate"))
        first.update(job="2", stage="prepare")
        last.update(job="0", stage="final")
        for bad in ([], [node, node], [dict(node, proof_sha256="b"*64)],
                    [dict(node, claims="31")], [dict(node, trees="4")], [after]):
            with self.assertRaises(ValueError):
                check(bad)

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

    def test_reduced_capacity_requires_two_eligible_included_origins(self):
        plan = dict(pool=32, units=2, aged=False, estimated_saved=-100, early_origins=2)
        block = dict(plan=plan, block=3, slot=1, producer=1, signatures=32)
        log = ("time=1970-01-01T00:01:44Z P3 wait policy timestamp=104 kept=32 due_selected=0 "
               "oldest_due_ms=0 unit_limit=2 early_origins=2 youngest_early_ms=4000")
        def verify(row=log, batch=2, sent=100):
            submissions = [dict(batch=1, tx=["a"], sent=99), dict(batch=batch, tx=["b"], sent=sent)]
            plans([block], [[row]], 100, submissions, [dict(block=3, transactions=["a", "b"])], [1])

        verify()
        for bad in (dict(batch=1), dict(sent=100.01)):
            with self.assertRaises(ValueError):
                verify(**bad)
        for a, b in (("4000", "3999"), ("4000", "8000"), ("limit=2", "limit=5"),
                     ("origins=2", "origins=1"), ("selected=0", "selected=1")):
            with self.assertRaises(ValueError):
                verify(log.replace(a, b))

    def test_projection_bound_to_log_and_submission(self):
        plan = dict(pool=16, units=1, aged=True, estimated_saved=-100, planning_us=500)
        block = dict(plan=plan, slot=1, block=3, producer=1, signatures=16)
        log = ("time=1970-01-01T00:01:41.350Z P3 wait policy timestamp=104 kept=16 "
               "due_selected=16 oldest_due_ms=4900 unit_limit=5 wait_target_ms=4600")

        def verify(line=log, sent=96.4):
            ids = list(range(16))
            plans([block], [[line]], 100, [dict(batch=1, tx=ids, sent=sent)],
                  [dict(block=3, transactions=ids)])

        verify()
        # At slot 683 the slow admission left only 3.8 seconds of
        # local age at the preceding FCU. Check the P6 projection and
        # reject a shortened target under either historical reserve.
        projected = log.replace("4600", "3350").replace("4900", "3800")
        verify(projected+" reserve_ms=2000", sent=97.5)
        for invalid in (projected, projected+" reserve_ms=1250",
                        projected+" reserve_ms=1700", projected.replace("3350", "3000")+" reserve_ms=2000"):
            with self.assertRaises(ValueError):
                verify(invalid)
        for bad in (log.replace("4600", "4000"), log.replace("4900", "4599"),
                    log.replace("41.350", "42.350")):
            with self.assertRaises(ValueError):
                verify(bad)
        with self.assertRaises(ValueError):
            verify(sent=97.)

    def test_gas_split_requires_two_live_leaves_and_shortfall(self):
        log = ("time=1970-01-01T00:01:41.350Z P3 wait policy timestamp=104 kept=32 "
               "due_selected=0 oldest_due_ms=0 unit_limit=2 wait_target_ms=4100 reserve_ms=1250 "
               "gas_split=true gas_limit=3000000 gas_required=3202018")

        def verify(line, count=32):
            plan = dict(pool=64, units=2, aged=False, gas_split=True,
                        estimated_saved=-2100, planning_us=500)
            block = dict(plan=plan, slot=1, block=3, producer=1, signatures=32)
            rows = [dict(batch=i, tx=list(range(16*i, 16*i+16)), sent=100.) for i in range(4)]
            plans([block], [[line]], 100, rows, [dict(block=3, transactions=list(range(count)))])

        verify(log)
        for old, new in [("3000000", "3202018"), ("1250", "750"), ("1250", "1300"),
                         ("true", "false"), ("limit=2 ", "limit=5 ")]:
            with self.assertRaises(ValueError):
                verify(log.replace(old, new))
        with self.assertRaises(ValueError):
            verify(log, 31)

    def test_probe_allows_only_exact_import(self):
        plan = dict(pool=32, units=1, aged=True, estimated_saved=-100)
        block = dict(plan=plan, slot=1, producer=1, signatures=16, operation="verified_leaf")
        log = ("P3 wait policy timestamp=104 kept=16 due_selected=16 oldest_due_ms=8000 "
               "unit_limit=0 exact=true")
        plans([block], [[log]], 100)
        for bad in (log.replace("true", "false"), log.replace("kept=16", "kept=32")):
            with self.assertRaises(ValueError):
                plans([block], [[bad]], 100)
        with self.assertRaises(ValueError):
            plans([dict(block, operation="AGG3")], [[log]], 100)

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
