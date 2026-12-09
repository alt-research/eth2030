#!/usr/bin/env python3
"""Build an archived component, forwarding only predefined proxy build arguments."""
import argparse
import os
import re
from pathlib import Path
import subprocess

PROXIES = ('HTTP_PROXY', 'HTTPS_PROXY', 'ALL_PROXY', 'NO_PROXY',
           'http_proxy', 'https_proxy', 'all_proxy', 'no_proxy')


def build_environment(profile=None):
    environment = dict(os.environ)
    if profile:
        endpoint = environment.get('DOCKER_HOST', '')
        if not endpoint.endswith('/.colima/'+profile+'/docker.sock'):
            raise ValueError('select the requested Colima Docker endpoint explicitly before building')
        environment.pop('DOCKER_CONTEXT', None)
        result = subprocess.run(['colima', 'ssh', '--profile', profile, '--', 'env'],
                                text=True, capture_output=True)
        if result.returncode:
            raise RuntimeError('cannot read selected build VM proxy configuration')
        guest = dict(line.split('=', 1) for line in result.stdout.splitlines() if '=' in line)
        for name in PROXIES:
            environment.pop(name, None)
            if guest.get(name):
                environment[name] = guest[name]
    return environment


def command(context, dockerfile, revision, image, repository=None, environment=None,
            rust_features=None, lcli_features=None, cargo_jobs=None, pq_profile=None, release_source=False,
            qualified_native_image=None):
    if len(revision) != 40 or any(c not in '0123456789abcdef' for c in revision):
        raise ValueError('build requires the full source commit')
    args = ['docker', 'build', '--progress', 'plain', '-f', str(dockerfile),
            '--build-arg', 'SOURCE_REVISION='+revision]
    if repository:
        args += ['--build-arg', 'SOURCE_REPOSITORY='+repository]
    for name, value in [('FEATURES', rust_features), ('LCLI_FEATURES', lcli_features)]:
        if value is not None:
            if not re.fullmatch(r'[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)?(?:,[A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)?)*', value):
                raise ValueError('invalid explicit Cargo feature list')
            args += ['--build-arg', name+'='+value]
    if cargo_jobs is not None:
        if type(cargo_jobs) is not int or not 1 <= cargo_jobs <= 16:
            raise ValueError('Cargo build jobs must be1..16')
        args += ['--build-arg', 'CARGO_BUILD_JOBS='+str(cargo_jobs)]
    if pq_profile is not None:
        if pq_profile not in ['pq8288-87000095-sighash-v1', 'eip8288-7188434f-pq780d3d1f-il-v1']:
            raise ValueError('unknown private deployment profile')
        args += ['--build-arg', 'PQ_PROFILE='+pq_profile]
    if release_source:
        args += ['--build-arg', 'release='+revision]
    if qualified_native_image is not None:
        if not re.fullmatch(r'sha256:[0-9a-f]{64}', qualified_native_image):
            raise ValueError('qualified SDK image requires an immutable local image ID')
        args += ['--build-arg', 'QUALIFIED_NATIVE_IMAGE='+qualified_native_image]
        args += ['--build-arg', 'QUALIFIED_NATIVE_TAG=eth2030-qualified-sdk:'+qualified_native_image[7:]]
    for name in PROXIES:
        if (environment or {}).get(name):
            # Docker's predefined proxy arguments are supplied from the child
            # environment, not literal command arguments or recorded metadata.
            args += ['--build-arg', name]
    return args+['-t', image, str(context)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--context', required=True, type=lambda p: Path(p).resolve(strict=True))
    parser.add_argument('--dockerfile', required=True, type=lambda p: Path(p).resolve(strict=True))
    parser.add_argument('--source-revision', required=True)
    parser.add_argument('--image', required=True)
    parser.add_argument('--source-repository')
    parser.add_argument('--colima-profile')
    parser.add_argument('--rust-features')
    parser.add_argument('--lcli-features')
    parser.add_argument('--cargo-jobs', type=int)
    parser.add_argument('--pq-profile')
    parser.add_argument('--release-source', action='store_true')
    parser.add_argument('--qualified-native-image')
    args = parser.parse_args()
    environment = build_environment(args.colima_profile)
    invocation = command(args.context, args.dockerfile, args.source_revision,
                         args.image, args.source_repository, environment,
                         args.rust_features, args.lcli_features, args.cargo_jobs, args.pq_profile, args.release_source,
                         args.qualified_native_image)
    if args.qualified_native_image:
        # BuildKit resolves a local named base reliably. The unique tag embeds
        # the required image ID; verify it before and after the build.
        tag = 'eth2030-qualified-sdk:'+args.qualified_native_image[7:]
        subprocess.run(['docker', 'tag', args.qualified_native_image, tag], check=True, env=environment)
        actual = subprocess.check_output(['docker', 'image', 'inspect', '--format', '{{.Id}}', tag],
                                         text=True, env=environment).strip()
        if actual != args.qualified_native_image:
            raise ValueError('qualified SDK base tag differs from its required image ID')
    result = subprocess.run(invocation, env=environment)
    if args.qualified_native_image:
        actual = subprocess.check_output(['docker', 'image', 'inspect', '--format', '{{.Id}}', tag],
                                         text=True, env=environment).strip()
        if actual != args.qualified_native_image:
            raise ValueError('qualified SDK base tag changed during the build')
    raise SystemExit(result.returncode)


if __name__ == '__main__':
    main()
