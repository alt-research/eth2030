"""Build network/provenance controls without using signing material."""
import os
from pathlib import Path
import subprocess
import unittest
from unittest.mock import patch

import build_component as build


class BuildControls(unittest.TestCase):
    def test_rpc_update_requires_an_immutable_qualified_sdk_image(self):
        identity = 'sha256:'+'ab'*32
        args = build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture',
                             qualified_native_image=identity)
        self.assertIn('QUALIFIED_NATIVE_IMAGE='+identity, args)
        self.assertIn('QUALIFIED_NATIVE_TAG=eth2030-qualified-sdk:'+'ab'*32, args)
        for bad in ['mutable:latest', 'sha256:'+'ab'*31, 'sha256:'+'GG'*32]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture', qualified_native_image=bad)

    def test_source_release_and_native_dora_profile_are_explicit(self):
        args = build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture',
                             pq_profile='eip8288-7188434f-pq780d3d1f-il-v1', release_source=True)
        self.assertIn('release='+'a'*40, args)
        self.assertIn('PQ_PROFILE=eip8288-7188434f-pq780d3d1f-il-v1', args)
        with self.assertRaises(ValueError):
            build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture', pq_profile='unknown')

    def test_explicit_minimal_shipping_features_and_bounded_jobs(self):
        args = build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture',
                             rust_features='spec-minimal,portable', lcli_features='portable', cargo_jobs=2)
        self.assertIn('FEATURES=spec-minimal,portable', args)
        self.assertIn('LCLI_FEATURES=portable', args)
        self.assertIn('CARGO_BUILD_JOBS=2', args)
        for value in ['', 'portable;echo bad', '$(secret)', 'a b', 'a,,b']:
            with self.assertRaises(ValueError):
                build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture', rust_features=value)
        for jobs in [0,17,True,'2']:
            with self.assertRaises(ValueError):
                build.command(Path('/source'), Path('/recipe'), 'a'*40, 'native:fixture', cargo_jobs=jobs)

    def test_proxy_credentials_are_not_literal_build_arguments(self):
        secret = 'http://fixture-user:fixture-password@192.0.2.10:8080'
        args = build.command(Path('/source'), Path('/recipe'), 'a'*40, 'client:fixture',
                             environment={'HTTPS_PROXY': secret, 'unrelated': 'no'})
        self.assertIn('HTTPS_PROXY', args)
        self.assertNotIn(secret, ' '.join(args))
        self.assertNotIn('unrelated', args)
        self.assertNotIn('HTTPS_PROXY='+secret, args)

    def test_selected_vm_proxy_is_used_without_importing_unrelated_environment(self):
        host = {'DOCKER_HOST': 'unix:///home/test/.colima/owned/docker.sock', 'DOCKER_CONTEXT': 'different', 'HTTPS_PROXY': 'host-only', 'KEEP': 'host'}
        reply = subprocess.CompletedProcess([], 0, 'HTTPS_PROXY=http://192.0.2.11:8080\nSECRET_FIXTURE=never-import\n', '')
        with patch.dict(os.environ, host, clear=True), patch.object(build.subprocess, 'run', return_value=reply):
            result = build.build_environment('owned')
        self.assertEqual(result['HTTPS_PROXY'], 'http://192.0.2.11:8080')
        self.assertEqual(result['KEEP'], 'host')
        self.assertNotIn('SECRET_FIXTURE', result)
        self.assertNotIn('DOCKER_CONTEXT', result)

    def test_wrong_vm_endpoint_and_incomplete_source_receipt_fail_before_building(self):
        with patch.dict(os.environ, {'DOCKER_HOST': 'unix:///different/docker.sock'}, clear=True):
            with patch.object(build.subprocess, 'run', side_effect=AssertionError('must not contact another VM')):
                with self.assertRaises(ValueError):
                    build.build_environment('owned')
        for revision in ('HEAD', 'a'*39, 'z'*40):
            with self.subTest(revision=revision), self.assertRaises(ValueError):
                build.command(Path('/source'), Path('/recipe'), revision, 'client:fixture')
