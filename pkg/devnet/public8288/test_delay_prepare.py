import asyncio
import unittest

from delay_prepare import frame, hold_until


class DelayTests(unittest.IsolatedAsyncioTestCase):
    def test_schedule(self):
        self.assertIsNone(hold_until(100, 99))
        self.assertIsNone(hold_until(100, 109))
        self.assertEqual(hold_until(100, 113), (3, 114.85))
        self.assertIsNone(hold_until(100, 114.86))
        self.assertIsNone(hold_until(100, 117))

    def test_expired_reply(self):
        self.assertEqual(hold_until(100, 115, expire=True), (3, 115.2))
        self.assertIsNone(hold_until(100, 115.201, expire=True))
        self.assertIsNone(hold_until(100, 118, expire=True))

    def test_publication_race(self):
        self.assertEqual(hold_until(100, 115, publication_race=True), (3, 115.2))
        self.assertEqual(hold_until(100, 131.5, publication_race=True), (7, 131.6))
        self.assertIsNone(hold_until(100, 131.61, publication_race=True))
        self.assertIsNone(hold_until(100, 133, publication_race=True))

    async def test_more_flag_preserved(self):
        stream = asyncio.StreamReader()
        data = bytes.fromhex("80000004") + b"UPL3"
        stream.feed_data(data)
        self.assertEqual(await frame(stream), data)
