#!/usr/bin/env python3
"""Verify EIP-8483 source and materialized bytecode without changing artifacts."""
import hashlib
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DIRECTORY = ROOT / "pkg/core/eips/contracts/eip8483-edba685d"
manifest = json.loads((DIRECTORY / "MANIFEST.json").read_text())
source = (DIRECTORY / "source.md").read_bytes()
if hashlib.sha256(source).hexdigest() != manifest["source_sha256"]:
    raise ValueError("pinned EIP source changed")
blocks = re.findall(rb"```\s*\n(0x[0-9a-fA-F]+)\s*\n```", source)
names = ["validator_runtime.bin", "validator_init.bin", "builder_runtime.bin", "builder_init.bin"]
if len(blocks) != len(names):
    raise ValueError("exactly four official bytecode blocks required")
for name, block in zip(names, blocks):
    expected = bytes.fromhex(block.decode()[2:])
    actual = (DIRECTORY / name).read_bytes()
    if actual != expected:
        raise ValueError(f"bytecode differs from source: {name}")
    if len(actual) != manifest["files"][name]["bytes"]:
        raise ValueError(f"bytecode size differs: {name}")
    if hashlib.sha256(actual).hexdigest() != manifest["files"][name]["sha256"]:
        raise ValueError(f"bytecode hash differs: {name}")
    print(f"{name}: {len(actual)} bytes verified")
