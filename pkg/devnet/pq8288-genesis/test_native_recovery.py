import copy
import json
import os
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

import native_recovery as recovery


class CompleteNativeRecoveryTests(unittest.TestCase):
    def setUp(self):
        self.temporary = tempfile.TemporaryDirectory()
        self.addCleanup(self.temporary.cleanup)
        self.parent = Path(self.temporary.name).resolve()
        self.root = self.parent/'campaign'
        self.root.mkdir(mode=0o700)
        self.output = self.parent/'snapshot'
        self.value = {'phase': 'stopped', 'project': 'owned-native',
                      'genesis_validators_root': '0x'+'12'*32,
                      'el': {'id': 'el-image'}, 'cl': {'id': 'cl-image'}, 'dora': {'id': 'dora-image'}}
        self.processes = []
        for role in sorted(recovery.SERVICES):
            image = 'el-image' if role in ['8288-aggregator', 'el-1', 'el-2'] else 'dora-image' if role == 'dora' else 'cl-image'
            self.processes.append({'Id': role, 'Image': image,
                'Config': {'Labels': {'com.docker.compose.project': 'owned-native', 'com.docker.compose.service': role}},
                'State': {'Running': False, 'OOMKilled': False, 'ExitCode': 0, 'Status': 'exited',
                          'StartedAt': '2026-12-09T00:00:00Z', 'FinishedAt': '2026-12-09T00:01:00Z'}})
        for name in recovery.DATABASES:
            path = self.root/name
            path.parent.mkdir(parents=True, exist_ok=True)
            with sqlite3.connect(path) as db:
                db.execute('CREATE TABLE retained (reservation INTEGER, signing_root BLOB)')
                db.execute('INSERT INTO retained VALUES (?, ?)', (7, bytes.fromhex('ab'*32)))
        for name in ['fences/vc-1', 'fences/vc-2', 'fences/builder', 'builder-journal']:
            path = self.root/name
            path.mkdir(parents=True)
            (path/'retained').write_bytes(b'used-leaf-8')
        (self.root/'el-1').mkdir()
        (self.root/'el-1/data-v2').mkdir()
        (self.root/'el-1/data-v2/retained').write_bytes(b'complete-node-state')
        (self.root/'el-1/wal').symlink_to('data-v2')
        (self.root/'native-campaign.json').write_text(json.dumps(self.value))
        (self.root/'backups').mkdir()
        (self.root/'backups/old-archive').write_bytes(b'excluded-old-backup')
        self.addCleanup(patch.stopall)
        patch.object(recovery.native, 'metadata', side_effect=lambda root: copy.deepcopy(self.value)).start()
        patch.object(recovery.native, 'compose', side_effect=lambda *args: ' '.join(x['Id'] for x in self.processes)).start()
        patch.object(recovery.native, 'docker', side_effect=lambda *args: json.dumps(self.processes)).start()

    def test_complete_empty_path_restore_preserves_original_and_all_used_material(self):
        before = recovery.inventory(self.root)
        result = recovery.snapshot(self.root, self.output)
        self.assertTrue(result['complete'])
        self.assertEqual(os.stat(recovery.receipt_path(self.output)).st_mode & 0o777, 0o600)
        self.assertEqual(recovery.inventory(self.output), before)
        self.assertFalse((self.output/'backups').exists())
        preserve = self.parent/'complete-preserved'
        result = recovery.restore(self.root, self.output, preserve)
        self.assertTrue(result['restored_into_empty_path'])
        self.assertFalse(result['services_started'])
        self.assertEqual(recovery.inventory(self.root), before)
        self.assertEqual(recovery.inventory(preserve), before)
        self.assertEqual(os.readlink(self.root/'el-1/wal'), 'data-v2')
        self.assertTrue((preserve/'backups/old-archive').is_file())

    def test_stale_fence_or_database_never_replaces_current_tree(self):
        recovery.snapshot(self.root, self.output)
        (self.root/'fences/builder/retained').write_bytes(b'newer-leaf-9')
        preserve = self.parent/'preserved'
        with self.assertRaisesRegex(ValueError, 'stale snapshot'):
            recovery.restore(self.root, self.output, preserve)
        self.assertFalse(preserve.exists())
        self.assertEqual((self.root/'fences/builder/retained').read_bytes(), b'newer-leaf-9')

    def test_corrupt_snapshot_file_permission_or_link_is_not_complete(self):
        recovery.snapshot(self.root, self.output)
        target = self.output/'el-1/data-v2/retained'
        original = target.read_bytes()
        target.write_bytes(b'corrupt')
        with self.assertRaises(ValueError): recovery.verify_snapshot(self.output)
        target.write_bytes(original)
        mode = target.stat().st_mode & 0o777
        target.chmod(mode ^ 0o040)
        with self.assertRaises(ValueError): recovery.verify_snapshot(self.output)
        target.chmod(mode)
        (self.output/'el-1/wal').unlink()
        (self.output/'el-1/wal').symlink_to('missing-internal-data')
        with self.assertRaises(ValueError): recovery.verify_snapshot(self.output)

    def test_missing_running_oom_or_wrong_image_service_is_rejected(self):
        original = copy.deepcopy(self.processes)
        variants = [original[:-1]]
        for field, value in [('Running', True), ('OOMKilled', True), ('ExitCode', 1), ('Status', 'running')]:
            changed = copy.deepcopy(original)
            changed[0]['State'][field] = value
            variants.append(changed)
        changed = copy.deepcopy(original); changed[0]['Image'] = 'other-image'; variants.append(changed)
        for variant in variants:
            self.processes = variant
            with self.assertRaises(ValueError): recovery.snapshot(self.root, self.output)
            self.assertFalse(self.output.exists())
        self.processes = original

    def test_external_symlink_and_existing_destination_are_rejected(self):
        (self.root/'external-link').symlink_to(self.parent/'outside')
        with self.assertRaisesRegex(ValueError, 'external filesystem'):
            recovery.snapshot(self.root, self.output)
        (self.root/'external-link').unlink()
        self.output.mkdir()
        with self.assertRaises(ValueError): recovery.snapshot(self.root, self.output)

    def test_incomplete_receipt_missing_history_or_empty_fence_is_rejected(self):
        database = self.root/recovery.DATABASES[0]
        database.unlink()
        with self.assertRaisesRegex(ValueError, 'database required'):
            recovery.snapshot(self.root, self.output)
        self.assertFalse(self.output.exists())
        with sqlite3.connect(database) as db: db.execute('CREATE TABLE retained (leaf INTEGER)')
        (self.root/'fences/vc-1/retained').unlink()
        with self.assertRaisesRegex(ValueError, 'fences/journal'):
            recovery.snapshot(self.root, self.output)
        self.assertFalse(self.output.exists())


if __name__ == '__main__':
    unittest.main()
