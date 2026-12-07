#!/usr/bin/env python3
"""Build an archived component, forwarding only predefined proxy build arguments."""
import argparse
import os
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


def command(context, dockerfile, revision, image, repository=None, environment=None):
    if len(revision) != 40 or any(c not in '0123456789abcdef' for c in revision):
        raise ValueError('build requires the full source commit')
    args = ['docker', 'build', '--progress', 'plain', '-f', str(dockerfile),
            '--build-arg', 'SOURCE_REVISION='+revision]
    if repository:
        args += ['--build-arg', 'SOURCE_REPOSITORY='+repository]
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
    args = parser.parse_args()
    environment = build_environment(args.colima_profile)
    invocation = command(args.context, args.dockerfile, args.source_revision,
                         args.image, args.source_repository, environment)
    raise SystemExit(subprocess.run(invocation, env=environment).returncode)


if __name__ == '__main__':
    main()
