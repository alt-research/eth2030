"""Pinned settings for the private VM indexing and sparse GPU trial."""
import t4_split
import t4_power
import t4_stream

REVISION = "3405ef7b2e6721a38abe9510b89bc67bfdf7d9cc"
REGISTRY = "f1a3f29f535fc707cc8db04220b84b7a9124f1a6941ad88f06dd0af39cc590fa"
SERVICE_OPTIONS = {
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
OPTIONS = {**SERVICE_OPTIONS, **t4_split.OPTIONS, **t4_power.OPTIONS, **t4_stream.OPTIONS}


def configure(env, mode):
    for key in (*OPTIONS["all"], "ROOT_ONLY", "GKR_LINK", "CARRY", "FIVE", "ROWS", "SMALL", "MEDIUM", "GROUPS", "TRIM", "PREPARE", "EARLY_SUMS"):
        env.pop("T4_"+key, None)
    if mode:
        env.update({"T4_"+key: "1" for key in OPTIONS[mode]})
        for flag, bits in (("T4_SMALL","14"),("T4_MEDIUM","16")):
            if env.pop(flag,None):
                env["T4_ROWS"] = bits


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


GUARD_REVISION = "ae513928c0100470ae55cd9deecfbeb958a38ff8"
GUARD_REGISTRY = "f7db71be31d960896a1c30ff40d351e650da28ea8f465c9b6bdd423deb11879d"


def fallback_log(lines):
    """Return only worker labels for the single failed six-way split in this replay."""
    reasons = {"foreign","linked","conflict","unwritten","coverage","token","held","fault","halt","complete"}
    walks = {}
    roots, retries = 0, []
    for line in lines:
        if line.startswith("lane|") and line.endswith("|other"):
            roots += 1
        if line.startswith("child_walk|"):
            _, index, reason = line.split("|")
            if roots != 1 or reason not in reasons or int(index) in walks or int(index) not in range(6):
                raise ValueError("invalid walk")
            walks[int(index)] = reason
        if line.startswith("segments|"):
            retries.append((roots,line.split("|")[2:]))
    if roots != 4 or len(walks) != 6 or retries != [(1,["6","0"])]:
        raise ValueError("expected exactly one guarded serial retry")
    return [walks[i] for i in range(6)]
