"""Local control experiment. Delay selected PRE3 replies, preserving every wire byte."""
import argparse
import asyncio
import json
import os
from pathlib import Path
import re
import time


def hold_until(genesis, now, *, expire=False, publication_race=False):
    # The signed producer starts at +650 ms. Selection normally starts
    # at about +2700 ms. Never hold consecutive batches.
    batch, offset = divmod(now - genesis, 4)
    target = 3.20 if expire else 2.85
    if publication_race:
        # Alternate a late in-flight reply with a lost reply after cancellation.
        target = 3.20 if batch % 8 == 3 else 3.60
    if batch >= 0 and batch % 4 == 3 and .65 <= offset < target:
        return int(batch), genesis + 4 * batch + target
    return None


async def frame(reader):
    header = await reader.readexactly(4)
    size = int.from_bytes(header, "big") & 0x7fffffff
    if not 4 <= size <= 64 << 20:
        raise ValueError("invalid frame length")
    return header + await reader.readexactly(size)


async def relay(node, reader, writer, upstream, log, held, expire, publication_race):
    remote, out = await asyncio.open_unix_connection(upstream)
    pending = set()

    async def requests():
        while True:
            data = await frame(reader)
            if data[4:8] == b"PRE3":
                pending.add(data[8:28])
            out.write(data)
            await out.drain()

    async def replies():
        while True:
            data = await frame(remote)
            key = data[8:28]
            if data[4:8] == b"RES3" and key in pending:
                pending.remove(key)
                match = re.search(r"^genesis time (\d+)", log.read_text(), re.M)
                now = time.time()
                delay = hold_until(int(match[1]), now, expire=expire, publication_race=publication_race) if match else None
                if data[28:32] == bytes(4) and delay and delay[0] not in held:
                    batch, target = delay
                    held.add(batch)
                    print(json.dumps(dict(node=node, batch=batch, received=now, target=target)), flush=True)
                    await asyncio.sleep(max(0, target-time.time()))
            writer.write(data)
            await writer.drain()

    tasks = [asyncio.create_task(f()) for f in (requests, replies)]
    try:
        done, _ = await asyncio.wait(tasks, return_when=asyncio.FIRST_COMPLETED)
        for task in done:
            task.result()
    except (ConnectionError, asyncio.IncompleteReadError):
        pass
    finally:
        for task in tasks:
            task.cancel()
        await asyncio.gather(*tasks, return_exceptions=True)
        writer.close()
        out.close()


async def serve(directory, upstream, log, expire=False, publication_race=False):
    os.umask(0o077)
    directory.mkdir()
    servers = []
    batches = {1: set(), 2: set()}
    for i in (1, 2):
        name = f"node{i}.sock"

        async def accept(reader, writer, node=i, path=upstream/name):
            await relay(node, reader, writer, path, log, batches[node], expire, publication_race)

        servers.append(await asyncio.start_unix_server(accept, directory/name))
    await asyncio.gather(*(server.serve_forever() for server in servers))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("directory", "upstream", "log"):
        parser.add_argument(key, type=Path)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--expire", action="store_true", help="hold PRE3 past the soft join budget")
    mode.add_argument("--publication-race", action="store_true", help="alternate soft and hard expiry")
    asyncio.run(serve(**vars(parser.parse_args())))
