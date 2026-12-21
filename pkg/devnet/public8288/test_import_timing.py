import unittest
from datetime import datetime

from import_timing import arrival_delta, summarize


class ImportTimingTests(unittest.TestCase):
    def setUp(self):
        self.blocks = []
        self.log = ""
        self.cl = ""
        for n, second, key in [(1, 1, "a"), (2, 6, "b")]:
            digest = "0x"+key*64
            root = "0x"+str(n)*64
            self.blocks.append(dict(number=n, block=digest, slot=n+8))
            def line(msg, fields):
                return (f'time=2026-01-01T00:00:0{second}.050+08:00 level=INFO msg="{msg}" '
                        f'blockNumber={n} blockHash={digest} {fields}\n')
            self.log += line("P0 dependency verification timing", "dependency_us=7")
            self.log += line("P0 staged block timing", "parent_us=1 execute_us=9 checks_us=2 persist_us=4")
            self.log += line("engine_newPayload: accepted", "reconstruct_us=1 insert_us=2 register_us=3")
            self.cl += (f"Jan 01 00:00:0{second}.020 INFO  New envelope received  slot: {n+8}, root: {root}\n"
                        f"Jan 01 00:00:0{second}.055 INFO  Execution payload envelope imported  "
                        f"block_root: {root}, slot: {n+8}, source: gossip\n")

    def test_remote_utc_receipts(self):
        log = self.log.replace("+08:00", "Z")
        result = summarize(self.blocks, [log]*2, [self.cl]*2)
        self.assertEqual(result["el1"]["worst"]["arrival_to_accept_ms"], 30)
        self.assertEqual(result["el2"]["cadence"]["reached_limit_after"], [1])

    def test_first_receipt_and_stage_counts(self):
        log = self.log+self.log.replace("insert_us=2", "insert_us=1")
        data = summarize(self.blocks, [log]*2, [self.cl]*2)
        self.assertEqual(data["el1"]["durations"]["insert_us"]["max"], 2)
        self.assertEqual(data["el2"]["failures"][0]["height"], 2)
        self.assertEqual(data["el2"]["worst"]["arrival_to_accept_ms"], 30)
        self.assertEqual(data["el2"]["worst"]["dependency_us"], 7)
        self.assertEqual(arrival_delta(datetime.fromisoformat("2026-01-01T00:00:00+08:00"),
                                       "Dec 31 23:59:59.980"), 20)

    def test_deferred_gossip_requires_matching_import(self):
        deferred = self.cl.replace("New envelope received", "Deferred P0 envelope received")
        data = summarize(self.blocks, [self.log]*2, [self.cl, deferred])
        self.assertEqual(data["el2"]["sources"], {"gossip": 2})
        for bad in [deferred.replace("source: gossip", "source: http_api"),
                    deferred.replace("Execution payload envelope imported", "skipped"),
                    deferred.replace("root: 0x"+"1"*64, "root: 0x"+"a"*64, 1)]:
            with self.assertRaises(ValueError):
                summarize(self.blocks, [self.log]*2, [self.cl, bad])

    def test_capture_inconsistency(self):
        for cl in [self.cl.replace("1"*64, "d"*64), self.cl.replace("source: gossip", "source: http_api"),
                   self.cl.replace("New envelope received", "other")]:
            with self.assertRaises(ValueError):
                summarize(self.blocks, [self.log]*2, [self.cl, cl])
        for key in ("insert_us", "dependency_us", "persist_us"):
            logs = [self.log, self.log.replace(key, "removed")]
            with self.assertRaises(ValueError):
                summarize(self.blocks, logs, [self.cl]*2)
            result = summarize(self.blocks, logs, [self.cl]*2, legacy=True)
            self.assertEqual(len(result["el2"]["failures"]), 1)
