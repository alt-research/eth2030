"""Native loopback devnet. Always allocate fresh validator keys and keep data on exit."""

import base64
import hashlib
import hmac
import json
import os
import runpy
import signal
import subprocess
import sys
import tempfile
import time
from contextlib import ExitStack

import cuda_service
import signed_reorg
from pathlib import Path
from urllib.request import Request, urlopen

os.umask(0o077)
offset = int(os.environ.get("P3_PORT_OFFSET", "0"))
base, service = (Path(a).resolve() for a in sys.argv[1:])
root = Path(tempfile.mkdtemp(prefix="public8288-", dir=os.environ.get("P3_RUN_DIRECTORY", "/tmp")))
print("work", root, flush=True)
net = root / "network"
net.mkdir()
cl = base / "target/debug"
corpus = Path("research/public8288")
pin = json.loads((corpus / "profile.json").read_text())
sessions = os.environ.get("S3_SESSIONS", "")
control = os.environ.get("S3_SESSION_CONTROL")
if control is not None:
    cuda_service.validate_sessions(sessions.split(","), control)
elif sessions not in ("", "pip3,liv3", "liv3,pip3"):
    raise ValueError("choose a mixed S3 session pair or leave S3_SESSIONS unset")
revision = (Path("core/public8288/s3-service.txt").read_text().strip()
            if sessions else pin["service"])
soak = int(os.environ.get("SILVER_8288_BATCHES", "0"))
cuda = os.environ.get("SILVER_8288_CUDA_BUNDLE")
partition = signed_reorg.enabled(os.environ.get("SILVER_8288_REORG", "0"), soak, cuda)
artifacts = [
    service / "services/target/release/leanvm-profiles",
    service / "services/target/release/leanvm-sidecar",
    service / "target/protocols/6/metal/profile-prover",
]
if cuda is not None:
    artifacts = cuda_service.bundle_files(cuda, soak)
workers = cuda_service.local_workers(os.environ.get("S3_LOCAL_THREADS"), cuda, soak, partition)
lead = cuda_service.genesis_lead(os.environ.get("P3_GENESIS_LEAD"), cuda, soak, partition)
if workers:
    os.environ.update(workers)
fresh_keys = os.environ.get("S3_FRESH_TEST_KEYS", "0")
if fresh_keys not in ("0", "1"):
    raise ValueError("invalid test key control")
if (control is not None or fresh_keys == "1") and (cuda is None or not soak or partition):
    raise ValueError("session controls require a dedicated signed CUDA soak")
tenant_plan = os.environ.get("S3_TENANT_PLAN")
tenant_tls = os.environ.get("S3_TENANT_TLS")
if (tenant_plan is None) != (tenant_tls is None):
    raise ValueError("set both S3_TENANT_PLAN and S3_TENANT_TLS")
if tenant_plan is not None and (not tenant_plan or not tenant_tls or not soak or not cuda or partition
                                or control is not None or "SILVER_8288_RELAYS" in os.environ
                                or "S3_PAIR_DIR" in os.environ):
    raise ValueError("tenant plan requires a dedicated paired CUDA replay without relay overrides")
if soak:
    if not sessions or soak < 2:
        raise ValueError("use both S3 session modes and at least two signed batches")
    revision = Path(__file__).with_name("silver-service.txt").read_text().strip()
if soak and tenant_plan is None:
    sockets = Path(os.environ["SILVER_8288_RELAYS"]).resolve()
    if not all((sockets / f"node{i}.sock").is_socket() for i in (1, 2)):
        raise ValueError("expected two local 8288 sidecars")
if cuda is not None or "S3_CUDA_REVISION" in os.environ:
    revision = cuda_service.service_revision(os.environ.get("S3_CUDA_REVISION"), cuda)


def source_id(ref):
    # The demo branch and its merge commit have identical trees.
    spec = ref + "^{tree}" if cuda is not None else ref
    return subprocess.check_output(["git", "-C", service, "rev-parse", "--verify", spec], text=True).strip()


if source_id("HEAD") != (source_id(revision) if cuda is not None else revision):
    raise ValueError("wrong service revision")
subprocess.run(
    [
        "git",
        "-C",
        service,
        "diff",
        "--quiet",
        "HEAD",
        "--",
        "services",
        "gpu/protocols",
    ],
    check=True,
)
if hashlib.sha256((base / "n.nupkg").read_bytes()).hexdigest() != pin["nuget_sha256"]:
    raise ValueError("wrong LeanPq package")


def sha(path):
    with path.open("rb") as f:
        h = hashlib.sha256()
        for chunk in iter(lambda: f.read(1048576), b""):
            h.update(chunk)
        return h.hexdigest()


evidence = {
    "profile": pin["profile"],
    "service": revision,
    "sessions": sessions.split(",") if sessions else ["rsm3", "rsm3"],
    "el_commit": subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(),
    "sha256": {
        p.name: sha(p)
        for p in [
            base / "el",
            base / "workload",
            *artifacts,
            cl / "lcli",
            cl / "lighthouse",
            corpus / "profile.json",
            corpus / "fixtures/v6.proof",
        ]
    },
}
if "S3_CUDA_WORKER" in os.environ:
    if cuda is None or tenant_plan is None:
        raise ValueError("experimental CUDA worker requires a signed paired tenant trial")
    evidence["cuda_worker"] = os.environ["S3_CUDA_WORKER"]
if cuda is not None:
    if lead != 40:
        evidence["genesis_lead_seconds"] = lead
    if workers:
        evidence["local_workers"] = workers
    if fresh_keys == "1":
        evidence["fresh_test_keys"] = True
    if control is not None:
        evidence["session_control"] = control
    evidence["backend"] = "cuda"
    cuda_service.validate_capture(evidence)
sys.path.insert(0, str(service / "services/profiles"))
start = runpy.run_path(str(service / "services/profiles/test.py"))["start"]


def stop(proc):
    if proc.poll() is None:
        proc.send_signal(signal.SIGINT)
        proc.wait(timeout=40)


batch_file = os.environ.get("S3_MODE1_GROUPS")
third = os.environ.get("S3_DIRECT_SOCKET")
bundle_mode = os.environ.get("S3_BUNDLE_MODE", "0")
if (bundle_mode not in ("0", "1") or ("S3_BUNDLE_MODE" in os.environ and not third)
        or third and (not batch_file or "S3_BLOCK_STRESS" not in os.environ or "S3_STREAM" not in os.environ
                      or os.environ.get("TZ") != "UTC")):
    raise ValueError("bundle mode needs a dedicated UTC full stream")


def launch(name, *args):
    print("starting", name, flush=True)
    consensus = name.startswith(("bn", "vc"))
    if cpu_split and consensus:
        args = ("taskset", "-c", ",".join(map(str, cpu_split["consensus"])), *args)
    with (root / name).open("a") as f:
        proc = subprocess.Popen(
            args,
            stdout=f,
            stderr=f,
            env=dict(os.environ, **({"ETH2030_PUBLIC8288_BUNDLE_SOCKET": str(root/f"direct-{name[2]}.sock")}
                                    if third and name in ("el1.log", "el2.log") else {}),
                     RAYON_NUM_THREADS=workers.get("RAYON_NUM_THREADS", "4"), RUST_MIN_STACK="33554432"),
        )
    stack.callback(stop, proc)
    if cpu_split:
        expected = set(cpu_split["consensus" if consensus else "execution"])
        for _ in range(100):
            if proc.poll() is not None:
                raise RuntimeError(f"exited before CPU binding: {name}")
            if os.sched_getaffinity(proc.pid) == expected:
                print("verified affinity", name, sorted(expected), flush=True)
                break
            time.sleep(.02)
        else:
            raise RuntimeError(f"wrong CPU binding: {name}")
    return proc


def url(port):
    return "http://127.0.0.1:" + str(port)


def rpc(i, method, *args):
    body = json.dumps(
        {"jsonrpc": "2.0", "id": 1, "method": method, "params": args}
    ).encode()
    with urlopen(
        Request(url(offset + 28540 + i), body, {"Content-Type": "application/json"}),
        timeout=12,
    ) as f:
        obj = json.load(f)
    if "error" in obj:
        raise ValueError(obj["error"])
    return obj["result"]


def get(i, path):
    with urlopen(url(offset + 25050 + i) + "/eth/v1/" + path, timeout=4) as f:
        return json.load(f)["data"]


def wait(fn, seconds=30):
    end = time.monotonic() + seconds
    exc = None
    while time.monotonic() < end:
        try:
            v = fn()
            if v:
                return v
        except (OSError, ValueError) as e:
            exc = e
        time.sleep(0.25)
    raise TimeoutError(str(exc))


def el(i):
    return launch(
        "el" + str(i) + ".log",
        base / "el",
        "--datadir",
        root / ("el" + str(i)),
        "--override.genesis",
        root / "genesis.json",
        "--networkid",
        "8288002",
        "--syncmode",
        "full",
        "--maxpeers",
        "8",
        "--port",
        str(offset + 30340 + i),
        "--nat",
        "extip:127.0.0.1",
        "--discovery.v4=false",
        "--discovery.v5=false",
        "--discovery.port",
        "0",
        "--ws.port",
        "0",
        "--http",
        "--http.addr",
        "127.0.0.1",
        "--http.port",
        str(offset + 28540 + i),
        "--http.api",
        "eth,net,web3,txpool,admin",
        "--rpc.allow-insecure",
        "--authrpc.addr",
        "127.0.0.1",
        "--authrpc.port",
        str(offset + 28550 + i),
        "--authrpc.jwtsecret",
        root / "jwt",
        "--public8288.package", base / "n.nupkg",
        *(tenant_flags[i-1] if tenant_flags else [
            "--experimental.public8288",
            *(["--public8288.scheduled"] if scheduled == "1" else []),
            *(["--public8288.economic"] if economic == "1" else []),
            *(["--public8288.pair-socket", sockets / f"pair{i}.sock",
               "--public8288.pair-dir", pair_dir] if paired else []),
            *(["--public8288.pair-low-capacity"] if i in reduced_tenants else []),
            "--public8288.socket",
            sockets / f"node{i}.sock" if soak else (root / "second.sock" if sessions and i == 2 else sock),
            *(["--public8288.session", sessions.split(",")[i - 1]] if sessions else []),
            *(["--public8288.fresh-pipeline"] if control in ("pip3", "paired") and sessions.split(",")[i - 1] == "pip3" else []),
            "--public8288.backend",
            evidence.get("backend", "metal"),
            "--public8288.generation",
            "1",
            "--public8288.region",
            bytes(range(32)).hex(),
        ]),
    )


def link():
    info = wait(lambda: rpc(1, "admin_nodeInfo"))
    print("linked", wait(lambda: rpc(2, "admin_addPeer", info["enode"])), flush=True)


def bn(i):
    extra = ["--disable-discovery", "--enr-tcp-port", str(offset + 29100 + i * 10)]
    if third:
        extra.append("--subscribe-all-subnets")
    return launch(
        "bn" + str(i) + ".log",
        cl / "lighthouse",
        *common,
        "bn",
        "--datadir",
        root / ("bn" + str(i)),
        "--http",
        "--http-port",
        str(offset + 25050 + i),
        "--listen-address",
        "127.0.0.1",
        "--enr-address",
        "127.0.0.1",
        "--port",
        str(offset + 29100 + i * 10),
        "--disable-upnp",
        "--enable-private-discovery",
        "--disable-packet-filter",
        "--target-peers",
        "1",
        "--supernode",
        "--allow-insecure-genesis-sync",
        "--archive",
        "--execution-endpoint",
        url(offset + 28550 + i),
        "--execution-jwt",
        root / "jwt",
        *(["--prepare-payload-lookahead", str(evidence["lookahead_ms"])] if scheduled == "1" else []),
        "--execution-timeout-multiplier",
        "4",
        *extra,
    )


def submit(n):
    if partition:
        return trial.send(n)
    raw = subprocess.check_output([base / "workload", str(n)], text=True)
    return rpc(2, "eth_sendDependencyWrapper8288", raw)[0]


def empty(depth):
    h = bytes(32)
    for _ in range(depth):
        h = hashlib.sha256(h + h).digest()
    return "0x" + hashlib.sha256(h + bytes(32)).hexdigest()


def connect(action="add"):
    enr = get(1, "node/identity")["enr"]
    req = Request(
        url(offset + 25052) + "/lighthouse/" + action + "_peer",
        json.dumps({"enr": enr}).encode(),
        {"Content-Type": "application/json"},
    )
    with urlopen(req, timeout=4) as f:
        print("peer", action, f.status)


def peers():
    return int(get(2, "node/peer_count")["connected"])


def head(i):
    h = get(i, "beacon/headers/head")
    f = get(i, "beacon/states/head/finality_checkpoints")["finalized"]
    b = rpc(i, "eth_getBlockByNumber", "latest", False)
    return {
        "slot": int(h["header"]["message"]["slot"]),
        "root": h["root"],
        "epoch": int(f["epoch"]),
        "finalized": f["root"],
        "number": int(b["number"], 16),
        "block": b["hash"],
    }


def snapshot():
    state = [head(i) for i in (1, 2)]
    print("heads", int(time.time()) - t, peers(), json.dumps(state))
    return state


def bodies(i, h):
    def encode(data):
        return base64.urlsafe_b64encode(data).rstrip(b"=")

    message = (
        encode(b'{"alg":"HS256","typ":"JWT"}')
        + b"."
        + encode(json.dumps({"iat": int(time.time())}).encode())
    )
    key = bytes.fromhex((root / "jwt").read_text())
    token = (
        message + b"." + encode(hmac.new(key, message, hashlib.sha256).digest())
    ).decode()
    body = json.dumps(
        {
            "id": 1,
            "jsonrpc": "2.0",
            "method": "engine_getPayloadBodiesByHashV3",
            "params": [[h]],
        }
    ).encode()
    with urlopen(
        Request(
            url(offset + 28550 + i),
            body,
            {"Content-Type": "application/json", "Authorization": "Bearer " + token},
        ),
        timeout=10,
    ) as f:
        return json.load(f)["result"][0]


def audit(tx):
    if partition:
        return trial.audit(trial.ids.index(tx))
    records = []
    vector = json.loads((corpus / "fixtures/vectors.json").read_text())
    for i in (1, 2):
        receipt = rpc(i, "eth_getTransactionReceipt", tx)
        if not receipt or receipt["status"] != "0x1":
            raise RuntimeError(("receipt", tx, i, receipt))
        b = rpc(i, "eth_getBlockByNumber", receipt["blockNumber"], False)
        if b["hash"] != receipt["blockHash"] or tx not in b["transactions"]:
            raise RuntimeError("noncanonical transaction")
        if (
            b["dependencyProofHash"] != "0x" + vector["dependency_proof_hash"]
            or b["blockDepsHash"] != "0x" + vector["block_deps_hash"]
        ):
            raise RuntimeError("commitments")
        proof = bodies(i, b["hash"])["dependencyProof"]
        if bytes.fromhex(proof[2:]) != (corpus / "fixtures/v6.proof").read_bytes():
            raise RuntimeError("wrong retained proof")
        slot = int(b["slotNumber"], 16)
        env = get(i, "beacon/execution_payload_envelopes/" + str(slot))
        payload = env["message"]["payload"]
        if (
            payload["block_hash"] != b["hash"]
            or payload.get("dependency_proof") != proof
        ):
            raise RuntimeError(("CL proof mismatch", i, slot, list(payload)))
        records.append(
            {
                "tx": tx,
                "block": b["hash"],
                "slot": slot,
                "proof": b["dependencyProofHash"],
                "deps": b["blockDepsHash"],
                "state": b["stateRoot"],
            }
        )
    if records[0] != records[1]:
        raise RuntimeError("observer disagrees")
    print("audit", json.dumps(records[0]))
    return records[0]


def vc(i):
    return launch(
        "vc" + str(i) + ".log",
        cl / "lighthouse",
        *common,
        "vc",
        "--datadir",
        root / ("vc" + str(i)),
        "--init-slashing-protection",
        "--beacon-nodes",
        url(offset + 25050 + i),
        "--suggested-fee-recipient",
        "0x" + "ab" * 20,
    )


scheduled = os.environ.get("S3_SCHEDULED", "0")
if scheduled not in ("0", "1") or scheduled == "1" and not batch_file:
    raise ValueError("S3_SCHEDULED requires an isolated Mode 1 workload")
economic = os.environ.get("S3_ECONOMIC", "0")
if economic not in ("0", "1") or economic == "1" and scheduled != "1":
    raise ValueError("economic selection requires P1 scheduling")
tenant_flags = None
pair_dir = os.environ.get("S3_PAIR_DIR")
if tenant_plan is not None:
    from tenant_binding import bind
    if (revision != cuda_service.AGGREGATE_SPEED or economic != "1"
            or "S3_PAIR_LOW_CAPACITY" in os.environ
            or os.environ.get("S3_MODE1_WAVE") != "mixed" or fresh_keys != "1"):
        raise ValueError("incompatible tenant trial controls")
    tenant_flags, evidence["tenant_binding"] = bind(Path(tenant_plan), Path(tenant_tls), evidence["sessions"], worker=evidence.get("cuda_worker"))
    pair_dir = tenant_flags[0][tenant_flags[0].index("--public8288.pair-dir") + 1]
paired = pair_dir is not None
reduced_tenants = cuda_service.reduced_tenants(os.environ.get("S3_PAIR_LOW_CAPACITY"), paired)
if tenant_plan is not None:
    evidence["capacity_policy"] = "adaptive"
if reduced_tenants or tenant_plan is not None:
    evidence["reduced_tenants"] = reduced_tenants
if paired:
    if (economic != "1" or cuda is None or not soak or not Path(pair_dir).is_absolute()
            or not Path(pair_dir).is_dir()):
        raise ValueError("S3_PAIR_DIR requires an existing absolute directory and economic CUDA replay")
    evidence["paired"] = True
preload = os.environ.get("S3_MODE1_PRELOAD", "0")
if preload not in ("0", "1") or preload == "1" and (scheduled != "1" or lead < 150 or soak != 64):
    raise ValueError("preload requires P1, 64 groups and at least 150 seconds of lead")
if scheduled == "1":
    import batches
    evidence.update(preload=preload == "1", scheduled=True,
                    lookahead_ms=batches.scheduled_lookahead_ms(preload == "1"))
if "S3_STAGGERED" in os.environ:
    import batches
    evidence["staggered"] = batches.staggered_stream(
        os.environ["S3_STAGGERED"], paired, os.environ.get("S3_MODE1_WAVE"), soak)
if "S3_ARRIVAL_SEED" in os.environ:
    import batches
    if not paired or os.environ.get("S3_MODE1_WAVE") != "mixed":
        raise ValueError("S3_ARRIVAL_SEED requires paired mixed Mode 1 input")
    evidence["arrival_seed"] = os.environ["S3_ARRIVAL_SEED"]
    batches.stream_offsets(dict(evidence, mixed=True), soak, 0)
if batch_file is None and "S3_MODE1_WAVE" in os.environ:
    raise ValueError("group cadence requires Mode 1 input")
if batch_file is not None and (fresh_keys != "1" or control is not None):
    raise ValueError("Mode 1 groups require isolated CUDA user genesis")
cl_cpus = os.environ.get("S3_CL_CPUS")
cpu_split = cuda_service.split_cpus(
    cl_cpus, os.sched_getaffinity(0) if cl_cpus is not None and hasattr(os, "sched_getaffinity") else (),
    paired=paired, mixed=batch_file is not None and os.environ.get("S3_MODE1_WAVE") == "mixed")
if cpu_split:
    # The observer and its independent verifier inherit the execution set.
    os.sched_setaffinity(0, cpu_split["execution"])
    if os.sched_getaffinity(0) != set(cpu_split["execution"]):
        raise RuntimeError("incomplete execution CPU binding")
    evidence["cpu_split"] = cpu_split
with ExitStack() as stack:
    if batch_file is not None:
        import batches
        wave = batches.wave_size(os.environ.get("S3_MODE1_WAVE", "2"), soak)
        if economic == "1":
            evidence.update(economic=True)
        if wave == 0:
            if scheduled != "1" or preload == "1":
                raise ValueError("mixed waves require a scheduled streaming chain")
            evidence.update(mixed=True)
            if paired:
                evidence["lookahead_ms"] = batches.scheduled_lookahead_ms(False, paired_stream=True)
        if "S3_BLOCK_STRESS" in os.environ:
            if os.environ["S3_BLOCK_STRESS"] != "1" or tenant_plan is None or lead < 75 or "S3_MIXED_GAS" in os.environ:
                raise ValueError("block stress requires fresh tenant genesis with dedicated gas and lead")
            evidence["block_stress"] = True
            if "S3_STREAM" in os.environ:
                if os.environ["S3_STREAM"] != "1" or lead < 90:
                    raise ValueError("live streams require S3_STREAM=1 and at least 90 seconds for both VCs")
                exchange = root / "public-parts"
                exchange.mkdir(mode=0o700)
                os.environ["ETH2030_PUBLIC8288_STREAM_DIR"] = str(exchange)
                evidence["stream"] = True
            if not third:
                batches.stream_offsets(evidence, soak, wave)
        if third:
            import direct
            if not evidence.get("stream") or wave or soak not in ((256, 512) if bundle_mode == "1" else (256,)) or not Path(third).is_socket():
                raise ValueError("direct mode requires complete live inventories and a third relay")
            from tenant_binding import handshake
            tenant = json.loads((Path(tenant_plan)/"policy.json").read_text())["tenants"][0]
            if tenant["session"] != "pip3" or tenant["generation"] != 1:
                raise ValueError("direct test requires the first tenant on PIP3 generation 1")
            instance = hashlib.sha256(handshake(Path(third), tenant, "cuda", True)).hexdigest()
            if instance in evidence["tenant_binding"]["instances"]:
                raise ValueError("third prover aliases a paired service")
            evidence["third_instance"] = instance
            evidence["lookahead_ms"] = 2100
            evidence["mode"] = int(bundle_mode)
            if reduced_tenants or any(k in evidence for k in ("arrival_seed", "staggered")):
                raise ValueError("bundle workload requires full capacity without arrival overrides")
            if bundle_mode == "1":
                keys, groups = batches.load_groups(Path(batch_file), soak, extended=True)
                batches.check_groups(base, keys, groups)
                groups = [bytes.fromhex(raw[2:]) for _,raw in groups]
            else:
                keys = direct.read_keys(Path(batch_file))
        else:
            leaves = [] if wave == 0 or economic == "1" else None
            keys, groups = batches.load_groups(Path(batch_file), soak, extended=wave == 0, leaves=leaves)
            if leaves is not None:
                evidence["leaves"] = leaves
            batches.check_groups(base, keys, groups)
        evidence["groups_sha256"] = sha(Path(batch_file))
    elif soak:
        from signed import signed
        producer = signed(base, soak, fresh=fresh_keys == "1")
        stack.callback(producer.close)
        wallet, keys = next(producer)
        if partition:
            trial = signed_reorg.SignedReorg(base, keys, producer, rpc, bodies, get)
    elif sessions:
        sock, _, _ = start(stack, root, "metal", second=True)
    else:
        sock, _, _ = start(stack, root, "metal")
    (root / "jwt").write_text(os.urandom(32).hex())
    g = json.loads((corpus / "genesis.json").read_text())
    if "S3_MIXED_GAS" in os.environ:
        import batches
        evidence["mixed_gas"] = batches.mixed_gas(os.environ["S3_MIXED_GAS"], paired=paired,
                                                  mixed=evidence.get("mixed", False))
    if batch_file is not None:
        batches.allocate(g, keys, wave, gas=evidence.get("mixed_gas"))
        if evidence.get("block_stress"):
            g["gasLimit"] = hex(batches.STRESS_GAS)
    else:
        g["alloc"]["0x" + "00" * 16 + "82880002"] = {
            "balance": "10000000000000000000",
            "code": wallet if soak else "0x60035f5faa",
        }
        if soak:
            for index in range(1, 16):
                address = f"0x{0x82880002+index:040x}"
                if address in g["alloc"]:
                    raise ValueError("fixture wallet conflicts with genesis")
                g["alloc"][address] = dict(g["alloc"]["0x" + "00" * 16 + "82880002"])
    (root / "genesis.json").write_text(json.dumps(g))
    if batch_file is not None:
        batches.check_ports(offset)
    leader = el(1)
    follower = el(2)
    genesis = wait(lambda: rpc(1, "eth_getBlockByNumber", "0x0", False), seconds=90 if soak > 512 else 30)
    if batch_file is not None:
        peer_genesis = wait(lambda: rpc(2, "eth_getBlockByNumber", "0x0", False))
        batches.require_running(leader, follower)
        if peer_genesis["hash"] != genesis["hash"]:
            raise ValueError("different execution genesis")
    print("genesis", genesis["hash"], flush=True)
    link()
    header = {
        "parent_hash": genesis["parentHash"],
        "fee_recipient": "0x" + "00" * 20,
        "state_root": genesis["stateRoot"],
        "receipts_root": genesis["receiptsRoot"],
        "logs_bloom": "0x" + "00" * 256,
        "prev_randao": "0x" + "00" * 32,
        "block_number": "0",
        "gas_limit": str(int(g["gasLimit"], 16)),
        "gas_used": "0",
        "timestamp": "0",
        "extra_data": g["extraData"],
        "base_fee_per_gas": "1",
        "block_hash": genesis["hash"],
        "transactions_root": empty(20),
        "withdrawals_root": empty(2),
        "blob_gas_used": "0",
        "excess_blob_gas": "0",
    }
    (root / "header.json").write_text(json.dumps(header))
    (net / "config.yaml").write_bytes(
        Path(__file__).with_name("config.yaml").read_bytes()
    )
    (net / "deposit_contract_block.txt").write_text("0")
    (net / "boot_enr.yaml").write_text("[]\n")
    t = int(time.time()) + lead
    subprocess.run(
        [
            cl / "lcli",
            "--spec",
            "minimal",
            "--testnet-dir",
            net,
            "public8288-devnet",
            "--header",
            root / "header.json",
            "--time",
            str(t),
            "--datadir",
            root / "vc",
        ],
        check=True,
    )
    (net / "genesis.ssz").write_bytes((root / "vc/genesis.ssz").read_bytes())
    common = ["--experimental-public8288", "--testnet-dir", net]

    # Partition fresh keystores once, before either VC starts. Never copy or
    # reinitialize a signing database. The minority observer can be restarted.
    for i in (1, 2):
        for name in ("validators", "secrets"):
            (root / ("vc" + str(i)) / name).mkdir(parents=True)
    for idx, folder in enumerate(sorted((root / "vc/validators").glob("0x*"))):
        dest = root / ("vc1" if idx < (16 if third else 23) else "vc2")
        folder.rename(dest / "validators" / folder.name)
        (root / "vc/secrets" / folder.name).rename(dest / "secrets" / folder.name)
    primary_bn = bn(1)
    observer = bn(2)
    wait(lambda: get(1, "node/identity"))
    wait(lambda: get(2, "node/identity"))
    if batch_file is not None:
        batches.require_running(leader, follower, primary_bn, observer)
        batches.check_identity(net / "genesis.ssz", t, [get(i, "beacon/genesis") for i in (1, 2)])
    connect()
    first_vc = vc(1)
    second_vc = vc(2)
    evidence.update(
        genesis=genesis["hash"],
        genesis_time=t,
        genesis_validators_root=get(1, "beacon/genesis")["genesis_validators_root"],
    )
    evidence["sha256"].update(
        {
            p.name: sha(p)
            for p in [net / "genesis.ssz", net / "config.yaml", root / "genesis.json"]
        }
    )
    print("genesis time", t, "delta", t - time.time())
    if batch_file is not None:
        batches.wait_peer(wait, peers, connect)
        batches.require_running(leader, follower, primary_bn, observer, first_vc, second_vc)
        if third:
            direct.exercise(base, root, t, keys, rpc, bodies, get, head, evidence,
                            Path(batch_file), tenant_flags[0], third, groups if bundle_mode=="1" else None)
        else:
            batches.exercise(base, root, t, groups, keys, rpc, bodies, get, head, evidence, wave)
        sys.exit(0)
    wait(peers)
    if soak and not partition:
        from soak import exercise
        exercise(base, root, t, producer, keys, rpc, bodies, get, head, evidence)
        sys.exit(0)
    if partition:
        evidence['negative'] = trial.reject_invalid_signature()
    tx = submit(0)
    print("submitted", tx)
    secondary = {x.name for x in (root / "vc2/validators").glob("0x*")}
    split = None
    merged = None
    if partition:
        wait(lambda: all(head(i)["number"] >= 2 for i in (1, 2)), seconds=100)
        audit(tx)
    for i in range(660 if partition else 165):
        time.sleep(.5 if partition else 2)
        a, b = snapshot()
        if split is None and a == b and a["number"] >= 3:
            slot = a["slot"]
            duties = {
                int(row["slot"]): row["pubkey"]
                for epoch in {slot // 8, (slot + 2) // 8}
                for row in get(1, "validator/duties/proposer/" + str(epoch))
            }
            if (duties[slot + 1] in secondary) == (duties[slot + 2] in secondary):
                continue
            if partition:
                if not signed_reorg.open_window(t, slot, time.time()):
                    continue
            else:
                audit(tx)
            connect("remove")
            wait(lambda: peers() == 0)
            split = a
            contested = submit(1)
            print("submitted on partition", contested)
        elif (
            split
            and not merged
            and min(a["number"], b["number"]) > split["number"]
            and a["block"] != b["block"]
        ):
            evidence.update(before_partition=split, branches=[a, b])
            if partition:
                evidence["signed_branches"] = [trial.branch(j, 1) for j in (1, 2)]
                if len({x["block"] for x in evidence["signed_branches"]}) != 2:
                    raise RuntimeError("signed transaction missing on competing branches")
            print("split", split, a, b)
            connect()
            merged = [a, b]
        elif merged and a == b and a["number"] > max(x["number"] for x in merged) + 1:
            print("converged", a)
            evidence.update(convergence=a, displaced=[])
            displaced = 0
            for j, x in enumerate(merged, 1):
                canonical = rpc(j, "eth_getBlockByNumber", hex(x["number"]), False)[
                    "hash"
                ]
                print("branch", j, x["block"], canonical)
                if x["block"] != canonical:
                    displaced += 1
                    if partition:
                        evidence["displaced"].append(trial.displaced(j, evidence["signed_branches"][j-1]))
                        continue
                    evidence["displaced"].append(
                        {"node": j, "old": x["block"], "new": canonical}
                    )
                    old = bodies(j, x["block"])
                    if old["dependencyProof"] == "0x":
                        raise RuntimeError("side branch has no proof")
                    if (
                        bytes.fromhex(old["dependencyProof"][2:])
                        != (corpus / "fixtures/v6.proof").read_bytes()
                    ):
                        raise RuntimeError("wrong side proof")
            if displaced == 0:
                raise RuntimeError("no execution reorg")
            audit(contested)
            stop(observer)
            stop(follower)
            time.sleep(8)
            follower = el(2)
            link()
            observer = bn(2)
            wait(lambda: get(2, "node/identity"))
            connect()
            wait(peers)
            print("restarted")
            break
    else:
        raise RuntimeError("no converged reorg")
    for _ in range(120):
        time.sleep(2)
        a, b = snapshot()
        if a == b and a["number"] > evidence["convergence"]["number"]:
            audit(tx)
            audit(contested)
            if partition:
                evidence["restored_side_bodies"] = [
                    trial.displaced(x["node"], evidence["signed_branches"][x["node"]-1])
                    for x in evidence["displaced"]]
                if evidence["restored_side_bodies"] != evidence["displaced"]:
                    raise RuntimeError("displaced history mismatch after restart")
            evidence.update(post_restart=a)
            if partition:
                # Issue both fresh senders in the same construction window.
                wait(lambda: signed_reorg.open_window(t, head(1)["slot"], time.time()))
            second = submit(2)
            if partition:
                submit(3)
            print("submitted second", second)
            start_epoch = a["epoch"]
            break
    else:
        raise RuntimeError("restart failed")
    epochs = {}
    for _ in range(140):
        time.sleep(2)
        a, b = snapshot()
        if a == b and a["epoch"] > start_epoch:
            epochs.setdefault(a["epoch"], a["finalized"])
        if len(epochs) >= 4 and a == b:
            audit(tx)
            result = audit(second)
            if result["slot"] >= 8 * a["epoch"]:
                continue
            if len(set(epochs.values())) < 4:
                raise RuntimeError("stale finality")
            if "Beacon chain re-org" not in "".join(
                (root / f"bn{i}.log").read_text() for i in (1, 2)
            ):
                raise RuntimeError("no CL reorg")
            if not all(
                txid in (root / "el1.log").read_text()
                for txid in (tx, contested, second)
            ):
                raise RuntimeError("missing peer wrapper admission")
            evidence.update(
                finalized_epochs=epochs,
                head=a,
                transactions=[audit(tx), audit(contested), result],
            )
            if partition:
                signed_reorg.check_finality(epochs, max(x["slot"] for x in evidence["transactions"]))
                evidence.update(submissions=trial.submissions,
                                peer_admissions=signed_reorg.admissions((root/"el1.log").read_text(), trial.ids))
            if sessions:
                tls = sockets.parent / "builder" if partition else root / "tls"
                evidence["distinct_client_certificates"] = len({
                    sha(tls / role / "cert.pem") for role in ("client", "client2")
                })
                evidence["prepared"] = {}
                for i, mode in enumerate(sessions.split(","), 1):
                    lines = (root / f"el{i}.log").read_text().splitlines()
                    evidence["prepared"][str(i)] = sum(
                        "prepared P0 sidecar inventory" in line and f"session={mode.upper()}" in line
                        for line in lines
                    )
                if not all(evidence["prepared"].values()) or evidence["distinct_client_certificates"] != 2:
                    raise RuntimeError("missing independently prepared inventories")
                evidence["verified_selections"] = {
                    str(i): [line.split("verified P0 sidecar selection", 1)[1].strip()
                             for line in (root / f"el{i}.log").read_text().splitlines()
                             if "verified P0 sidecar selection" in line]
                    for i in (1, 2)
                }
                if not any(evidence["verified_selections"].values()):
                    raise RuntimeError("no live verification evidence")
            if partition:
                signed_reorg.check_trace(evidence)
            (root / "acceptance.json").write_text(json.dumps(evidence, indent=2) + "\n")
            print("finalized", a)
            break
    else:
        raise RuntimeError("finality failed")
