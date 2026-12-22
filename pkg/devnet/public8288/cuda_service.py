"""Dedicated remote Revision 3 deployment for signed devnets only."""
from pathlib import Path

REVISION = "9bcb4e2ccca202f56a4d10dac9a9a9447d6fd865"
# Hardware-specific capture bundles. A source checkout and local hashes
# are checked independently of the service's guest and worker registry.
AGGREGATE_SPEED = "020d0412c51e32bd374d0659f29e8b89d0728979"
HASHES = {
    "leanvm-profiles": "28c649814dbcc518138eb25f3ede438f0af4a01100fdddaa15e8d6f2f656c8a8",
    "leanvm-sidecar": "de968110313623fb65734b74c51025480cfaed2d13732658f6edec96c7bfcf32",
    "profile-prover": "5a90e13a5c3e5d7a83f76698595d64510dff0c3be995ef06bf7f3839a350d0eb",
    "cuda-qualified.json": "e6c1949012f1b6e53a8c6d34dcb640e237d10891437d644d7afe6ce24c3294a1",
}


# The CUDA worker, sidecar and qualification manifest are identical.
# The cluster harness for P13 cannot replace the P0 v6 statement.
SPEED_HASHES = {
    **HASHES,
    "leanvm-profiles": "0f00ac8c017aa7067dd1cd217291a4e9d1855c1999c5963ebbd1a6a4a6a8708c",
}
BUNDLES = {REVISION: HASHES, AGGREGATE_SPEED: SPEED_HASHES}


# Explicit experimental Linux bundle. The coordinator source and P0 guest
# stay pinned independently of the worker implementation.
POLICY_WORKER = "2554692b7a5804e6b3c32a7a69dcd0b0398972b9"
POLICY_HASHES = {
    **SPEED_HASHES,
    "profile-prover": "edc4a88246de30a3dc335377ec39dacae5085d8adc040468d08acb4449290d8d",
    "cuda-qualified.json": "8d621dbaaa4f104b6a14d3992f957b3476e9d2e41a2768cda491a49305934dd4",
    "leanvm-sidecar": "5181e9ada34d53e9addc88e5cde39f9826b1fe48a4bc84ae0567d41b823e6a75",
}


# RC3 uses the separately replayed T4 worker with the same v6 guest.
T4_WORKER = "dc7d0f0c0d5c1984dafefcc6d301f204c855c349"
T4_HASHES = {
    "leanvm-profiles": "22e0be89880802be2f3cea09c198e264517125308ae5deab4e7bb4ec3fd569f9",
    "leanvm-sidecar": "16034147da5fac5c02071d041b82a442e967894c7a31ca9ebcaa135a5d350b87",
    "profile-prover": "8bf5d921164b5fa12de0d572d848698b8424b7b2fbc721e643d0b3127350d06f",
    "cuda-qualified.json": "87de1414fc741c6c483f7805fb3e8884e71669a723dd6285fd3c0507753ab62f"
}
WORKER_BUNDLES = {POLICY_WORKER: POLICY_HASHES, T4_WORKER: T4_HASHES}


def bundle_hashes(service, worker=None):
    if worker is None:
        return BUNDLES[service]
    if service != AGGREGATE_SPEED or not isinstance(worker, str) or worker not in WORKER_BUNDLES:
        raise ValueError("unknown experimental CUDA worker")
    return WORKER_BUNDLES[worker]


def service_revision(value, cuda):
    if value is None:
        return REVISION
    if not cuda or value not in BUNDLES:
        raise ValueError("unknown Revision 3 CUDA deployment")
    return value


def bundle_files(path, batches):
    if not path or batches < 2:
        raise ValueError("CUDA requires a bundle and the signed two-relay workload")
    return [Path(path) / name for name in HASHES]


def local_workers(threads, cuda, soak, partition):
    # Limit host worker pools separately from remote CPU affinity.
    if threads is None:
        return {}
    if not cuda or soak < 2 or partition or threads not in ("1", "2", "3", "4"):
        raise ValueError("local worker limits require a signed CUDA soak and 1..4 threads")
    return dict(RAYON_NUM_THREADS=threads, TOKIO_WORKER_THREADS=threads, GOMAXPROCS=threads)


def validate_sessions(sessions, control):
    if control is None or control == "paired":
        if sessions not in (["liv3", "pip3"], ["pip3", "liv3"]):
            raise ValueError("CUDA requires both session modes")
    elif control not in ("liv3", "pip3") or sessions != [control, control]:
        raise ValueError("inconsistent isolated session control")


def validate_capture(meta):
    backend = meta.get("backend", "metal")
    if "cuda_worker" in meta and (backend != "cuda" or meta["cuda_worker"] is None):
        raise ValueError("wrong worker or backend")
    if backend == "metal":
        if meta["service"] != Path(__file__).with_name("silver-service.txt").read_text().strip():
            raise ValueError("wrong Silver service")
        return
    if backend != "cuda" or meta["service"] not in BUNDLES:
        raise ValueError("unknown backend or CUDA service")
    validate_sessions(meta["sessions"], meta.get("session_control"))
    if any(meta["sha256"].get(k) != v for k, v in bundle_hashes(meta["service"], meta.get("cuda_worker")).items()):
        raise ValueError("wrong deployed CUDA bundle")


def reduced_tenants(value, paired):
    if value is None:
        return []
    if not paired or value not in ("1", "2", "1,2"):
        raise ValueError("S3_PAIR_LOW_CAPACITY requires paired EL indices")
    return [int(item) for item in value.split(",")]


def genesis_lead(value, cuda, soak, partition):
    """Allow key generation and VC unlock before the first scheduled batch."""
    if value is None:
        return 40
    if not cuda or soak < 2 or partition or not value.isascii() or not value.isdecimal():
        raise ValueError("custom genesis lead requires an isolated CUDA soak")
    seconds = int(value)
    if not 40 <= seconds <= 300:
        raise ValueError("genesis lead outside 40..300 seconds")
    return seconds


def split_cpus(value, allowed, *, paired, mixed):
    """Reserve CL CPUs inside a dedicated Linux replay's inherited mask."""
    if value is None:
        return None
    fields = value.split(",")
    if (not paired or not mixed or not allowed
            or not all(k.isascii() and k.isdecimal() for k in fields)):
        raise ValueError("CL CPU list requires a paired mixed Linux replay")
    cl = set(map(int, fields))
    if len(cl) != len(fields) or not cl < set(allowed):
        raise ValueError("expected distinct CL CPUs and a nonempty execution complement")
    return dict(consensus=sorted(cl), execution=sorted(set(allowed)-cl))
