"""Offline launch checks. No real keystores or running services."""
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import launch as op

ADDRESS = "0x" + "12" * 20
FUNDING = {ADDRESS: {"balance": "100", "public_key": "0x" + "aa" * 36}}
STAMP = 1800000000
LOCAL = dict(hash="0x" + "01" * 32, parentHash="0x" + "00" * 32,
             stateRoot="0x" + "02" * 32, receiptsRoot="0x" + "03" * 32)


def synthetic_state(block):
    # Minimal shape for identity checks only. Never use this as a beacon state.
    state = bytearray(19077)
    state[:8] = STAMP.to_bytes(8, "little")
    state[48:56] = bytes.fromhex("82880006") * 2
    state[4316:4348] = state[10229:10261] = bytes.fromhex(block["hash"][2:])
    state[4360:4364] = (14405).to_bytes(4, "little")
    state[4364:4368] = (18277).to_bytes(4, "little")
    for i in range(32):
        pos = 14405 + 121*i
        state[pos:pos+48] = bytes([i+1])*48
        state[pos+80:pos+88] = state[18277+i*8:18285+i*8] = (32_000_000_000).to_bytes(8, "little")
        state[pos+105:pos+121] = bytes([255])*16
    state[8:40] = op.validator_root(state)
    return bytes(state)


def rpc(local):
    return {"result": dict(local, number="0x0", timestamp="0x0", gasUsed="0x0",
                           baseFeePerGas="0x1", gasLimit=hex(30_000_000), transactions=[],
                           extraData="0x" + b"eth2030-8288-p0-v6".hex())}


class LaunchTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.bundle = self.root / "bundle"
        self.data = op.genesis(FUNDING)
        self.state = synthetic_state(LOCAL)
        self.files = op.release(self.data, self.state, LOCAL, STAMP)
        self.sha = op.digest(self.files["manifest.json"])
        self.beacon = {"data": json.loads(self.files["manifest.json"])["beacon"]}

    def test_funding(self):
        spec = json.loads(self.data)
        original = op.load(op.CORPUS / "genesis.json")
        wallet = spec["alloc"].pop(ADDRESS)
        self.assertEqual(spec, original)
        self.assertEqual(wallet, dict(code=op.wallet(b"\xaa" * 36), balance="100"))
        other = "0x" + "34" * 20
        for address in (next(iter(original["alloc"])), "0xBAD", "0x" + "AB"*20,
                        *(f"0x{n:040x}" for n in (0, 0x81a3, 0x82880002, 0xa0007fff, 2**160-2))):
            with self.assertRaises(ValueError):
                op.genesis({address: {"balance": "1"}})
        for entry in ({"balance": "1", "code": "0x01"}, {"balance": "1", "secret": "X"},
                      {"balance": "1", "public_key": "0x" + "00"*36}, FUNDING[ADDRESS],
                      *({"balance": a} for a in (0, "0", "-1", "01", str(2**256)))):
            with self.assertRaises(ValueError):
                op.genesis({other: entry, **FUNDING})
        valid = {other: {"balance": "1"}}
        self.assertEqual(op.genesis({**valid, **FUNDING}), op.genesis({**FUNDING, **valid}))
        path = self.root / "duplicate"
        path.write_text('{"a":1,"a":2}')
        with self.assertRaises(ValueError):
            op.load(path)
        with self.assertRaises(ValueError):
            op.observations([path, path])

    @patch("launch.block_zero", return_value=LOCAL)
    def test_both_els_must_match_local(self, _):
        a = rpc(LOCAL)
        self.assertEqual(op.check_el(None, self.data, [a, a]), LOCAL)
        for k in a["result"]:
            b = {"result": dict(a["result"], **{k: None})}
            for observations in ([a, b], [b, b]):
                with self.assertRaises(ValueError):
                    op.check_el(None, self.data, observations)
        for observations in ([a], [a, dict(a, error={})], [a, {}]):
            with self.assertRaises(ValueError):
                op.check_el(None, self.data, observations)

    def test_staged_files_match_release(self):
        staged = op.network_files(self.data)
        self.assertEqual(set(self.files), set(staged) | {"manifest.json", "consensus/genesis.ssz"})
        for path, contents in staged.items():
            self.assertEqual(contents, self.files[path])
        h = op.header(self.data, LOCAL)
        self.assertEqual(h["block_hash"], LOCAL["hash"])
        self.assertEqual(h["state_root"], LOCAL["stateRoot"])
        self.assertEqual(h["gas_limit"], "30000000")

    @patch("launch.block_zero", return_value=LOCAL)
    def test_opt_in_full_blocks_must_match_all_stages(self, _):
        data = op.genesis(FUNDING, full_blocks=True)
        spec = json.loads(data)
        self.assertEqual(spec.pop("gasLimit"), hex(60_000_000))
        self.assertEqual(dict(spec, gasLimit="0x1C9C380"), json.loads(self.data))
        self.assertEqual(op.header(data, LOCAL)["gas_limit"], "60000000")
        a = rpc(LOCAL)
        b = {"result": dict(a["result"], gasLimit=hex(60_000_000))}
        self.assertEqual(op.check_el(None, data, [b, b]), LOCAL)
        for inputs, observations in ((data, [a, b]), (self.data, [b, b])):
            with self.assertRaises(ValueError):
                op.check_el(None, inputs, observations)
        files = op.release(data, self.state, LOCAL, STAMP)
        op.publish(self.bundle, files)
        args = (self.bundle, op.digest(files[op.MANIFEST]), FUNDING, None, STAMP)
        self.assertEqual(op.verify(*args, full_blocks=True), LOCAL["hash"])
        with self.assertRaises(ValueError):
            op.verify(*args)

    def test_changed_inputs(self):
        op.publish(self.bundle, self.files)
        with patch("launch.block_zero", return_value=LOCAL):
            for time in (0, STAMP+1, 2**64):
                with self.assertRaises(ValueError):
                    op.verify(self.bundle, self.sha, FUNDING, None, time)
            with self.assertRaises(ValueError):
                op.verify(self.bundle, self.sha, {ADDRESS: {"balance": "1"}}, None, STAMP)
        with patch("launch.block_zero", return_value=dict(LOCAL, hash="0x" + "74"*32)):
            with self.assertRaises(ValueError):
                op.verify(self.bundle, self.sha, FUNDING, None, STAMP)

    def test_genesis_identity(self):
        for i in (0, 8, 40, 48, 52, 56, 4316, 4360, 4364, 10229, 14405, 14453,
                  14485, 14493, 14510, 18277):
            state = bytearray(self.state)
            state[i] ^= 1
            with self.subTest(offset=i), self.assertRaises(ValueError):
                op.beacon_identity(bytes(state), LOCAL["hash"], STAMP)
        dup = bytearray(self.state)
        dup[14526:14574] = dup[14405:14453]
        dup[8:40] = op.validator_root(dup)
        for state in (dup, self.state[:-1], self.state + b"\0"):
            with self.assertRaises(ValueError):
                op.beacon_identity(bytes(state), LOCAL["hash"], STAMP)

    @patch("launch.block_zero", return_value=LOCAL)
    def test_release_and_beacon_binding(self, _):
        op.publish(self.bundle, self.files)
        with self.assertRaises(FileExistsError):
            op.publish(self.bundle, self.files)
        args = (self.bundle, self.sha, FUNDING, None, STAMP)
        a = self.beacon
        self.assertEqual(op.verify(*args, [a, a]), LOCAL["hash"])
        with self.assertRaises(ValueError):
            op.verify(self.bundle, "0"*64, FUNDING, None, STAMP)
        for k in ("genesis_time", "genesis_validators_root", "genesis_fork_version"):
            b = {"data": dict(a["data"], **{k: ""})}
            with self.assertRaises(ValueError):
                op.verify(*args, [a, b])
        extra = self.bundle / "consensus" / "keystore.json"
        extra.write_text("{}")
        with self.assertRaises(ValueError):
            op.verify(*args)
        extra.unlink()
        for name, content in self.files.items():
            target = self.bundle / name
            target.write_bytes(content+b"\n")
            with self.assertRaises(ValueError):
                op.verify(*args)
            target.unlink()
            with self.assertRaises(ValueError):
                op.verify(*args)
            target.write_bytes(content)
        config = self.bundle / "consensus/config.yaml"
        config.unlink()
        config.symlink_to(op.HERE / "config.yaml")
        with self.assertRaises(ValueError):
            op.verify(*args)
