#!/usr/bin/env python3
"""Independently check EIP-2718 trie commitments to exact stripped wire bytes.

Test tooling only: install the normal devnet requirements plus trie==4.0.0.
The native client and its trie implementation are not imported. The existing
all-144 audit supplies the frozen canonical block inventory; original proofs,
keys and signer histories are never modified.
"""
import argparse
import hashlib
import importlib.metadata
import json
from pathlib import Path
import sys
import time

import rlp
from trie import HexaryTrie

REPOSITORY = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(REPOSITORY/'pkg/devnet/pq8288-genesis'))
import full_network as network
import verify


def require(value, message):
    if not value:
        raise ValueError(message)


def transaction_root(transactions):
    trie = HexaryTrie({})
    for index, transaction in enumerate(transactions):
        trie[rlp.encode(index)] = verify.data(transaction)
    return '0x'+trie.root_hash.hex()


def audit(root, output):
    campaign = network.metadata(root)
    require(campaign['observer'], 'three peers are required')
    inventory = json.loads((root/'captures/all-144-independent-audit.json').read_text())
    transactions = {x['id']: x for x in json.loads((root/'bootstrap/transactions.json').read_text())}
    require(transaction_root([]) == '0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421',
            'independent empty trie root differs')
    secret = bytes.fromhex((root/'jwt.hex').read_text().strip())
    results = []
    for entry in inventory['proofs']:
        observations = []
        for index in [1, 2, 3]:
            block = network.rpc(index, 'eth_getBlockByHash', [entry['block'], False])
            require(block is not None, 'canonical block missing')
            verify.check_header(block)
            bodies = verify.rpc(f'http://127.0.0.1:{49002+network.PORT_OFFSET+(index-1)*10}',
                                'engine_getPayloadBodiesByHashV3', [[block['hash']]], verify.jwt(secret))
            require(len(bodies) == 1 and bodies[0] is not None, 'retained body missing')
            wire = bodies[0]['transactions']
            actual = transaction_root(wire)
            require(actual == block['transactionsRoot'], 'exact stripped transaction trie root differs')
            complete = [transactions[x]['raw'] for x in block['transactions']]
            require(transaction_root(complete) != actual, 'complete proofs unexpectedly have the stripped wire root')
            changed = [wire[0][:-2]+('01' if wire[0][-2:] != '01' else '00')]+wire[1:]
            require(transaction_root(changed) != actual, 'wire-byte corruption did not change the root')
            observations.append({'node': index, 'root': actual, 'transactions': len(wire),
                                 'complete_wire_root': transaction_root(complete), 'corrupted_wire_rejected': True})
        require(len({x['root'] for x in observations}) == 1, 'peer trie disagreement')
        results.append({'block': entry['block'], 'observations': observations})
    report = {'time': int(time.time()), 'profile': campaign['profile'], 'blocks': len(results),
              'peer_bodies_verified': 3*len(results), 'independent_library': 'trie=='+importlib.metadata.version('trie'),
              'eip_2718_sha256': hashlib.sha256((REPOSITORY/'refs/EIPs/EIPS/eip-2718.md').read_bytes()).hexdigest(),
              'inventory_sha256': hashlib.sha256((root/'captures/all-144-independent-audit.json').read_bytes()).hexdigest(),
              'script_sha256': hashlib.sha256(Path(__file__).read_bytes()).hexdigest(), 'results': results}
    network.write_json(output, report, True)
    print(json.dumps({'blocks': len(results), 'peer_bodies': 3*len(results), 'exact_wire_roots': 'pass',
                      'complete_and_corrupted_wire_controls': 'rejected'}))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', required=True, type=lambda x: Path(x).resolve(strict=True))
    parser.add_argument('--output', required=True, type=Path)
    args = parser.parse_args()
    audit(args.root, args.output)
