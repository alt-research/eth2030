"""Stage and check an isolated Public8288 operator release. Never start a node."""

import argparse
import hashlib
import json
import os
import re
import subprocess
import tempfile
from pathlib import Path

from batches import STRESS_GAS
from cuda_service import AGGREGATE_SPEED
from qualification import CORPUS, genesis_validators
from signed import wallet
from tenant_ops import load, require

HERE = Path(__file__).resolve().parent
PROFILE = "eth2030-8288-p0-v6"
NETWORK = 8288002
GLOAS = "0x82880006"
GENESIS_VERSION = "0x00000001"
LIGHTHOUSE = "61e72a585211ebd75ed4d1596380ffa41f8412e9"
MANIFEST = "manifest.json"
# Pinned minimal Gloas BeaconState and LegacyValidator wire layout.
REGISTRY = 14405
VALIDATOR_SIZE = 121
COUNT = 32
BALANCES = REGISTRY + COUNT * VALIDATOR_SIZE


def encode(value):
    return (json.dumps(value, sort_keys=True, indent=2, allow_nan=False) + "\n").encode()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def hexbytes(value, width):
    require(isinstance(value, str) and re.fullmatch(r"0x[0-9a-f]{%d}" % (2 * width), value),
            f"expected {width} lowercase hex bytes")
    return bytes.fromhex(value[2:])


def genesis(funding, *, full_blocks=False):
    """Extend the pinned predeploys with explicitly funded operator accounts only."""
    require(type(funding) is dict and funding, "empty operator allocation")
    spec = load(CORPUS / "genesis.json")
    if full_blocks:
        spec["gasLimit"] = hex(STRESS_GAS)
    used = set()
    for address, entry in funding.items():
        hexbytes(address, 20)
        n = int(address, 16)
        require(address not in spec["alloc"] and 0xffff < n < 2**160 - 2 and
                not 0x82880002 <= n < 0x82880012 and not 0xa0000000 <= n < 0xa0008000,
                "reserved or rehearsal address")
        require(type(entry) is dict and set(entry) in ({"balance"}, {"balance", "public_key"}),
                "only balance and optional public_key are accepted")
        amount = entry["balance"]
        require(isinstance(amount, str) and re.fullmatch("[1-9][0-9]{0,77}", amount)
                and int(amount) < 2**256, "expected positive decimal wei within uint256")
        account = {"balance": amount}
        if "public_key" in entry:
            key = hexbytes(entry["public_key"], 36)
            require(any(key) and key not in used, "zero or repeated wallet key")
            used.add(key)
            account["code"] = wallet(key)
        spec["alloc"][address] = account
    return encode(spec)


def block_zero(binary, data):
    # Derive from the same bytes we will release, even if the source file changes.
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "genesis.json"
        path.write_bytes(data)
        result = subprocess.check_output([binary.resolve(), path], timeout=60)
    return json.loads(result)


def observations(paths):
    require(not paths[0].samefile(paths[1]), "capture each node in a separate file")
    return [load(path) for path in paths]


def check_el(binary, data, observations):
    local = block_zero(binary, data)
    spec = json.loads(data)
    require(len(observations) == 2, "need two block-zero observations")
    for row in observations:
        require(isinstance(row, dict) and "error" not in row and isinstance(row.get("result"), dict),
                "expected successful block-zero JSON-RPC response")
        block = row["result"]
        for k in ("hash", "parentHash", "stateRoot", "receiptsRoot"):
            require(block.get(k) == local[k], f"EL {k} disagrees with the local genesis")
        for k, expected in (("number", 0), ("timestamp", 0), ("gasUsed", 0),
                            ("baseFeePerGas", 1), ("gasLimit", int(spec["gasLimit"], 16))):
            require(block.get(k) == hex(expected), f"wrong EL {k}")
        require(block.get("extraData") == spec["extraData"] and block.get("transactions") == [],
                "unexpected EL marker or transactions")
    return local


def empty_root(depth):
    root = bytes(32)
    for _ in range(depth):
        root = hashlib.sha256(root + root).digest()
    return "0x" + digest(root + bytes(32))


def header(data, local):
    spec = json.loads(data)
    return dict(parent_hash=local["parentHash"], fee_recipient="0x" + "00" * 20,
                state_root=local["stateRoot"], receipts_root=local["receiptsRoot"],
                logs_bloom="0x" + "00" * 256, prev_randao="0x" + "00" * 32,
                block_number="0", gas_limit=str(int(spec["gasLimit"], 16)), gas_used="0",
                timestamp="0", extra_data=spec["extraData"], base_fee_per_gas="1",
                block_hash=local["hash"], transactions_root=empty_root(20),
                withdrawals_root=empty_root(2), blob_gas_used="0", excess_blob_gas="0")


def validator_root(state):
    """Gloas SSZ ProgressiveList[LegacyValidator] in registry order."""
    def pair(a, b):
        return hashlib.sha256(a + b).digest()

    def tree(nodes):
        while len(nodes) > 1:
            nodes = [pair(a, b) for a, b in zip(nodes[::2], nodes[1::2])]
        return nodes[0]

    roots = []
    for i in range(COUNT):
        pos = REGISTRY + VALIDATOR_SIZE * i
        v = state[pos:pos+VALIDATOR_SIZE]
        require(v[88:105] == bytes(17) and v[105:] == b"\xff" * 16,
                "unexpected validator status at genesis")
        require(v[80:88] == state[BALANCES+i*8:BALANCES+(i+1)*8] == (32_000_000_000).to_bytes(8, "little"),
                "unexpected genesis balance")
        roots.append(tree([pair(v[:32], v[32:48] + bytes(16)), v[48:80],
                           v[80:88] + bytes(24), v[88:89] + bytes(31),
                           *(v[j:j+8] + bytes(24) for j in range(89, 121, 8))]))
    # Progressive merkleization uses successive subtrees of widths 1, 4, 16, 64.
    # With 32 validators only the last subtree needs zero padding.
    root = bytes(32)
    for start, width in ((21, 64), (5, 16), (1, 4), (0, 1)):
        nodes = roots[start:start+width]
        root = pair(tree(nodes + [bytes(32)] * (width-len(nodes))), root)
    return pair(root, len(roots).to_bytes(32, "little"))


def beacon_identity(state, block_hash, timestamp):
    # Only the pinned minimal Gloas lcli layout with 32 legacy BLS validators.
    # Beacon nodes still perform the full SSZ and consensus checks.
    require(type(timestamp) is int and 0 < timestamp < 2**64, "invalid ceremony time")
    require(len(state) == 19077 and state[:8] == timestamp.to_bytes(8, "little")
            and any(state[8:40]) and state[40:48] == bytes(8), "wrong genesis size, time, root or slot")
    require(state[48:64] == hexbytes(GLOAS, 4) * 2 + bytes(8), "wrong Gloas genesis fork")
    eth1 = 64 + 112 + 2 * 64 * 32 + 4
    validators = eth1 + 72 + 4 + 8
    # Two offsets, randao, slashings, participation offsets, justification,
    # checkpoints, inactivity offset and two minimal sync committees.
    latest = validators + 8 + 64 * 32 + 64 * 8 + 8 + 1 + 3 * 40 + 4 + 2 * 33 * 48
    expected = hexbytes(block_hash, 32)
    require(state[eth1+40:eth1+72] == state[latest:latest+32] == expected,
            "beacon state belongs to a different EL genesis")
    require(int.from_bytes(state[validators:validators+4], "little") == REGISTRY,
            "unexpected minimal registry offset")
    keys = genesis_validators(state)
    require(validator_root(state) == state[8:40], "beacon validator root mismatch")
    return dict(genesis_time=str(timestamp), genesis_validators_root="0x" + state[8:40].hex(),
                genesis_fork_version=GENESIS_VERSION, validator_count=len(keys))


def network_files(data):
    return {
        "genesis.json": data,
        "consensus/config.yaml": (HERE / "config.yaml").read_bytes(),
        "consensus/boot_enr.yaml": b"[]\n",
        "consensus/deposit_contract_block.txt": b"0",
    }


def release(data, state, local, timestamp):
    identity = beacon_identity(state, local["hash"], timestamp)
    files = network_files(data)
    files["consensus/genesis.ssz"] = state
    manifest = dict(schema=1, profile=PROFILE, network_id=NETWORK, gloas_fork_version=GLOAS,
                    profile_sha256=digest((CORPUS / "profile.json").read_bytes()),
                    lighthouse=LIGHTHOUSE, cuda_service=AGGREGATE_SPEED,
                    el_genesis=local["hash"], beacon=identity,
                    files={k: digest(v) for k, v in files.items()})
    files[MANIFEST] = encode(manifest)
    return files


def publish(directory, files):
    # Never recurse over the lcli directory. Publish the manifest last.
    directory.mkdir(mode=0o700)
    for name, value in files.items():
        target = directory / name
        target.parent.mkdir(exist_ok=True)
        with target.open("xb") as f:
            f.write(value)


def verify(directory, expected, funding, binary, timestamp, beacons=None, *, full_blocks=False):
    require(not directory.is_symlink() and directory.is_dir(), "invalid bundle directory")
    entries = {p.relative_to(directory).as_posix(): p for p in directory.rglob("*")}
    names = {*network_files(b""), "consensus/genesis.ssz", "consensus", MANIFEST}
    require(set(entries) == names
            and all(not p.is_symlink() and (p.is_dir() if n == "consensus" else p.is_file())
                    for n, p in entries.items()), "unexpected bundle content")
    raw = entries[MANIFEST].read_bytes()
    require(digest(raw) == expected, "manifest digest differs from the authenticated release")
    data = genesis(funding, full_blocks=full_blocks)
    local = block_zero(binary, data)
    state = entries["consensus/genesis.ssz"].read_bytes()
    files = release(data, state, local, timestamp)
    require(raw == files[MANIFEST], "manifest does not match local release inputs")
    for name, content in files.items():
        require(content == entries[name].read_bytes(), f"unexpected {name}")
    if beacons is not None:
        identity = json.loads(raw)["beacon"]
        require(len(beacons) == 2, "need two beacon observations")
        for response in beacons:
            require(isinstance(response, dict) and "error" not in response
                    and isinstance(response.get("data"), dict)
                    and all(response["data"].get(k) == identity[k] for k in
                            ("genesis_time", "genesis_validators_root", "genesis_fork_version")),
                    "beacon API differs from the authenticated release")
    return local["hash"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    for name in ("prepare", "header", "pack", "verify"):
        cli = sub.add_parser(name)
        cli.add_argument("--full-blocks", action="store_true",
                         help="use the 60M full-block genesis, only for a newly agreed network")
        cli.add_argument("--funding", required=True, type=Path)
        if name != "prepare":
            cli.add_argument("--blockzero", required=True, type=Path)
        if name in ("header", "pack"):
            cli.add_argument("--el", nargs=2, required=True, type=Path)
        if name in ("pack", "verify"):
            cli.add_argument("--time", required=True, type=int)
        if name == "pack":
            cli.add_argument("--state", type=Path, required=True)
        if name == "verify":
            cli.add_argument("--bundle", type=Path, required=True)
            cli.add_argument("--manifest-sha256", required=True)
            cli.add_argument("--beacons", type=Path, nargs=2)
        else:
            cli.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    funding = load(args.funding)
    if args.action == "verify":
        beacons = observations(args.beacons) if args.beacons else None
        block = verify(args.bundle, args.manifest_sha256, funding, args.blockzero, args.time, beacons, full_blocks=args.full_blocks)
        print("Bundle verified against block", block)
        print("Both beacon observations match" if beacons else "Live beacon observations pending")
        return
    data = genesis(funding, full_blocks=args.full_blocks)
    if args.action == "prepare":
        publish(args.out, network_files(data))
        return
    local = check_el(args.blockzero, data, observations(args.el))
    if args.action == "header":
        with args.out.open("xb") as f:
            f.write(encode(header(data, local)))
        return
    files = release(data, args.state.read_bytes(), local, args.time)
    publish(args.out, files)
    print(digest(files[MANIFEST]))


if __name__ == "__main__":
    os.umask(0o077)
    try:
        main()
    except (ValueError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
