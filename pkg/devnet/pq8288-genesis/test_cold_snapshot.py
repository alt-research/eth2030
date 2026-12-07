"""Cold-backup and rollback controls; no signer or genesis is initialized."""
import os
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

import cold_snapshot as cold


class SnapshotControls(unittest.TestCase):
    def test_snapshot_requires_every_owned_service_to_have_actually_exited_cleanly(self):
        roles = ['el-1', 'el-2', 'cl-1', 'cl-2', 'vc-1', 'vc-2', 'dora', 'collector']
        processes = [{'Id': role, 'Image': 'source-pinned-image',
                      'Config': {'Labels': {'com.docker.compose.project': 'owned', 'com.docker.compose.service': role}},
                      'State': {'Status': 'exited', 'Running': False, 'OOMKilled': False, 'ExitCode': 0,
                                'StartedAt': '2026-12-07T00:00:00Z', 'FinishedAt': '2026-12-07T00:01:00Z'}} for role in roles]
        def docker(*args):
            return ' '.join(roles) if args[0] == 'ps' else json.dumps(processes)
        with patch.object(cold.network, 'metadata', return_value={'project': 'owned'}), patch.object(cold.network, 'docker', side_effect=docker):
            self.assertEqual(set(cold.stopped_processes(Path('/fixture'))), set(roles))
            for field, bad in [('Status', 'created'), ('Running', True), ('OOMKilled', True), ('ExitCode', 137),
                               ('StartedAt', '0001-01-01T00:00:00Z')]:
                before = processes[4]['State'][field]
                processes[4]['State'][field] = bad
                with self.subTest(field=field), self.assertRaises(ValueError):
                    cold.stopped_processes(Path('/fixture'))
                processes[4]['State'][field] = before
            processes.pop()
            with self.assertRaises(ValueError):
                cold.stopped_processes(Path('/fixture'))

    def source(self, root):
        root.mkdir()
        resolved = root.resolve()
        (root/'campaign.json').write_text(json.dumps({'root':str(resolved), 'profile':cold.network.PROFILE,
            'project':'eth2030-pq-'+hashlib.sha256(str(resolved).encode()).hexdigest()[:10]}))
        for index in (1, 2):
            key = root/f'keys/vc-{index}'
            key.mkdir(parents=True)
            with sqlite3.connect(key/'slashing_protection.sqlite') as db:
                db.execute('CREATE TABLE signed_leaves(validator_id INTEGER,leaf_index INTEGER,signing_root BLOB)')
                db.execute('CREATE TABLE xmss_signing_history(validator_id INTEGER,genesis_validators_root BLOB)')
                db.execute('INSERT INTO signed_leaves VALUES(1,7,?)', (b'a'*32,))
                db.execute('INSERT INTO xmss_signing_history VALUES(1,?)', (b'b'*32,))
            (key/'encrypted-keystore.json').write_text('encrypted transport fixture')
        data = root/'el-1/data-v2'
        data.mkdir(parents=True)
        (data/'value').write_bytes(b'persisted chain fixture')
        (root/'el-1/wal').symlink_to('data-v2', target_is_directory=True)
        (root/'backups').mkdir()
        (root/'backups/older').write_text('retained separately')
        (root/'dora').mkdir()
        with sqlite3.connect(root/'dora/explorer.sqlite') as db:
            db.execute('CREATE TABLE el_transactions(tx_hash BLOB)')
        return root

    def test_snapshot_preserves_guard_symlink_and_every_latest_history_file(self):
        with tempfile.TemporaryDirectory() as temporary:
            base = Path(temporary)
            source = self.source(base/'source')
            output = base/'snapshot'
            with patch.object(cold, 'stopped_processes', return_value={'owned': 'clean-identity'}):
                self.assertTrue(cold.snapshot(source, output)['complete'])
            self.assertTrue((output/'el-1/wal').is_symlink())
            self.assertEqual(os.readlink(output/'el-1/wal'), 'data-v2')
            self.assertFalse((output/'backups').exists())
            self.assertTrue((source/'backups/older').exists())
            self.assertTrue(cold.verify(output)['complete'])
            self.assertEqual(len(cold.history_check(source/'keys', output/'keys')), 2)
            (output/'el-1/wal').unlink()
            (output/'el-1/wal').mkdir()
            with self.assertRaises(ValueError):
                cold.verify(output)

    def test_live_processes_and_nested_destinations_fail_before_copy(self):
        with tempfile.TemporaryDirectory() as temporary:
            base = Path(temporary)
            source = self.source(base/'source')
            output = base/'snapshot'
            with patch.object(cold, 'stopped_processes', side_effect=ValueError('running signer')):
                with self.assertRaises(ValueError):
                    cold.snapshot(source, output)
            self.assertFalse(output.exists())
            self.assertFalse(cold.receipt_path(output).exists())
            with self.assertRaises(ValueError):
                cold.snapshot(source, source/'nested')
            (source/'external').symlink_to(base.parent)
            with self.assertRaises(ValueError):
                cold.inventory(source)

    def test_history_inspection_refuses_live_signers_before_opening_sqlite(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = self.source(Path(temporary)/'source')
            with patch.object(cold, 'stopped_processes', side_effect=ValueError('running signer')), \
                    patch.object(cold, 'signing_history') as opened:
                with self.assertRaisesRegex(ValueError, 'running signer'):
                    cold.stopped_history_check(root, root/'keys')
                opened.assert_not_called()
            with self.assertRaisesRegex(ValueError, 'selected campaign'):
                cold.stopped_history_check(root, root/'keys', root)
            with patch.object(cold, 'stopped_processes', side_effect=[{'vc-1': 'old'}, {'vc-1': 'new'}]):
                with self.assertRaisesRegex(ValueError, 'identity changed'):
                    cold.stopped_history_check(root, root/'keys')
            with patch.object(cold, 'stopped_processes', return_value={'vc-1': 'clean', 'vc-2': 'clean'}):
                self.assertEqual(len(cold.stopped_history_check(root, root/'keys')), 2)

    def test_readonly_history_paths_preserve_uri_special_characters(self):
        with tempfile.TemporaryDirectory() as temporary:
            base = Path(temporary)
            source = self.source(base/'source ?#')
            before = set(base.iterdir())
            self.assertEqual(len(cold.signing_history(source/'keys/vc-1/slashing_protection.sqlite')[0]), 1)
            cold.explorer_integrity(source)
            self.assertEqual(set(base.iterdir()), before)

    def test_service_restart_during_copy_never_produces_complete_snapshot(self):
        with tempfile.TemporaryDirectory() as temporary:
            base = Path(temporary)
            source = self.source(base/'source')
            output = base/'snapshot'
            with patch.object(cold, 'stopped_processes', side_effect=[{'id': 'before'}, {'id': 'restarted'}]):
                with self.assertRaises(ValueError):
                    cold.snapshot(source, output)
            with self.assertRaises(ValueError):
                cold.verify(output)

    def test_history_append_preserved_but_rollback_root_substitution_and_rebinding_rejected(self):
        with tempfile.TemporaryDirectory() as temporary:
            base = Path(temporary)
            source = self.source(base/'source')
            other = base/'current'
            shutil.copytree(source, other, symlinks=True)
            path = other/'keys/vc-1/slashing_protection.sqlite'
            with sqlite3.connect(path) as db:
                db.execute('INSERT INTO signed_leaves VALUES(1,8,?)', (b'c'*32,))
            result = cold.history_check(source/'keys', other/'keys')
            self.assertEqual(result[0]['current_reservations'], 2)
            for statement in ["DELETE FROM signed_leaves WHERE leaf_index=7",
                              "UPDATE signed_leaves SET signing_root=x'01' WHERE leaf_index=7",
                              "UPDATE xmss_signing_history SET genesis_validators_root=x'01'"]:
                with sqlite3.connect(path) as db:
                    db.execute('BEGIN')
                    db.execute(statement)
                    db.commit()
                with self.assertRaises(ValueError):
                    cold.history_check(source/'keys', other/'keys')
                shutil.copy2(source/'keys/vc-1/slashing_protection.sqlite', path)
