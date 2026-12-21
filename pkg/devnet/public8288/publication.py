"""Bind timed P1 Builder results to local Lighthouse proposal and envelope logs."""
import re
from datetime import datetime, timezone


def check_publication(blocks, beacons, engines):
    allowed = {r["slot"]: r for r in blocks}
    if list(allowed) != list(range(1, len(blocks)+1)):
        raise ValueError("nonconsecutive proof-bearing slots")
    if len(beacons) != 2 or len(engines) != 2:
        raise ValueError("missing peer")
    samples = {}
    for i, (bn, el) in enumerate(zip(beacons, engines), 1):
        if any("P1 optional proof unavailable" in line and "deadline exceeded" in line for line in el):
            raise ValueError("optional proof deadline missed")
        if any("P1 optional proof unavailable" in line or "fallback=true" in line for line in el):
            raise ValueError("optional proof fallback")
        if any("Block was broadcast too late" in line or "Block broadcast was delayed" in line
               for line in bn):
            raise ValueError("Lighthouse reported delayed publication")
        envelopes = set()
        for line in bn:
            if "Execution payload envelope imported" in line:
                m = re.search(r"block_root: (0x[0-9a-f]{64}), slot: (\d+)", line)
                if m:
                    envelopes.add((int(m[2]), m[1]))
        for line in bn:
            if "Valid block from HTTP API" not in line:
                continue
            m = re.search(r"block_delay: ([0-9.]+)(ns|µs|ms|s), root: (0x[0-9a-f]{64}), .*?slot: (\d+)", line)
            if not m:
                raise ValueError("missing block delay")
            slot = int(m[4])
            if slot not in allowed:
                continue
            if slot in samples or allowed[slot]["producer"] != i or (slot, m[3]) not in envelopes:
                raise ValueError("ambiguous local proposal or missing envelope")
            delay = float(m[1])*dict(ns=.000001, µs=.001, ms=1, s=1000)[m[2]]
            if delay >= 500:
                raise ValueError("late local proposal")
            samples[slot] = round(delay, 6)
    if samples.keys() != allowed.keys():
        raise ValueError("missing local proposal")
    return samples


def peer_publication(blocks, beacons, genesis):
    """Use the other BN's UTC gossip logs, independently of local API latency."""
    roots, received, imported = {}, {}, {}
    for node, lines in enumerate(beacons, 1):
        for line in lines:
            if "Valid block from HTTP API" in line:
                m = re.search(r"root: (0x[0-9a-f]{64}), .*?slot: (\d+)", line)
                if m:
                    roots[node, int(m[2])] = m[1]
            elif "New block received" in line:
                m = re.search(r"slot: (\d+), root: (0x[0-9a-f]{64})", line)
                if m:
                    received.setdefault((node, int(m[1]), m[2]), line)
            elif "Execution payload envelope imported" in line and "envelope_source: gossip" in line:
                m = re.search(r"block_root: (0x[0-9a-f]{64}), slot: (\d+)", line)
                if m:
                    imported.setdefault((node, int(m[2]), m[1]), line)
    samples = {}
    for block in blocks:
        slot, producer = block["slot"], block["producer"]
        root = roots.get((producer, slot))
        key = (3-producer, slot, root)
        if key not in received or key not in imported:
            raise ValueError("missing matching gossip block or envelope")
        start = datetime.fromtimestamp(genesis+4*slot, timezone.utc)

        def delay(line):
            # The harness sets TZ=UTC. Logs omit the year.
            text = " ".join(line.split()[:3])
            stamp = datetime.strptime(f"{start.year} {text}", "%Y %b %d %H:%M:%S.%f").replace(tzinfo=timezone.utc)
            if start.month == 12 and stamp.month == 1:
                stamp = stamp.replace(year=start.year+1)
            return round((stamp-start).total_seconds()*1000)

        arrival, envelope = delay(received[key]), delay(imported[key])
        if not 0 <= arrival <= envelope < 4000:
            raise ValueError("gossip arrival or import outside slot")
        samples[slot] = dict(beacon_root=root, peer_block_ms=arrival, peer_envelope_import_ms=envelope)
    return samples
