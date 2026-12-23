"""Pinned settings for the private VM indexing and sparse GPU trial."""
REVISION = "3405ef7b2e6721a38abe9510b89bc67bfdf7d9cc"
REGISTRY = "f1a3f29f535fc707cc8db04220b84b7a9124f1a6941ad88f06dd0af39cc590fa"
OPTIONS = {
    "control": (),
    "plan": ("PLAN",),
    "bulk": ("BULK",),
    "short": ("CHILD_LOOP",),
    "sparse": ("SPARSE",),
    "host": ("PLAN", "BULK"),
    "recursive": ("PLAN", "BULK", "CHILD_LOOP"),
    "both": ("PLAN", "BULK", "SPARSE"),
    "all": ("PLAN", "BULK", "CHILD_LOOP", "SPARSE"),
}


def configure(env, mode):
    for key in OPTIONS["all"]:
        env.pop("T4_"+key, None)
    if mode:
        env.update({"T4_"+key: "1" for key in OPTIONS[mode]})


def events(mode, logs, cards):
    results = []
    if len(logs) != len(cards) or len(cards) != 4:
        raise ValueError("missing workers")
    for log, card in zip(logs, cards):
        builds, uses, indices, merged, retries = 0, 0, set(), 0, 0
        for line in log.splitlines():
            if line.startswith("index|"):
                _, pid, built, size, hints = line.split("|")
                if built not in ("0", "1") or min(int(pid),int(size),int(hints)) <= 0:
                    raise ValueError("invalid index event")
                builds += int(built)
                uses += 1
                indices.add((pid,size,hints))
            elif line.startswith("segments|"):
                _, pid, count, success = line.split("|")
                if success not in ("0","1") or not 2 <= int(count) <= 6:
                    raise ValueError("invalid child loop")
                merged += int(success)
                retries += 1-int(success)
        expected = int("PLAN" in OPTIONS[mode])
        if len(indices) != expected:
            raise ValueError("index accounting mismatch")
        results.append(dict(builds=builds, uses=uses, merged=merged, retries=retries))
    stats = dict(mode=mode, cards=results)
    validate(stats, cards)
    return stats


def validate(stats, cards):
    if (not isinstance(stats, dict) or stats.get("mode") not in OPTIONS or
            len(stats.get("cards", [])) != 4 or len(cards) != 4):
        raise ValueError("missing work statistics")
    flags = OPTIONS[stats["mode"]]
    for event, card in zip(stats["cards"], cards):
        if (set(event) != {"builds", "uses", "merged", "retries"} or
                any(type(x) is not int or x < 0 for x in event.values())):
            raise ValueError("invalid work statistics")
        attempts = event["merged"]+event["retries"]
        if attempts > card["root"] or (attempts and "CHILD_LOOP" not in flags):
            raise ValueError("unexpected short loop")
        expected = int("PLAN" in flags)
        if event["builds"] != expected or event["uses"] != expected*(card["leaf"]+card["root"]+event["retries"]):
            raise ValueError("index accounting mismatch")
