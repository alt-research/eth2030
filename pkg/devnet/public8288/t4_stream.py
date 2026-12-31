"""Pins and post-run checks for the prepared-child trial."""
from t4_power import BASE

REVISION = "3a4b1b98a577c79a9b6e11e6426eaae81e68364c"
REGISTRY = "2e1213c2de8a486dd89766a1c5e7dbda3369be9af6deb327df7b114aff4ed09a"
OPTIONS = {
    "serial": BASE,
    "witness": BASE+("PREPARE",),
    "stream": BASE+("PREPARE","EARLY_SUMS"),
}


def trace(log, samples, mode, ahead):
    """Match completed socket jobs and exact cache hits to each root."""
    prepared = []
    hits = []
    completed = [dict() for _ in samples]
    for line in log.splitlines():
        if line.startswith("prepared_child|"):
            _,generation,index,elapsed = line.split("|")
            gen, index, elapsed = int(generation),int(index),int(elapsed)
            if (not 0<=gen<len(samples) or gen!=len(hits) or not 0<=index<16
                    or elapsed<=0 or index in completed[gen]):
                raise ValueError("late, duplicate or invalid prepare event")
            completed[gen][index] = elapsed
        elif line.startswith("early|"):
            _,pid,count = line.split("|")
            if int(pid)<=0 or len(hits)>=len(samples) or not 0<=int(count)<=ahead:
                raise ValueError("invalid ready count")
            hits.append(int(count))
        elif line.startswith("prepared|"):
            _,used,folds = line.split("|")
            prepared.append([int(used),int(folds)])
    expected = [16 if mode!="serial" else 0,16 if mode=="stream" else 0]
    if mode not in OPTIONS or prepared != [expected]*len(samples):
        raise ValueError("missing prepared witness or unexpected sums")
    if len(hits)!=(len(samples) if ahead else 0):
        raise ValueError("missing root handoff")
    for idx,(sample,work) in enumerate(zip(samples,completed)):
        if not ahead:
            if work or "accepted" in sample:
                raise ValueError("unexpected preparation")
            continue
        before, accepted = sample["before_barrier"],sample["accepted"]
        if not (0<=before<=accepted==hits[idx]==len(work)<=ahead):
            raise ValueError("unmatched handoff")
    return dict(used=prepared,hits=hits,preparation_us=[sum(w.values()) for w in completed],
                before_barrier=[s.get("before_barrier",0) for s in samples])
