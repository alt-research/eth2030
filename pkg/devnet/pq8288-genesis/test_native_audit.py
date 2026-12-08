import json
import hashlib
from pathlib import Path
import unittest

import native_audit as audit
import rlp
import verify


class NativeAuditTests(unittest.TestCase):
    def test_all_unchanged_latest8141_signature_and_identifying_hashes(self):
        path = Path(__file__).resolve().parents[2]/'core/types/testdata/eip8141-d44d2fd4.json'
        vectors = json.loads(path.read_text())
        self.assertEqual(len(vectors), 5)
        for vector in vectors:
            with self.subTest(name=vector['name']):
                statement = audit.transaction_statement(verify.data(vector['rawTransaction']))
                self.assertEqual(statement['id'], vector['txHash'])
                self.assertEqual(statement['signature_hash'], vector['sigHash'])
                self.assertEqual(statement['claims'], [])

    def test_current_keyed_mode5_and_reserved_scheme_boundary(self):
        path = Path(__file__).resolve().parents[2]/'core/types/testdata/dependency8288-independent.json'
        vectors = json.loads(path.read_text())['cases']
        vector = vectors[-1]
        statement = audit.transaction_statement(verify.data(vector['wire']))
        self.assertEqual(statement['id'], vector['transaction_hash'])
        self.assertEqual(statement['signature_hash'], vector['signing_hash'])
        self.assertEqual(statement['claims'], [(bytes.fromhex('42'*32), verify.data(vector['signing_hash']))])
        for old in vectors[:-1]:
            with self.assertRaises(ValueError):
                audit.transaction_statement(verify.data(old['wire']))
        fields = rlp.decode(verify.data(vector['wire'])[1:])
        raw = bytearray(fields[4][0][5]); raw[31] = 0x11
        fields[4][0][5] = bytes(raw)
        with self.assertRaises(ValueError):
            audit.transaction_statement(b'\x06'+rlp.encode(fields))

    def test_sdk_key_message_order_and_duplicate_union(self):
        claims = [(bytes([2])*32, bytes([1])*32), (bytes([1])*32, bytes([2])*32)]
        ordered, digest = audit.dependency_digest(claims+claims)
        self.assertEqual(ordered, list(reversed(claims)))
        self.assertEqual(digest, verify.digest(bytes([1])*32+bytes([2])*64+bytes([1])*32))

    def test_header_merkleization_matches_unchanged_independent_native_oracles(self):
        path = Path(__file__).resolve().parent/'testdata/native-pq022-fixed-schema.json'
        manifest = json.loads(path.read_text())
        self.assertEqual(manifest['revision'], '780d3d1f6f2d70e54adf277ae124a53b95011bc2')
        fixtures = manifest['fixtures']['SignedBeaconBlockHeader']
        self.assertEqual(len(fixtures), 2)
        for fixture in fixtures:
            wire = bytes.fromhex(fixture['ssz'])
            message = {'slot': str(int.from_bytes(wire[:8], 'little')), 'proposer_index': str(int.from_bytes(wire[8:16], 'little')),
                       'parent_root': '0x'+wire[16:48].hex(), 'state_root': '0x'+wire[48:80].hex(), 'body_root': '0x'+wire[80:112].hex()}
            signature = wire[112:]
            chunks = [signature[i:i+32].ljust(32, b'\x00') for i in range(0, len(signature), 32)]
            root = hashlib.sha256(audit.header_message_root(message)+audit.merkleize(chunks)).digest()
            self.assertEqual('0x'+root.hex(), fixture['root'])
