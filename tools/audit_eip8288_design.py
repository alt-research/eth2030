#!/usr/bin/env python3
"""Check the pinned design's mechanical coverage, never runtime conformance."""

import argparse
import hashlib
import json
from pathlib import Path
import re


def sections(lines):
    headings = []
    fenced = False
    for number, line in enumerate(lines, 1):
        if line.startswith("```"):
            fenced = not fenced
        if not fenced and re.match(r"^#{2,6} ", line):
            headings.append((number, line.lstrip("# ").strip()))
    return [
        (title, start, headings[i + 1][0] - 1 if i + 1 < len(headings) else len(lines))
        for i, (start, title) in enumerate(headings)
    ]


def audit(folder, repo):
    def read(name):
        return json.loads((folder / name).read_text(encoding="utf-8"))

    source = read("sources.json")
    raw = (folder / "eip-8288.snapshot.md").read_bytes()
    if hashlib.sha256(raw).hexdigest() != source["snapshot_sha256"]:
        raise ValueError("Pinned source checksum differs")
    for eip in ("7805", "8141"):
        companion = (folder / f"eip-{eip}.related.snapshot.md").read_bytes()
        if hashlib.sha256(companion).hexdigest() != source[f"related_{eip}_sha256"]:
            raise ValueError("Pinned companion source checksum differs: " + eip)
    lines = raw.decode("utf-8").splitlines()
    if len(lines) != source["snapshot_lines"]:
        raise ValueError("Pinned source line count differs")
    actual_sections = sections(lines)
    requirements = read("requirements.json")
    ids = {r["id"] for r in requirements}
    if len(ids) != len(requirements):
        raise ValueError("Duplicate requirement ID")
    by_id = {r["id"]: r for r in requirements}
    design = (folder / "DESIGN.zh-CN.md").read_text(encoding="utf-8")
    matrix = (folder / "REQUIREMENTS.zh-CN.md").read_text(encoding="utf-8")
    anchors = set(re.findall(r'<a id="(d\d+)"', design))
    for r in requirements:
        if r["design"].lower() not in anchors or r["id"] not in matrix:
            raise ValueError("Unlinked requirement: " + r["id"])
        if not r["requirement"].strip() or not r["acceptance"].strip():
            raise ValueError("Missing requirement or acceptance: " + r["id"])
        if r["implementation_status"] not in (
            "not_qualified_for_public_profile", "not_a_runtime_completion_claim"
        ):
            raise ValueError("Design cannot claim runtime qualification")
        if (r["source_section"], *r["source_lines"]) not in actual_sections:
            raise ValueError("Requirement points at a different source section")
    coverage = read("source-coverage.json")
    next_line = 1
    mapped_sections = []
    for span in coverage:
        if span["start"] != next_line or span["end"] < span["start"]:
            raise ValueError("Source coverage has a gap, overlap or reversed range")
        next_line = span["end"] + 1
        if not span["requirements"] or not set(span["requirements"]) <= ids:
            raise ValueError("Coverage references missing requirements")
        if span["section"] != "metadata":
            mapped_sections.append((span["section"], span["start"], span["end"]))
            expected = {r["id"] for r in requirements if r["source_section"] == span["section"]}
            if set(span["requirements"]) != expected:
                raise ValueError("Incomplete source-section requirement mapping")
            if any(by_id[i]["source_lines"] != [span["start"], span["end"]] for i in expected):
                raise ValueError("Source span and requirement range differ")
    if next_line != len(lines) + 1 or mapped_sections != actual_sections:
        raise ValueError("Source tail or headings are not covered")
    constant_section = next(s for s in actual_sections if s[0] == "Constants")
    constants = []
    for number in range(constant_section[1], constant_section[2] + 1):
        if lines[number - 1].startswith("| `"):
            fields = [s.strip() for s in lines[number - 1].strip("|").split("|")]
            constants.append({"name": fields[0].strip("`"), "value": fields[1], "line": number})
    if constants != read("constants.json"):
        raise ValueError("Constants differ from pinned source")
    scenario_rows = re.findall(r"^\| TC(\d{2}) ", design, re.MULTILINE)
    if scenario_rows != [f"{number:02}" for number in range(1, 12)]:
        raise ValueError("Draft test scenario rows missing, duplicated or reordered")
    for number in range(1, 12):
        if not any(
            title.startswith(f"Test Case {number}:") for title, _, _ in actual_sections
        ):
            raise ValueError("Draft test scenario missing")
    for path in re.findall(r"`(pkg/[A-Za-z0-9_./-]+)`", design):
        if not (repo / path).exists():
            raise ValueError("Implementation entry does not exist: " + path)
    return {
        "source_commit": source["draft_commit"],
        "source_lines": len(lines),
        "source_sections": len(actual_sections),
        "constants": len(constants),
        "requirements": len(requirements),
        "runtime_requirements": sum(r["classification"] != "context" for r in requirements),
        "draft_test_scenarios": 11,
        "design_sections": len(anchors),
        "runtime_conformance_claimed": False,
        "scope": "Mechanical source coverage and links; human semantic review and all runtime gates remain necessary.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    repo = Path(__file__).resolve().parents[1]
    parser.add_argument("--directory", type=Path, default=repo / "docs/designs/eip8288-7188434f")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    result = audit(args.directory, repo)
    encoded = json.dumps(result, ensure_ascii=False, indent=2) + "\n"
    if args.output:
        args.output.write_text(encoded, encoding="utf-8")
    print(encoded, end="")


if __name__ == "__main__":
    main()
