"""Independent 8288 deployment controls; genuine proving is tested by the SDK campaign."""
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import full_network as network
import full_capture


class IndependentProverTests(unittest.TestCase):
    def manifest(self, root):
        image = {'id': 'sha256:'+'a'*64, 'source': 'a'*40, 'architecture': 'arm64'}
        value = {'root': str(root), 'project': 'eth2030-pq-'+hashlib.sha256(str(root).encode()).hexdigest()[:10],
                 'profile': network.PROFILE, 'phase': 'running', 'transport': 'announce-pull',
                 'subnet': '172.30.188.0/24', 'port_offset': 1000, 'observer': True,
                 'el': image, 'cl': {'id': 'sha256:'+'b'*64}, 'worker_sha256': 'c'*64,
                 'aggregation_service_required': True,
                 'prover': {'image': image, 'worker_sha256': 'c'*64, 'jobs': 2,
                            'protocol': 2, 'sdk': '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b'}}
        return value

    def test_dora_readiness_configuration_survives_compose_regeneration(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            secret = '8f'*32
            (root/'aggregator.token').write_text(secret)
            for initial in [True, False]:
                service = network.specification(root, value, initial)['services']['dora']
                self.assertIn(f'{root}/aggregator.token:/aggregator.token:ro', service['volumes'])
                self.assertNotIn(secret, json.dumps(service))
                self.assertTrue(all('/keys/' not in mount for mount in service['volumes']))
            config = network.proving.dora_configuration(value)
            self.assertIn('aggregatorURL: http://pq-aggregator:8388', config)
            self.assertIn('tokenFile: /aggregator.token', config)
            self.assertIn('workerSHA256: "'+'c'*64+'"', config)
            self.assertNotIn(secret, config)
            value.pop('prover')
            value['aggregation_service_required'] = False
            self.assertEqual(network.proving.dora_configuration(value), '')
            service = network.specification(root, value)['services']['dora']
            self.assertNotIn(f'{root}/aggregator.token:/aggregator.token:ro', service['volumes'])

    def test_service_is_separate_private_and_has_no_signer_material(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            services = network.specification(root, value)['services']
            self.assertIn('pq-aggregator', services)
            prover = services['pq-aggregator']
            self.assertEqual(prover['entrypoint'], ['pq8288-aggregator'])
            self.assertEqual(prover['image'], value['prover']['image']['id'])
            self.assertEqual(prover['ports'], ['127.0.0.1:50488:8388'])
            self.assertEqual(prover['volumes'], [f'{root}/aggregator.token:/aggregator.token:ro'])
            self.assertIn('health', prover['healthcheck']['test'])
            self.assertEqual(prover['stop_signal'], 'SIGINT')
            for index in (1, 2, 3):
                args = services[f'el-{index}']['command']
                self.assertEqual(args[args.index('--pq8288.prover-url')+1], 'http://pq-aggregator:8388')
                self.assertEqual(args[args.index('--pq8288.prover-token')+1], '/aggregator.token')
                self.assertEqual(args[args.index('--pq8288.worker-sha256')+1], value['worker_sha256'])
                self.assertIn('--pq8288.worker', args)
                self.assertIn(f'{root}/aggregator.token:/aggregator.token:ro', services[f'el-{index}']['volumes'])

    def test_existing_local_worker_campaign_is_preserved(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            del value['prover'], value['aggregation_service_required']
            services = network.specification(root, value)['services']
            self.assertNotIn('pq-aggregator', services)
            for index in (1, 2, 3):
                args = services[f'el-{index}']['command']
                self.assertIn('--pq8288.worker', args)
                self.assertNotIn('--pq8288.prover-url', args)

    def test_required_service_cannot_silently_become_local_proving(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for replacement in (None, False, {}, {'image': {'id': 'latest'}}):
                value = self.manifest(root)
                value['prover'] = replacement
                with self.subTest(replacement=replacement), self.assertRaises(ValueError):
                    network.specification(root, value)

    def test_wrong_sdk_protocol_worker_receipt_or_limits_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for key, replacement in [('sdk', 'wrong'), ('protocol', 1), ('worker_sha256', 'd'*64),
                                     ('jobs', 0), ('jobs', True), ('jobs', 17)]:
                value = self.manifest(root)
                value['prover'][key] = replacement
                with self.subTest(key=key, replacement=replacement), self.assertRaises(ValueError):
                    network.specification(root, value)

    def test_service_token_creation_is_exclusive_and_never_reinitializes_credentials(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            network.proving.create_token(root)
            original = (root/'aggregator.token').read_bytes()
            self.assertEqual(len(bytes.fromhex(network.proving.token(root))), 32)
            with self.assertRaises(FileExistsError):
                network.proving.create_token(root)
            self.assertEqual((root/'aggregator.token').read_bytes(), original)
            for invalid in (b'x'*129, b'bad', b'\xff'*64, b' '*64):
                (root/'aggregator.token').write_bytes(invalid)
                with self.subTest(invalid=invalid[:8]), self.assertRaises(ValueError):
                    network.proving.token(root)

    def test_live_service_health_binds_sdk_worker_protocol_and_actual_proof_counters(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            network.proving.create_token(root)
            good = {'version': 2, 'leanVMRevision': network.proving.SDK, 'workerSHA256': 'c'*64,
                    'status': 'ready', 'capacity': 2, 'proofRequests': 5,
                    'completedProofs': 3, 'failedProofs': 1, 'activeRequests': 1}
            with patch.object(network.proving.verify, 'request', return_value=good) as request:
                self.assertEqual(network.proving.status(root, value), good)
                self.assertEqual(request.call_args.args, ('http://127.0.0.1:50488/readyz',))
                self.assertEqual(request.call_args.kwargs['token'], network.proving.token(root))
            for key, wrong in [('version', 1), ('leanVMRevision', 'wrong'), ('workerSHA256', 'd'*64),
                               ('status', 'unavailable'), ('capacity', 3), ('completedProofs', True),
                               ('proofRequests', -1), ('activeRequests', None)]:
                changed = {**good, key: wrong}
                with self.subTest(key=key), patch.object(network.proving.verify, 'request', return_value=changed):
                    with self.assertRaises(ValueError):
                        network.proving.status(root, value)
            del value['prover'], value['aggregation_service_required']
            with patch.object(network.proving.verify, 'request', side_effect=AssertionError('legacy campaign must not contact a new service')):
                self.assertIsNone(network.proving.status(root, value))

    def test_capture_checks_final_application_value_at_the_historical_block(self):
        transactions = {'first': {'app':'owned-app','expected_storage_value':'0x7'},
                        'last': {'app':'owned-app','expected_storage_value':'0x8'}}
        block = {'transactions':['first','last'],'number':'0x5'}
        with patch.object(network,'rpc',return_value='0x0008') as rpc:
            self.assertEqual(full_capture.check_application_state(2,block,transactions), {'owned-app':'0x0008'})
            rpc.assert_called_once_with(2,'eth_getStorageAt',['owned-app','0x0','0x5'])
        with patch.object(network,'rpc',return_value='0x7'):
            with self.assertRaises(ValueError):full_capture.check_application_state(2,block,transactions)

    def test_historical_local_verification_is_independent_of_service_outage(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            with patch.object(network.proving, 'status', side_effect=ConnectionRefusedError()):
                self.assertEqual(full_capture.capture_service_status(root, value, False), {'status': 'unavailable'})
                with self.assertRaisesRegex(ValueError, 'unavailable'):
                    full_capture.capture_service_status(root, value, True)
            with patch.object(network.proving, 'status', side_effect=ValueError('SDK mismatch')):
                with self.assertRaisesRegex(ValueError, 'SDK mismatch'):
                    full_capture.capture_service_status(root, value, False)
            del value['prover']
            with self.assertRaises(ValueError):
                full_capture.capture_service_status(root, value, False)

    def test_service_counter_cannot_substitute_for_actual_current_block_proof_receipt(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            value = self.manifest(root)
            info = {'Image': value['prover']['image']['id'],
                    'State': {'Running': True, 'OOMKilled': False, 'StartedAt': '2026-12-07T00:00:00.123456789Z'}}
            event = {'msg': 'PQ8288 proof generated', 'proof_sha256': 'e'*64,
                     'claim_count': 3, 'worker_sha256': 'c'*64}
            def docker(*args):
                return json.dumps([info]) if args[0] == 'inspect' else json.dumps(event)+'\n'
            with patch.object(network, 'compose', return_value='owned-container'), patch.object(network, 'docker', side_effect=docker):
                result = full_capture.service_proof_receipt(root, value, 'e'*64, 3, 1796601700)
                self.assertEqual(result['proof_sha256'], 'e'*64)
                for proof, count, timestamp in [('f'*64, 3, 1796601700), ('e'*64, 2, 1796601700), ('e'*64, 3, 1)]:
                    with self.subTest(proof=proof, count=count, timestamp=timestamp), self.assertRaises(ValueError):
                        full_capture.service_proof_receipt(root, value, proof, count, timestamp)
                info['Image'] = 'sha256:'+'f'*64
                with self.assertRaises(ValueError):
                    full_capture.service_proof_receipt(root, value, 'e'*64, 3, 1796601700)


if __name__ == '__main__':
    unittest.main()
