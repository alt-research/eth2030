"""Explicit independent PQ8288 proof-service deployment and identity checks."""
import os
import verify

SDK = '17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b'
PROTOCOL = 2
PORT = 49488


def record(value):
    selected = value.get('prover')
    if selected is None and not value.get('aggregation_service_required', False):
        return None
    if not isinstance(selected, dict):
        raise ValueError('required independent aggregation service is missing')
    image = selected.get('image')
    identity = image.get('id') if isinstance(image, dict) else None
    source = image.get('source') if isinstance(image, dict) else None
    if (not isinstance(identity, str) or not identity.startswith('sha256:') or len(identity) != 71
            or any(c not in '0123456789abcdef' for c in identity[7:])
            or not isinstance(source, str) or len(source) != 40 or any(c not in '0123456789abcdef' for c in source)):
        raise ValueError('aggregation service requires an immutable image and source receipt')
    if (selected.get('sdk') != SDK or selected.get('protocol') != PROTOCOL
            or selected.get('worker_sha256') != value.get('worker_sha256')
            or not isinstance(selected.get('worker_sha256'), str)
            or len(selected['worker_sha256']) != 64
            or any(c not in '0123456789abcdef' for c in selected['worker_sha256'])
            or type(selected.get('jobs')) is not int or not 1 <= selected['jobs'] <= 16):
        raise ValueError('aggregation service SDK, protocol, worker receipt or limits differ')
    return selected


def create_token(root):
    descriptor = os.open(root/'aggregator.token', os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(descriptor, 'w') as output:
        output.write(os.urandom(32).hex()+'\n')
        output.flush()
        os.fsync(output.fileno())


def token(root):
    with (root/'aggregator.token').open('rb') as source:
        raw = source.read(129)
    if len(raw) > 128:
        raise ValueError('aggregation service token file budget')
    try:
        result = raw.decode('ascii').strip()
        if len(result) != 64 or len(bytes.fromhex(result)) != 32:
            raise ValueError('invalid token')
    except (UnicodeError, ValueError) as error:
        raise ValueError('invalid aggregation service token file') from error
    return result


def service(root, value):
    selected = record(value)
    if selected is None:
        return None
    digest = selected['worker_sha256']
    return {
        'image': selected['image']['id'], 'entrypoint': ['pq8288-aggregator'],
        'restart': 'no', 'stop_signal': 'SIGINT', 'stop_grace_period': '60s', 'pull_policy': 'never',
        'environment': {'GOMAXPROCS': '2', 'RAYON_NUM_THREADS': '2'},
        'command': ['--listen', '0.0.0.0:8388', '--worker', '/usr/local/bin/pq8288-worker',
                    '--worker-sha256', digest, '--token-file', '/aggregator.token', '--jobs', str(selected['jobs'])],
        'volumes': [f'{root}/aggregator.token:/aggregator.token:ro'],
        'ports': [f'127.0.0.1:{PORT+value.get("port_offset", 0)}:8388'],
        'logging': {'options': {'max-size': '30m', 'max-file': '3'}},
        'healthcheck': {'test': ['CMD', 'pq8288-aggregator', 'health', '--url', 'http://127.0.0.1:8388',
                               '--worker-sha256', digest, '--token-file', '/aggregator.token'],
                        'interval': '30s', 'timeout': '10s', 'start_period': '30s', 'retries': 3},
    }


def status(root, value):
    selected = record(value)
    if selected is None:
        return None
    result = verify.request(f'http://127.0.0.1:{PORT+value.get("port_offset", 0)}/readyz', token=token(root))
    if (not isinstance(result, dict) or result.get('version') != PROTOCOL
            or result.get('leanVMRevision') != SDK or result.get('workerSHA256') != selected['worker_sha256']
            or result.get('status') != 'ready' or result.get('capacity') != selected['jobs']):
        raise ValueError('live aggregation service identity or readiness differs')
    for key in ['proofRequests', 'completedProofs', 'failedProofs', 'activeRequests']:
        if type(result.get(key)) is not int or result[key] < 0:
            raise ValueError('invalid live aggregation service counters')
    return result


def dora_configuration(value):
    """Public endpoint/identity and server-only credential path, never a token."""
    selected = record(value)
    if selected is None:
        return ''
    return ('pqc:\n  aggregatorURL: http://pq-aggregator:8388\n'
            '  tokenFile: /aggregator.token\n'
            f'  workerSHA256: "{selected["worker_sha256"]}"\n')
