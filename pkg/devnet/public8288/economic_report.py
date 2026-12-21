"""Check the entire finalized slot interval, including intentional empty payloads."""


def rows(lines, tag):
    return [dict(pair.split("=", 1) for pair in line.split() if "=" in pair)
            for line in lines if tag in line]


def operation(calls, b, submitted):
    """Distinguish proof-only work from an exact verified input reuse."""
    if len(calls) != 1:
        raise ValueError("ambiguous aggregation trace")
    call = calls[0]
    if call["small_cpu"] != "false" or int(call["uploaded"]) != 0:
        raise ValueError("unexpected provider or upload")
    if call["ops"] == "AGG3" and int(call["trees"]) > 0:
        return "aggregate"
    if (call["ops"] == '""' and int(call["trees"]) == 0 and
            any(set(r["tx"]) == set(b["transactions"]) and r.get("leaf") == b["proof_sha256"]
                for r in submitted)):
        return "verified_leaf"
    raise ValueError("unbound proof reuse")


def schedule(setup, heights, blocks, logs):
    # Trace every parent and both Engine imports. A slot without a proof still
    # has to contain a timely published payload and matching gossip import.
    by_slot = {b["slot"]: b for b in blocks}
    if len(by_slot) != len(blocks) or not blocks or len(heights) != max(by_slot):
        raise ValueError("incomplete finalized interval")
    parent = setup["genesis"]
    produced, accepted, economics, plans = [], [], [], []
    for log in logs:
        produced.append(rows(log, "engine_forkchoiceUpdated: built payload"))
        accepted.append({x["blockHash"] for x in rows(log, "engine_newPayload: accepted")})
        economics.append(rows(log, "P2 verified economics"))
        plans.append(rows(log, "P2 economic selection"))
    interval = []
    for i, h in enumerate(heights, 1):
        if h["slot"] != i or h["height"] != i or h["parent"] != parent:
            raise ValueError("missing slot or broken parent")
        parent = h["block"]
        owners = {j for j, node in enumerate(produced) for x in node
                  if x["blockHash"] == parent and int(x["blockNumber"]) == i
                  and int(x["txCount"]) == h["count"]}
        if len(owners) != 1 or len(accepted) != 2 or not all(parent in node for node in accepted):
            raise ValueError("missing producer or import")
        j = owners.pop()
        b = by_slot.get(i)
        if b is None:
            if h["count"] != 0:
                raise ValueError("unaccounted transactions")
            b = dict(h, producer=j+1)
        elif (b["block"], b["height"], b["signatures"], b["producer"]) != (parent, i, h["count"], j+1):
            raise ValueError("wrong proof block")
        if setup.get("economic"):
            options = [x for x in plans[j] if int(x["timestamp"]) == setup["genesis_time"] + 4*i]
            if not options:
                raise ValueError("missing plan")
            plan = {k: int(v) for k, v in options[-1].items() if k in (
                "pool", "origins", "claims", "covered", "units", "estimated_saved",
                "remaining_us", "budget_us", "planning_us")}
            plan["aged"] = options[-1]["aged"] == "true"
            split = options[-1].get("gas_split") == "true"
            if split:
                if (not setup.get("paired") or plan["origins"] != 2 or plan["units"] != 2
                        or plan["aged"] or plan["estimated_saved"] < -5646
                        or not 0 < h["count"] == plan["claims"] < plan["pool"]):
                    raise ValueError("invalid forced split")
                plan["gas_split"] = True
            early = int(options[-1].get("early_origins", "0"))
            if early:
                if (not setup.get("paired") or not 2 <= early <= plan["origins"]
                        or plan["units"] != 2 or early > h["count"]):
                    raise ValueError("invalid reduced-capacity selection")
                plan["early_origins"] = early
            if not (0 <= plan["covered"] <= plan["claims"] <= plan["pool"] <= 1024):
                raise ValueError("invalid plan coverage")
            if h["count"]:
                results = [r for r in economics[j] if r["proof_sha256"] == b["sha256"]]
                if (len(results) != 1 or int(results[0]["saved_bytes"]) != b["saved"]
                        or int(results[0]["claims"]) != b["signatures"]
                        or int(results[0]["proof_bytes"]) != b["size"]):
                    raise ValueError("missing economic measurement")
                if (plan["claims"] < h["count"] or not 1 <= plan["units"] <= 5
                        or plan["budget_us"] > plan["remaining_us"]
                        or plan["estimated_saved"] <= 0 and not plan["aged"] and not early and not split):
                    raise ValueError("invalid economic selection")
            elif plan["origins"]:
                raise ValueError("selected origins missing from payload")
            b["plan"] = plan
        interval.append(b)
    return interval
