"""Optional dual SSH clock sampling for the pinned Silver CUDA lab bridge."""
import argparse
import asyncio
import os
from pathlib import Path


class ClockPair:
    """Race fresh samples of one host. Never race or replay a prover request."""

    def __init__(self, factory):
        self.clocks = (factory(), factory())

    async def fresh_sample(self, since):
        readers = [asyncio.create_task(c.fresh_sample(since)) for c in self.clocks]
        try:
            done, _ = await asyncio.wait(readers, return_when=asyncio.FIRST_COMPLETED)
            sample = max((task.result() for task in done), key=lambda row: row[3])
            if sample[3] < since:
                raise ValueError("stale clock sample")
            return sample
        finally:
            for task in readers:
                task.cancel()
            await asyncio.gather(*readers, return_exceptions=True)

    async def calibrate(self, host, options=()):
        # Force distinct transports even with a user-wide SSH ControlMaster.
        await asyncio.gather(*(c.calibrate(host, ("-S", "none", *options)) for c in self.clocks))


async def serve(args):
    # Use the operator's pinned gpu/silver checkout. The bridge still owns
    # all RTT checks, clock projection, request deadlines and CUDA traffic.
    from cuda_bridge import Bridge, Clock

    relay, guest = ClockPair(Clock), ClockPair(Clock)
    bridge = Bridge(args.upstream, args.fixture.read_bytes(), guest)
    bridge.clock = relay
    config, vm = args.client_clock
    tasks = [asyncio.create_task(relay.calibrate(args.host)),
             asyncio.create_task(guest.calibrate(vm, ("-F", config)))]
    try:
        for _ in range(100):
            if all(c.sample for c in (*relay.clocks, *guest.clocks)):
                break
            await asyncio.sleep(.1)
        else:
            raise RuntimeError("incomplete dual clock calibration")
        server = await asyncio.start_unix_server(bridge.forward, path=args.listen)
        async with server:
            await asyncio.gather(*tasks, server.serve_forever())
    finally:
        for task in tasks:
            task.cancel()
        await asyncio.gather(*tasks, return_exceptions=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("listen")
    parser.add_argument("upstream")
    parser.add_argument("host")
    parser.add_argument("fixture", type=Path)
    parser.add_argument("--client-clock", nargs=2, required=True, metavar=("SSH_CONFIG", "VM"))
    os.umask(0o077)
    asyncio.run(serve(parser.parse_args()))
