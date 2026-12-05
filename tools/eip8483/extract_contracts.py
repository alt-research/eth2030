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
assert hashlib.sha256(source).hexdigest() == manifest["source_sha256"]
blocks = re.findall(rb"```\s*\n(0x[0-9a-fA-F]+)\s*\n```", source)
names = ["validator_runtime.bin", "validator_init.bin", "builder_runtime.bin", "builder_init.bin"]
assert len(blocks) == len(names), "exactly four official bytecode blocks required"
for name, block in zip(names, blocks):
    expected = bytes.fromhex(block.decode()[2:])
    actual = (DIRECTORY / name).read_bytes()
    assert actual == expected, f"bytecode differs from source: {name}"
    assert len(actual) == manifest["files"][name]["bytes"]
    assert hashlib.sha256(actual).hexdigest() == manifest["files"][name]["sha256"]
    print(f"{name}: {len(actual)} bytes verified")
