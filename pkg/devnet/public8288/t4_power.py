"""Read-only T4 sampling and bounded lane placement for private LPW1 trials."""
import ctypes as c
from statistics import median

REVISION = "0e3c084ac9aa133040017df3f8bb7313d3b22072"
REGISTRY = "0d0830e0c8e6700a435e6640163892337ff6a0b4b12795efec27529ef88900a2"
BASE = ("PLAN","BULK","CHILD_LOOP","CARRY")
OPTIONS = {
    "reference": BASE,
    "aligned": BASE+("GROUPS",),
    "opening": BASE+("TRIM",),
    "small": BASE+("SMALL",),
    "medium": BASE+("MEDIUM",),
    "tuned": BASE+("GROUPS","TRIM","MEDIUM"),
    "tight": BASE+("GROUPS","TRIM","SMALL"),
    "paired": BASE+("GROUPS","TRIM"),
}
FIELDS = (("mw",0), ("busy",1), ("mhz",5))


def check(status):
    if status:
        raise RuntimeError(f"NVML status {status}")


class Samples:
    """Drain timestamped driver buffers between requests, never set device controls."""
    def __init__(self):
        self.lib = c.CDLL("libnvidia-ml.so.1")
        check(self.lib.nvmlInit_v2())
        self.devices = []
        try:
            for i in range(4):
                device = c.c_void_p()
                check(self.lib.nvmlDeviceGetHandleByIndex_v2(i, c.byref(device)))
                cap = c.c_uint()
                check(self.lib.nvmlDeviceGetPowerManagementLimit(device, c.byref(cap)))
                if cap.value != 70000:
                    raise ValueError("expected four 70 W T4s")
                self.devices.append(device)
        except BaseException:
            self.close()
            raise

    def close(self):
        check(self.lib.nvmlShutdown())

    def read(self, start, end):
        result = []
        for device in self.devices:
            card = {}
            for name, kind in FIELDS:
                # nvmlSample_t holds a u64 timestamp and an eight-byte union.
                samples = ((c.c_uint64*2)*256)()
                count, typ = c.c_uint(256), c.c_int()
                status = self.lib.nvmlDeviceGetSamples(device,kind,c.c_uint64(start-1),
                                                       c.byref(typ),c.byref(count),samples)
                if status == 6 and name == "mhz":
                    card[name] = []
                    continue
                check(status)
                if typ.value != 1 or count.value > 256:
                    raise ValueError("expected unsigned GPU samples")
                card[name] = [[ts,v & 0xffffffff] for ts,v in samples[:count.value] if start <= ts < end]
            result.append(card)
        return result


def profile(sample):
    start, mid, end = sample["window_us"]
    if not start < mid < end or len(sample["cards"]) != 4 or any(
            abs((b-a)/1e6-sample[key]) > .01
            for a,b,key in ((start,mid,"leaf_s"),(mid,end,"root_s"))):
        raise ValueError("inconsistent wall and monotonic clocks")
    stages = {}
    for label, low, high in (("leaf",start,mid), ("root",mid,end)):
        summaries = []
        for card in sample["cards"]:
            row = {}
            for field,_ in FIELDS:
                series = card[field]
                if any(not start <= ts < end or type(v) is not int or v < 0
                       or (field == "busy" and v > 100) for ts,v in series) or any(
                        a[0] >= b[0] for a,b in zip(series,series[1:])):
                    raise ValueError("bad device sample")
                values = [v for ts,v in series if low <= ts < high]
                if not values and field != "mhz":
                    raise ValueError("incomplete sampling")
                row[field] = sum(values)/len(values) if values else None
                row[field+"_n"] = len(values)
            summaries.append(row)
        stages[label] = summaries
    return stages


def delays(strategy, offset, previous):
    if strategy == "fixed":
        return [offset]*4
    if strategy != "balance":
        raise ValueError("unknown placement")
    if previous is None:
        return [offset]*4
    # Start sooner on cards that had a late final leaf. If power is
    # already high during the leaf phase, avoid collapsing the gap.
    phase = profile(previous)["leaf"]
    ends = [max(x["start_ns"]+x["elapsed_ns"] for x in previous["leaves"] if x["gpu"] == d)
            for d in range(4)]
    center = median(ends)
    return [max(200 if phase[d]["mw"] >= 63000 else 120,
                min(360,round(offset - 0.6*(ends[d]-center)/1e6))) for d in range(4)]
