"""Bindings and evidence for the isolated four-card v6 experiment."""
import secrets

REVISION = "96875983a90abce0be40f95ac3665125a0cf61fd"
REGISTRY = "7cff4d46eb63272487f834da7350dc5659aa4dd6f45ea78bfa971c909fcc839b"
OPTIONS = {
    "five": ("FIVE",),
    "carry": ("PLAN", "BULK", "CHILD_LOOP", "CARRY"),
    "combo": ("PLAN", "BULK", "CHILD_LOOP", "CARRY", "FIVE"),
    "narrow": ("PLAN", "BULK", "FIVE"),
}


def configure(env, device, links, mode):
    env["T4_ROOT_ONLY"] = "1"
    if device < 2:
        env["LEANVM_GPU_GKR_PEER"] = env.pop("LEANVM_GPU_PCS_PEER")
    if device == 3:
        env["T4_GKR_LINK"] = links[1][0] if mode == "duplex" else secrets.token_hex(16)


def counters(mode, reports, parse):
    pcs = [s for s in reports if s.startswith("CUDA peer PCS ")]
    gkr = [s for s in reports if s.startswith("CUDA peer GKR ")]
    if len(reports) != 5 or len(gkr) != 3 or len(pcs) != 2:
        raise ValueError("incomplete split helper telemetry")
    opened = parse("PCS", pcs, 2, True)
    if mode == "missing":
        if any(s != "CUDA peer GKR sums consumed=0 dual=0 waited=0 recovered=0 blocks=0" for s in gkr):
            raise ValueError("unexpected helper activity")
        return opened, None
    if mode != "duplex":
        raise ValueError("unknown experiment")
    return opened, parse("GKR", gkr, 3)
