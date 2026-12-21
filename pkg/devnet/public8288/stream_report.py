"""Peer-observed waits for live, independently verified Mode 1 blocks."""
import math


def measure(genesis, submissions, blocks):
    """Each input block must include its matched gossip import delay."""
    pending = {}
    for row in submissions:
        sent = row["sent"]
        if not math.isfinite(sent) or sent < genesis or not row["tx"]:
            raise ValueError("expected a live submission")
        for tx in row["tx"]:
            if tx in pending:
                raise ValueError("duplicate submission")
            pending[tx] = sent
    waits, samples = [], []
    previous, consecutive, longest = 0, 0, 0
    for b in blocks:
        slot, delay = b["slot"], b["peer_envelope_import_ms"]
        if slot <= previous or not 0 <= delay < 4000 or not b["transactions"]:
            raise ValueError("missing or unordered peer arrival")
        values = []
        for tx in b["transactions"]:
            if tx not in pending:
                raise ValueError("repeated or unknown inclusion")
            wait = 1000*(genesis + 4*slot - pending.pop(tx)) + delay
            if wait < 0:
                raise ValueError("negative wait")
            values.append(wait)
        waits.extend(values)
        # Count adjacent payloads of at least eight full Mode 1 origins.
        if slot != previous + 1:
            consecutive = 0
        consecutive = consecutive + 1 if len(values) >= 128 else 0
        longest, previous = max(longest, consecutive), slot
        samples.append(dict(slot=slot, count=len(values), max_wait_ms=round(max(values), 3)))
    if pending or not waits:
        raise ValueError("incomplete live coverage")
    return dict(transactions=len(waits), over_12s=sum(x > 12000 for x in waits),
                p95_ms=round(sorted(waits)[math.ceil(.95*len(waits))-1], 3),
                max_ms=round(max(waits), 3), longest_consecutive_128=longest, slots=samples)
