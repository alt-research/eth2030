#!/usr/bin/env python3
"""Independent offline PROOF encoding/pricing oracle; no Go imports or execution.

These unsigned vectors qualify only wire/hash/pricing primitives. They are not
EELS fixtures and do not establish transaction or account validity.
"""
import copy
import json
from pathlib import Path
from codec_goldens import encode, keccak

ROOT = Path(__file__).resolve().parents[2]
TARGET = ROOT / 'specs/hegota/experiments/m0-m1/proof-goldens.json'

def signing_hash(payload):
    elided = copy.deepcopy(payload)
    for frame in elided[3]:
        if frame[0] == 4:
            raw = bytes.fromhex(frame[5][2:])
            proof = raw[64:]
            frame[5] = ['0x' + raw[:64].hex(), len(proof)]
            if frame[1] & 8:
                frame[5].append('0x' + keccak(proof).hex())
    return keccak(encode(elided)).hex()

def budget(payload):
    frames = payload[3]
    fixed = 12000 + 475 * len(frames)
    intrinsic = floor = fixed
    for mode, flags, target, limits, value, raw in frames:
        data = bytes.fromhex(raw[2:])
        intrinsic += 4 * sum(4 if b or mode == 4 and i >= 64 else 1 for i, b in enumerate(data))
        floor += 64 * len(data)
        if value and target != '0x' and target != payload[2]:
            intrinsic += 6000; floor += 6000
    ex = max(intrinsic + sum(f[3][0] for f in frames), floor)
    state = sum(f[3][1] for f in frames)
    return dict(Intrinsic=intrinsic, CalldataFloor=floor, ExecutionReservation=ex,
                StateReservation=state, MaxGas=ex+state)

def vectors():
    claim = bytes.fromhex('00'*12+'11'*20+'00'*32)
    base = [1337, 0, '0x'+'11'*20,
            [[4, 0, '0x'+'00'*18+'1001', [10000, 0], 0, '0x'+(claim+b'\x00\x01\x00').hex()],
             [1, 3, '0x', [20000, 0], 0, '0x00']], [10**18, 1], []]
    variants = [('canonical', copy.deepcopy(base))]
    def add(name, change):
        p=copy.deepcopy(base); change(p); variants.append((name,p))
    add('same-length-replacement',lambda p:p[3][0].__setitem__(5,'0x'+(claim+b'\xff'*3).hex()))
    add('longer-proof',lambda p:p[3][0].__setitem__(5,'0x'+(claim+b'\xff'*4).hex()))
    add('readable',lambda p:p[3][0].__setitem__(1,16))
    explicit=claim[:32]+b'\x22'*32
    add('explicit-message',lambda p:p[3][0].__setitem__(5,'0x'+(explicit+b'\x00\x01\x00').hex()))
    add('explicit-message-replacement',lambda p:p[3][0].__setitem__(5,'0x'+(explicit+b'\xff'*3).hex()))
    def committed(p): p[3][0][1]=8;p[3][0][5]='0x'+(explicit+b'\x00\x01\x00').hex()
    add('committed',committed)
    def replaced(p): committed(p);p[3][0][5]='0x'+(explicit+b'\xff'*3).hex()
    add('committed-replacement',replaced)
    def both(p): committed(p);p[3][0][1]=24
    add('committed-readable',both)
    add('largest-nonce',lambda p:p.__setitem__(1,2**64-2))
    add('uint256-chain-id',lambda p:p.__setitem__(0,2**256-1))
    add('multiple-leading-proofs',lambda p:p[3].insert(0,copy.deepcopy(p[3][0])))
    add('calldata-floor',lambda p:p[3][0].__setitem__(5,'0x'+(claim+bytes(7740)).hex()))
    add('value-and-state',lambda p:p[3].append([2,0,'0x'+'22'*20,[10000,183600],7,'0x']))
    rows=[]
    for name,p in variants:
        raw=encode(p)
        rows.append(dict(id=name,scope='encoding-hash-pricing-only',raw='0x'+raw.hex(),
                         hash='0x'+keccak(raw).hex(),signing_hash='0x'+signing_hash(p),budget=budget(p)))
    return dict(schema_version=1,profile='proof-12714-9c7074e0',
                source_revision='9c7074e01b8698e057aa46363761a902f4e3edd8',cases=rows)

if __name__ == '__main__':
    import argparse
    parser=argparse.ArgumentParser();parser.add_argument('--write',action='store_true');args=parser.parse_args()
    result=vectors()
    if args.write: TARGET.write_text(json.dumps(result,indent=2)+'\n')
    elif json.loads(TARGET.read_text()) != result: raise SystemExit('PROOF goldens differ; review the normative source')
    print(f'Verified {len(result["cases"])} independent PROOF wire/hash/pricing vectors')
