import io
import base64
import json
import socket
import tempfile
import unittest
from pathlib import Path
from urllib.error import HTTPError

from batches import check_identity, check_ports, require_running
from unittest.mock import Mock
from batches import release_offset, allocate, load_groups, paced_reader, scheduled_lookahead_ms, wait_peer, wave_size
from soak import submit


class BatchTests(unittest.TestCase):
    def test_isolated_block_stress(self):
        from batches import stream_offsets
        cfg = dict(block_stress=True, mixed=True, paired=True)
        self.assertEqual(stream_offsets(cfg, 64, 0), [-52]*64)
        self.assertEqual(stream_offsets(cfg, 128, 0), [-52]*64+[8.25]*64)
        self.assertEqual(stream_offsets(dict(cfg, stream=True), 128, 0), [8.25]*64+[24.25]*64)
        for delta in (dict(block_stress=False), dict(mixed=False), dict(paired=False), dict(preload=True),
                      dict(mixed_gas=3300000), dict(arrival_seed="8288"), dict(staggered=True)):
            with self.assertRaises(ValueError):
                stream_offsets(dict(cfg, **delta), 64, 0)
        for count, wave in ((32, 0), (256, 0), (64, 5)):
            with self.assertRaises(ValueError):
                stream_offsets(cfg, count, wave)

    def test_reject_stale_chain_before_signing(self):
        with socket.socket() as live:
            live.bind(("127.0.0.1", 0))
            live.listen(1)
            with self.assertRaises(OSError):
                check_ports(live.getsockname()[1]-28541)
        child = Mock(pid=123)
        child.poll.return_value = None
        require_running(child)
        child.poll.return_value = 0
        with self.assertRaises(RuntimeError):
            require_running(child)
        prefix = (123).to_bytes(8, "little")+bytes(range(32))
        self.path.write_bytes(prefix+b"remainder")
        good = dict(genesis_time="123", genesis_validators_root="0x"+prefix[8:].hex())
        check_identity(self.path, 123, [good, good])
        for bad in (dict(good, genesis_time="122"), dict(good, genesis_validators_root="0xff")):
            with self.assertRaises(ValueError):
                check_identity(self.path, 123, [good, bad])
        self.path.write_bytes(prefix[:-1])
        with self.assertRaises(ValueError):
            check_identity(self.path, 123, [good, good])

    def test_prepared_tree_reserves_more_time_for_previous_envelope(self):
        self.assertEqual(4000-scheduled_lookahead_ms(True), 1800)
        self.assertEqual(scheduled_lookahead_ms(True, paired_stream=True), 2200)
        self.assertEqual(scheduled_lookahead_ms(False, paired_stream=True), 3000)
        self.assertEqual(scheduled_lookahead_ms(False), 2650)
        self.assertGreaterEqual(scheduled_lookahead_ms(False)-200, 2200)

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.path = Path(temp.name) / "groups"
        self.rows = [dict(kind="leaf", first=i,
                          keys=base64.b64encode(b"".join(j.to_bytes(36, "big")
                                                       for j in range(i+1, i+17))).decode(),
                          tx=[f"0x{j:064x}" for j in range(i+1, i+17)], wrapper="AQ==")
                     for i in (0, 16)]

    def load(self):
        self.path.write_text("".join(json.dumps(row)+"\n" for row in self.rows))
        return load_groups(self.path, 2)

    def test_mixed_release_and_limits(self):
        self.assertEqual(wave_size("mixed", 64), 0)
        self.assertEqual([release_offset(i, 0) for i in range(11)],
                         [.25]+[8.25]*4+[16.25]*2+[24.25]*3+[32.25])
        self.assertEqual(release_offset(4, 2), 16.65)
        for count in (128, 256, 512, 1024, 2048):
            with self.assertRaises(ValueError):
                load_groups(self.path, count)
        with self.assertRaises(ValueError):
            load_groups(self.path, 4096, extended=True)
        self.rows = [dict(kind="leaf", first=i,
                          keys=base64.b64encode(b"".join(j.to_bytes(36, "big")
                                                       for j in range(i+1, i+17))).decode(),
                          tx=[f"0x{j:064x}" for j in range(i+1, i+17)], wrapper="AQ==")
                     for i in range(0,32768,16)]
        self.path.write_text("".join(json.dumps(row)+"\n" for row in self.rows))
        keys, groups = load_groups(self.path, 2048, extended=True)
        self.assertEqual((len(keys),len(groups)), (32768,2048))

    def test_report_requires_genesis_gas_binding(self):
        import hashlib
        from finalized_report import check_gas
        raw = json.dumps(dict(gasLimit=hex(3300000))).encode()
        meta = dict(paired=True, mixed=True, mixed_gas=3300000,
                    sha256={"genesis.json": hashlib.sha256(raw).hexdigest()})
        check_gas(meta, raw)
        for new in [dict(mixed_gas=3000000), dict(paired=False), dict(mixed=False)]:
            with self.assertRaises(ValueError):
                check_gas(dict(meta, **new), raw)
        with self.assertRaises(ValueError):
            check_gas(meta, raw+b" ")

    def test_matched_genesis_gas(self):
        from batches import mixed_gas
        keys, _ = self.load()
        a, b = dict(alloc={}), dict(alloc={})
        allocate(a, keys, 0)
        allocate(b, keys, 0, gas=mixed_gas("3300000", paired=True, mixed=True))
        self.assertEqual(a["alloc"], b["alloc"])
        self.assertEqual((a["gasLimit"], b["gasLimit"]), (hex(3000000), hex(3300000)))
        for p, m, v in [(False, True, "3300000"), (True, False, "3300000"), (True, True, "3300001")]:
            with self.assertRaises(ValueError):
                mixed_gas(v, paired=p, mixed=m)
        with self.assertRaises(ValueError):
            allocate(dict(alloc={}), keys, 5, gas=3300000)

    def test_alloc_and_exact_admission(self):
        keys, groups = self.load()
        genesis = dict(alloc={})
        allocate(genesis, keys)
        self.assertEqual(len(set(x["code"] for x in genesis["alloc"].values())), 32)
        self.assertLess(int(genesis["gasLimit"], 16), 32*(30000+12000+64*90))
        with self.assertRaises(ValueError):
            allocate(genesis, keys)
        ids, raw = groups[0]
        self.assertEqual(submit(lambda *args: ids, raw, ids, 0), 0)
        for wrong in (ids[::-1], ids[:-1], ids*2):
            with self.assertRaises(ValueError):
                submit(lambda *args: wrong, raw, ids, 0)

    def test_capacity_retries_only_definite_rejections(self):
        refusal = ValueError({"code": -32603, "message": "mode5 wrapper not eligible on current pool state: mode5 active dependency capacity exceeded; retry later"})
        rpc = Mock(side_effect=[refusal, ["tx"]])
        self.assertEqual(submit(rpc, "payload", ["tx"], float("inf")), 1)
        self.assertEqual(rpc.call_args_list[0], rpc.call_args_list[1])
        for exc in (refusal, TimeoutError(), ValueError({"code": -32603, "message": "unknown"})):
            rpc = Mock(side_effect=exc)
            with self.assertRaises(type(exc)):
                submit(rpc, "payload", ["tx"], 0 if exc is refusal else float("inf"))
            self.assertEqual(rpc.call_count, 1)

    def test_receipt_throttle_and_recovery(self):
        calls = []
        now = [0.]
        def sleep(seconds):
            now[0] += seconds

        def rpc(node, method):
            calls.append(now[0])
            if len(calls) == 1:
                raise HTTPError("local", 429, "limited", {}, io.BytesIO())
            return node

        read = paced_reader(rpc, lambda: now[0], sleep)
        for i in (1, 1, 2):
            self.assertEqual(read(i, "eth_getTransactionReceipt"), i)
        self.assertEqual(calls, [0., .125, .14, .14])
        with self.assertRaises(ValueError):
            read(1, "eth_sendDependencyWrapper8288")

    def test_persistent_read_failure(self):
        calls = []
        def rpc(node, method):
            calls.append(node)
            raise HTTPError("local", node, "failed", {}, io.BytesIO())
        read = paced_reader(rpc, lambda: 0, lambda _: None)
        for code in (429, 500):
            with self.assertRaises(HTTPError):
                read(code, "eth_getBlockByNumber")
        self.assertEqual(calls, [429]*5+[500])

    def test_gas_windows(self):
        for value, size in (("5", 4), ("3", 16), ("05", 8)):
            with self.assertRaises(ValueError):
                wave_size(value, size)
        g = dict(alloc={})
        allocate(g, self.load()[0], wave_size("5", 64))
        self.assertTrue(40*49296 < int(g["gasLimit"], 16) < 42*49296)

    def test_accepted_dial_is_not_a_connection(self):
        attempts = []
        def wait(peers, seconds):
            self.assertEqual(seconds, 10)
            if not peers():
                raise TimeoutError()
            return True

        self.assertTrue(wait_peer(wait, lambda: len(attempts), lambda: attempts.append(1)))
        self.assertEqual(len(attempts), 1)
        with self.assertRaisesRegex(TimeoutError, "no connected"):
            wait_peer(wait, lambda: 0, lambda: attempts.append(1))
        self.assertEqual(len(attempts), 3)

    def test_exact_corpus_disallows_an_unreported_tail(self):
        from batches import iter_groups
        keys, groups = self.load()
        rows = list(iter_groups(self.path, 2, exact=True))
        self.assertEqual(b"".join(keys), b"".join(r[0] for r in rows))
        self.assertEqual(groups, [(r[1], "0x"+r[2].hex()) for r in rows])
        with self.path.open("ab") as f:
            f.write(b"extra")
        with self.assertRaisesRegex(ValueError, "trailing"):
            list(iter_groups(self.path, 2, exact=True))
        self.assertEqual((keys, groups), load_groups(self.path, 2))

    def test_reject_ambiguous_group(self):
        old = self.rows[1]
        for field, value in (("kind", "direct"), ("first", 0), ("tx", self.rows[0]["tx"]),
                             ("keys", self.rows[0]["keys"]), ("wrapper", "")):
            self.rows[1] = dict(old, **{field: value})
            with self.assertRaises(ValueError):
                self.load()


class StaggeredTests(unittest.TestCase):
    def test_complete_mixed_stream(self):
        from batches import staggered_offset, staggered_stream
        self.assertFalse(staggered_stream(None, True, "mixed", 64))
        self.assertTrue(staggered_stream("1", True, "mixed", 2048))
        for args in (("0", True, "mixed", 2048), ("1", False, "mixed", 2048),
                     ("1", True, "2", 2048), ("1", True, "mixed", 64)):
            with self.assertRaises(ValueError):
                staggered_stream(*args)
        offsets = [staggered_offset(i, 2048) for i in range(2048)]
        self.assertEqual(offsets, sorted(offsets))
        self.assertEqual(offsets[:11], [.25]*2+[4.25]+[12.25]*4+[20.25]*3+[32.25])
        self.assertEqual(offsets[-8:], [6528.25]*4+[6540.25]*4)
        for i in (-1, 2048):
            with self.assertRaises(ValueError):
                staggered_offset(i, 2048)

    def test_staggered_cannot_hide_one_loss_or_late_ingress(self):
        from batches import staggered_offset
        from finalized_report import check_staggered
        setup = dict(paired=True, mixed=True, staggered=True, genesis_time=1234)
        rows = [dict(batch=i, sent=1234+staggered_offset(i, 18), tx=list(range(16))) for i in range(18)]
        check_staggered(setup, rows, [dict(saved=1)])
        for loss in (-1, 0):
            with self.assertRaises(ValueError):
                check_staggered(setup, rows, [dict(saved=1000000), dict(saved=loss)])
        for shift in (-.01, .75):
            with self.assertRaises(ValueError):
                check_staggered(setup, [dict(rows[0], sent=rows[0]["sent"]+shift)]+rows[1:], [dict(saved=1)])


class MixedStreamTests(unittest.TestCase):
    def test_irregular_arrivals(self):
        from batches import irregular_offsets, stream_offsets
        a = irregular_offsets("8288", 2048)
        self.assertEqual(a, sorted(a))
        self.assertEqual(len(a), 2048)
        self.assertLess(a[-1], 6553.85)
        self.assertGreater(len({round(x % 4, 2) for x in a}), 350)
        self.assertNotEqual(a, irregular_offsets("8289", 2048))
        setup = dict(paired=True, mixed=True, arrival_seed="8288")
        self.assertEqual(a, stream_offsets(setup, 2048, 0))
        for seed in ("0", "+1", " 1", 1, "١", "01", str(2**32), None):
            with self.assertRaises(ValueError):
                irregular_offsets(seed, 2048)
        for invalid in (dict(paired=False), dict(mixed=False), dict(staggered=True), dict(preload=True)):
            with self.assertRaises(ValueError):
                stream_offsets(dict(setup, **invalid), 2048, 0)

    def test_wait_limit_applies_to_every_stream_even_when_rounded(self):
        from batches import stream_offsets
        from finalized_report import check_stream
        for mode in ({}, dict(staggered=True), dict(arrival_seed="23")):
            setup = dict(paired=True, mixed=True, genesis_time=1700000000, wave=0, users=2048, **mode)
            rows = [dict(batch=i, sent=setup["genesis_time"]+delta, tx=list(range(16)))
                    for i, delta in enumerate(stream_offsets(setup, 128, 0))]
            stats = dict(count=2048, over_12s=0, max=12000)
            result = dict(blocks=[dict(saved=1)], transaction_ms=dict(sent_to_peer=stats))
            check_stream(setup, rows, result)
            for key, value in (("count", 2047), ("over_12s", 1), ("max", 12001)):
                with self.assertRaisesRegex(ValueError, "peer wait"):
                    check_stream(setup, rows, dict(result, transaction_ms=dict(
                        sent_to_peer=dict(stats, **{key: value}))))
            rows[-1]["sent"] += .75
            with self.assertRaisesRegex(ValueError, "arrival"):
                check_stream(setup, rows, result)
