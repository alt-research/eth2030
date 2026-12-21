import copy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import native_network as native
import native_recovery as recovery
import test_native_network as native_tests


class NativeELUpgradeTests(unittest.TestCase):
    def run_upgrade(self, fault=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory).resolve()
            marker = root/'used-history'
            marker.write_bytes(b'never-reset-or-reinitialize')
            value = {**native_tests.NativeNetworkTests().value(), 'phase': 'stopped',
                     'offline_signer_sha256': '34'*32}
            replacement = {'id': 'sha256:'+'ef'*32, 'source': 'a'*40}
            record = {'source': str(root), 'processes': {'all-nine': 'clean'},
                      'inventory': {'used-history': 'frozen'}}
            processes = record['processes']
            inventory = record['inventory']
            if fault == 'running':
                value['phase'] = 'running'
            if fault == 'stale-files':
                inventory = {'used-history': 'advanced'}
            if fault == 'changed-services':
                processes = {'all-nine': 'different'}
            def docker(*args):
                if 'cat' in args:
                    return 'wrong' if fault == 'source-file' else replacement['source']
                if '--version' in args:
                    return 'inherited-old-binary' if fault == 'executable' else 'source='+replacement['source']
                key = 'worker_sha256' if args[-1].endswith('eth2030-dependency8288-worker') else 'offline_signer_sha256'
                return ('00'*32 if fault == key else value[key])+' binary'
            with patch.object(native, 'metadata', return_value=copy.deepcopy(value)), \
                 patch.object(native, 'image', return_value=replacement), \
                 patch.object(native, 'docker', side_effect=docker), \
                 patch.object(recovery, 'verify_snapshot', return_value=record), \
                 patch.object(recovery, 'stopped', return_value=processes), \
                 patch.object(recovery, 'inventory', return_value=inventory):
                if fault:
                    with self.assertRaises(ValueError):
                        native.upgrade_el(root, 'new-el', root.parent/'snapshot')
                    self.assertFalse((root/'native-campaign.json').exists())
                else:
                    result = native.upgrade_el(root, 'new-el', root.parent/'snapshot')
                    self.assertTrue(result['changed'])
                    self.assertFalse(result['services_started'])
                    changed = json.loads((root/'native-campaign.json').read_text())
                    self.assertEqual(changed['el'], replacement)
                    for key in value.keys()-{'el'}:
                        self.assertEqual(changed[key], value[key])
                self.assertEqual(marker.read_bytes(), b'never-reset-or-reinitialize')

    def test_exact_stopped_snapshot_replaces_only_el_references(self):
        self.run_upgrade()

    def test_unsafe_replacements_preserve_all_current_identity(self):
        for fault in ['running', 'stale-files', 'changed-services', 'source-file',
                      'executable', 'worker_sha256', 'offline_signer_sha256']:
            with self.subTest(fault=fault):
                self.run_upgrade(fault)
