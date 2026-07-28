#!/usr/bin/env python3
"""Validate immutable, offline build-input and quality-tool lock files."""

from __future__ import annotations

import hashlib
import json
import pathlib
import re
import sys


ROOT = pathlib.Path(__file__).resolve().parents[1]
DIGEST = re.compile(r"^sha256:[0-9a-f]{64}$")
REQUIRED_INPUTS = {
    "go",
    "jdk",
    "flowdroid",
    "soot",
    "android-platform",
    "stubdroid",
    "fixed-rule",
    "jadx",
    "playwright",
    "syft",
}


def fail(message: str) -> None:
    raise SystemExit(f"lockfile verification failed: {message}")


def load_json(relative_path: str) -> dict:
    path = ROOT / relative_path
    try:
        value = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        fail(f"{relative_path}: {error}")
    if not isinstance(value, dict):
        fail(f"{relative_path}: top-level value must be an object")
    return value


def main() -> int:
    toolchain = load_json("build/lockfiles/toolchain.lock.json")
    quality = load_json("build/lockfiles/quality-tools.lock")

    if toolchain.get("schema_version") != "toolchain-lock/v1":
        fail("unexpected toolchain schema")
    if toolchain.get("target") != {"os": "linux", "arch": "amd64"}:
        fail("toolchain target must be linux/amd64")
    if toolchain.get("runtime_policy") != {
        "scan_time_downloads": False,
        "scan_network": "NONE",
    }:
        fail("runtime policy must prohibit downloads and network access")

    inputs = toolchain.get("inputs")
    if not isinstance(inputs, list):
        fail("inputs must be an array")
    names = [item.get("name") for item in inputs if isinstance(item, dict)]
    if len(names) != len(set(names)) or set(names) != REQUIRED_INPUTS:
        fail("toolchain inputs must contain each required input exactly once")
    for item in inputs:
        if not isinstance(item, dict):
            fail("each toolchain input must be an object")
        if item.get("status") != "VERIFIED":
            fail(f"{item.get('name')}: status is not VERIFIED")
        if not DIGEST.fullmatch(str(item.get("sha256", ""))):
            fail(f"{item.get('name')}: invalid SHA-256 identity")
        for key in ("version", "source", "verified_by"):
            if not item.get(key):
                fail(f"{item.get('name')}: missing {key}")
        source = str(item["source"]).lower()
        if ":latest" in source or "/latest" in source:
            fail(f"{item['name']}: mutable latest source")

    fixed_rule = next(item for item in inputs if item["name"] == "fixed-rule")
    rule_bytes = (ROOT / "profiles/rules/android-device-id-unapproved-network-001.json").read_bytes()
    actual_rule = f"sha256:{hashlib.sha256(rule_bytes).hexdigest()}"
    if fixed_rule["sha256"] != actual_rule:
        fail("fixed-rule digest does not match the checked-in rule")

    if quality.get("schema_version") != "quality-tools-lock/v1":
        fail("unexpected quality-tool schema")
    commands = quality.get("checks")
    if not isinstance(commands, list):
        fail("quality checks must be an array")
    required_checks = {"format", "vet", "race", "reproducible-build", "static-analysis"}
    if {item.get("name") for item in commands if isinstance(item, dict)} != required_checks:
        fail("quality checks are incomplete")
    go_digest = next(item["sha256"] for item in inputs if item["name"] == "go")
    for item in commands:
        if item.get("tool_sha256") != go_digest or not item.get("command"):
            fail(f"{item.get('name')}: command or pinned Go identity is missing")

    print("lockfiles verified: 10 immutable inputs, 5 pinned quality checks")
    return 0


if __name__ == "__main__":
    sys.exit(main())
