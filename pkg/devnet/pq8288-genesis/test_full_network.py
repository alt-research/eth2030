"""Ownership and signer-lifecycle controls; actual acceptance runs real nodes."""
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import full_network as network


class LifecycleControls(unittest.TestCase):
    def manifest(self, root, phase='prepared'):
        value = {'root': str(root), 'project': 'eth2030-pq-' + hashlib.sha256(str(root).encode()).hexdigest()[:10],
                 'profile': network.PROFILE, 'phase': phase, 'transport': 'waggle', 'subnet': '172.30.188.0/24',
                 'el': {'id': 'sha256:' + 'a'*64}, 'cl': {'id': 'sha256:' + 'b'*64}, 'worker_sha256': 'c'*64}
        (root/'campaign.json').write_text(json.dumps(value))
        return value

    def test_campaign_cannot_stop_a_different_compose_project(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            value['project'] = 'another-project'
            (root/'campaign.json').write_text(json.dumps(value))
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.restart(root, 'gossipsub')

    def test_existing_history_and_missing_recovery_history_fail_before_docker(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            self.manifest(root)
            (root/'slashing_protection.sqlite').write_bytes(b'pre-existing history')
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.start(root)
            self.manifest(root, 'running')
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                with self.assertRaises(ValueError):
                    network.restart(root, 'announce-pull')

    def test_resumed_signers_never_get_first_use_flags_and_keep_their_owned_paths(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root, 'running')
            value['execution_timeout_multiplier'] = 3
            value['archive_states'] = True
            value['hardware_ref'] = 'deployment:owned:hardware.json'
            initial = network.specification(root, value, initial=True)
            resumed = network.specification(root, value)
            for name in ['vc-1', 'vc-2']:
                self.assertEqual(initial['services'][name]['volumes'], resumed['services'][name]['volumes'])
                args = resumed['services'][name]['command']
                self.assertNotIn('--init-slashing-protection', args)
                self.assertNotIn('--initialize-unused-pq-keys', args)
                self.assertNotIn('--allow-unbound-pq-devnet-leaf-indices', args)
                self.assertEqual(args[args.index('--pq-aggregate-transport')+1], 'waggle')
                self.assertEqual(resumed['services'][name]['environment']['PQ_MEASUREMENT_HARDWARE_REF'], value['hardware_ref'])
            for service in resumed['services'].values():
                self.assertTrue(all(port.startswith('127.0.0.1:') for port in service.get('ports', [])))
            for name in ['cl-1', 'cl-2', 'cl-3']:
                args = resumed['services'][name]['command']
                self.assertEqual(args[args.index('--execution-timeout-multiplier')+1], '3')
                self.assertIn('--archive', args)

    def test_invalid_execution_budget_rejects_before_key_or_image_access(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            with patch.object(network, 'docker', side_effect=AssertionError('must not contact Docker')):
                for multiplier in [0, 11, True]:
                    with self.assertRaises(ValueError):
                        network.prepare(root, 'el', 'cl', 144, wallets=3,
                                        dora_image='dora', execution_timeout_multiplier=multiplier)

    def test_concurrent_campaign_port_ranges_cannot_overlap(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            first = network.specification(root, value)
            value['port_offset'] = 1000
            second = network.specification(root, value)
            ports = lambda spec: {port.split(':')[1] for service in spec['services'].values() for port in service.get('ports', [])}
            self.assertTrue(ports(first).isdisjoint(ports(second)))
            value['port_offset'] = 1
            (root/'campaign.json').write_text(json.dumps(value))
            with self.assertRaises(ValueError):
                network.metadata(root)


if __name__ == '__main__':
    unittest.main()
