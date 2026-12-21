"""Bracket host realtime reads for independent Public8288 publication diagnostics.

Run on the BN host. A slow sample widens the offset interval rather than
inventing a jump. Nothing here changes slot time or the publication verdict.
"""
import json
import time


def offset_bounds(sample):
    before, realtime, after = sample
    if before > after:
        raise ValueError("reversed monotonic interval")
    return realtime-after, realtime-before


def step_bounds(previous, current):
    if current[0] < previous[2]:
        raise ValueError("non-monotonic clock samples")
    low, high = offset_bounds(previous)
    new_low, new_high = offset_bounds(current)
    return new_low-high, new_high-low


def trace(seconds):
    end = time.monotonic()+seconds
    prior = None
    deadline = 0
    while True:
        sample = (time.monotonic_ns(), time.time_ns(), time.monotonic_ns())
        lower, upper = step_bounds(prior, sample) if prior else (0, 0)
        gap = sample[0]-prior[2] if prior else 0
        done = time.monotonic() >= end
        if (sample[0] >= deadline or done or lower >= 5_000_000 or upper <= -5_000_000
                or gap >= 50_000_000 or sample[2]-sample[0] >= 5_000_000):
            print(json.dumps(dict(previous=prior, current=sample, gap_ns=gap,
                                  step_ns=[lower, upper])), flush=True)
            deadline = sample[0]+10_000_000_000
        if done:
            break
        prior = sample
        time.sleep(.01)


if __name__ == "__main__":
    import argparse
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("seconds", type=int)
    args = parser.parse_args()
    if args.seconds <= 0:
        parser.error("expected positive duration")
    trace(args.seconds)
