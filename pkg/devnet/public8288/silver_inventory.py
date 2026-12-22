"""Preflight the fixed 192-validator Silver lab genesis before starting a VC."""
import argparse
from pathlib import Path
import struct

# Pinned Silver genesis SSZ only. Each Validator starts with the 48-byte
# signing key and the 32-byte VRF root. Cache records include an 8-byte tag.
COUNT, VALIDATOR_SIZE, KEY_SIZE, VRF_SIZE = 192, 153, 80, 2608
REGISTRY_OFFSETS = 524468


def check(state, public, vrf):
    if (len(state) < REGISTRY_OFFSETS + 8 or len(public) != COUNT * KEY_SIZE
            or len(vrf) != COUNT * VRF_SIZE):
        raise ValueError("wrong Silver inventory size")
    start, end = struct.unpack_from("<II", state, REGISTRY_OFFSETS)
    if not REGISTRY_OFFSETS + 8 <= start < end <= len(state) or end - start != COUNT * VALIDATOR_SIZE:
        raise ValueError("unexpected Silver registry offsets")
    keys, roots = set(), set()
    for i in range(COUNT):
        pos = start + VALIDATOR_SIZE * i
        record = public[i * KEY_SIZE:(i + 1) * KEY_SIZE]
        key, root = record[:48], record[48:]
        cache = i * VRF_SIZE + 8
        if (state[pos:pos + KEY_SIZE] != record or vrf[cache:cache + 32] != root
                or key in keys or root in roots or not any(key) or not any(root)):
            raise ValueError(f"invalid or mismatched Silver validator {i}")
        keys.add(key)
        roots.add(root)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("genesis", type=Path)
    parser.add_argument("keys", type=Path)
    args = parser.parse_args()
    check(args.genesis.read_bytes(), (args.keys / "keys.bin").read_bytes(),
          (args.keys / "keys.vrf").read_bytes())
    print(f"Matched {COUNT} Silver genesis public keys and VRF roots")
