#!/usr/bin/env python3
"""Test-only driver for real PQ HTTP/chain reorg fixtures.

Finality here is explicitly harness-controlled native EL fork choice. This
adapter cannot qualify independent CL finality or a new EIP-8288 devnet.
"""
import argparse
import json
from urllib.request import Request, urlopen

from transaction_confirmation import candidate, confirm


def rpc(endpoint, method, *params):
    request = Request(endpoint, json.dumps({'jsonrpc': '2.0', 'id': 1, 'method': method, 'params': params}).encode(),
                      headers={'Content-Type': 'application/json'})
    with urlopen(request, timeout=10) as response:
        reply = json.load(response)
    if reply.get('error') is not None:
        raise ValueError(reply['error'])
    return reply['result']


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--rpc', action='append', required=True)
    parser.add_argument('--raw', required=True)
    parser.add_argument('--transaction', required=True)
    args = parser.parse_args()
    def emit(event):
        print(json.dumps({'kind': 'observation', 'data': event}), flush=True)
    def finality(values):
        heads = [rpc(endpoint, 'eth_getBlockByNumber', 'finalized', False) for endpoint in args.rpc]
        if any(not head or int(head['number'], 16) < int(values[i]['receipt']['blockNumber'], 16) for i, head in enumerate(heads)):
            return None
        return {'confirmed': True, 'scope': 'native-el-harness-only', 'heads': heads}
    def readback(endpoint, signed):
        value = candidate(rpc, endpoint, signed['transaction'])
        if value is None:
            raise ValueError('finalized PQ transaction disappeared')
        return {'receipt': value['receipt']}
    result = confirm(args.rpc, {'raw': args.raw, 'transaction': args.transaction}, rpc, finality,
                     readback, timeout=60, interval=0.05, event=emit)
    print(json.dumps({'kind': 'complete', 'scope': 'pq-native-http-reorg-harness-only', **result}), flush=True)


if __name__ == '__main__':
    main()
