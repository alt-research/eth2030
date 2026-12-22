import asyncio
import unittest

from silver_clocks import ClockPair


class FakeClock:
    def __init__(self):
        self.value = asyncio.Event()
        self.stopped = False
        self.stamp = 100

    async def fresh_sample(self, since):
        self.since = since
        try:
            await self.value.wait()
            return (1, 2, 3, self.stamp)
        finally:
            self.stopped = True

    async def calibrate(self, host, options):
        self.transport = (host, options)


class SilverClockTests(unittest.IsolatedAsyncioTestCase):
    async def test_stall_either_transport(self):
        for winner in (0, 1):
            pair = ClockPair(FakeClock)
            pair.clocks[winner].value.set()
            self.assertEqual(await asyncio.wait_for(pair.fresh_sample(100), 1), (1, 2, 3, 100))
            self.assertTrue(all(c.stopped and c.since == 100 for c in pair.clocks))

    async def test_both_stalled_respect_outer_deadline(self):
        pair = ClockPair(FakeClock)
        with self.assertRaises(asyncio.TimeoutError):
            await asyncio.wait_for(pair.fresh_sample(99), .05)
        self.assertTrue(all(c.stopped for c in pair.clocks))

    async def test_stale_response_fails_closed(self):
        pair = ClockPair(FakeClock)
        pair.clocks[0].value.set()
        with self.assertRaises(ValueError):
            await pair.fresh_sample(101)

    async def test_independent_connections_preserve_guest_target(self):
        pair = ClockPair(FakeClock)
        await pair.calibrate("vm", ("-F", "config"))
        for c in pair.clocks:
            self.assertEqual(c.transport, ("vm", ("-S", "none", "-F", "config")))
