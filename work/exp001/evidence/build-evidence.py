#!/usr/bin/env python3
"""Normalize EXP-001 engine output and build deterministic evidence artifacts."""

from __future__ import annotations

import hashlib
import html
import json
import re
import subprocess
import xml.etree.ElementTree as ET
from pathlib import Path
from typing import Any


SCRIPT_DIR = Path(__file__).resolve().parent
EXP_ROOT = SCRIPT_DIR.parent
FORMAL_ROOT = EXP_ROOT / "runs" / "formal"
POSITIVE_APK = EXP_ROOT / "build" / "positive" / "positive-signed.apk"
NEGATIVE_APK = EXP_ROOT / "build" / "negative" / "negative-signed.apk"
POSITIVE_DEXDUMP = SCRIPT_DIR / "positive-dexdump.txt"
NEGATIVE_DEXDUMP = SCRIPT_DIR / "negative-dexdump.txt"
POSITIVE_JADX = (
    SCRIPT_DIR
    / "jadx-positive"
    / "sources"
    / "com"
    / "example"
    / "exp001"
    / "positive"
    / "MainActivity.java"
)
NEGATIVE_JADX = (
    SCRIPT_DIR
    / "jadx-negative"
    / "sources"
    / "com"
    / "example"
    / "exp001"
    / "negative"
    / "MainActivity.java"
)
POSITIVE_JIMPLE = (
    SCRIPT_DIR
    / "jimple-positive"
    / "sootOutput"
    / "com.example.exp001.positive.MainActivity.jimple"
)
NEGATIVE_JIMPLE = (
    SCRIPT_DIR
    / "jimple-negative"
    / "sootOutput"
    / "com.example.exp001.negative.MainActivity.jimple"
)
FLOWDROID_JAR = (
    EXP_ROOT
    / "tools"
    / "soot-infoflow-cmd-2.15.1-jar-with-dependencies.jar"
)
PLATFORM_JAR = Path(
    "/Users/zcy/Library/Android/sdk/platforms/android-36.1/android.jar"
)
SOURCES_SINKS = EXP_ROOT / "config" / "sources-sinks.txt"
SANDBOX_PROFILE = EXP_ROOT / "config" / "deny-network.sb"
SUMMARY_DIR = EXP_ROOT / "tools" / "stubdroid" / "summariesManual"

RULE_ID = "ANDROID-DEVICE-ID-UNAPPROVED-NETWORK-001"
RULE_VERSION = "exp001.2026-07-24.1"
SOURCE_SIGNATURE = (
    "<android.provider.Settings$Secure: java.lang.String "
    "getString(android.content.ContentResolver,java.lang.String)>"
)
SINK_SIGNATURE = "<java.io.OutputStream: void write(byte[])>"
ENDPOINT = "https://collector.invalid/upload"


def canonical_bytes(value: Any) -> bytes:
    return json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
    ).encode("utf-8")


def digest_bytes(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()


def digest_json(value: Any) -> str:
    return digest_bytes(canonical_bytes(value))


def digest_file(path: Path) -> str:
    hasher = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            hasher.update(chunk)
    return hasher.hexdigest()


def write_json(path: Path, value: Any) -> None:
    path.write_text(
        json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n",
        encoding="utf-8",
    )


def parse_key_value(path: Path) -> dict[str, str]:
    result: dict[str, str] = {}
    for raw_line in path.read_text(encoding="utf-8").splitlines():
        if "=" in raw_line:
            key, value = raw_line.split("=", 1)
            result[key] = value
    return result


def parse_time_metrics(console_text: str) -> dict[str, Any]:
    time_match = re.search(
        r"(?m)^\s*([0-9.]+) real\s+([0-9.]+) user\s+([0-9.]+) sys\s*$",
        console_text,
    )
    rss_match = re.search(
        r"(?m)^\s*(\d+)\s+maximum resident set size\s*$",
        console_text,
    )
    peak_match = re.search(
        r"(?m)^\s*(\d+)\s+peak memory footprint\s*$",
        console_text,
    )
    if not time_match or not rss_match or not peak_match:
        raise ValueError("Missing /usr/bin/time -l metrics in console log")
    return {
        "real_seconds": float(time_match.group(1)),
        "user_cpu_seconds": float(time_match.group(2)),
        "system_cpu_seconds": float(time_match.group(3)),
        "maximum_resident_set_bytes": int(rss_match.group(1)),
        "peak_memory_footprint_bytes": int(peak_match.group(1)),
    }


def parse_positive_xml(path: Path) -> tuple[dict[str, Any], dict[str, Any]]:
    root = ET.parse(path).getroot()
    if root.attrib.get("TerminationState") != "Success":
        raise ValueError(f"FlowDroid termination was not successful: {path}")

    results = root.findall("./Results/Result")
    if len(results) != 1:
        raise ValueError(f"Expected exactly one positive result: {path}")
    result = results[0]
    sink = result.find("./Sink")
    source = result.find("./Sources/Source")
    if sink is None or source is None:
        raise ValueError(f"Missing Source or Sink: {path}")

    path_elements: list[dict[str, Any]] = []
    for element in source.findall("./TaintPath/PathElement"):
        access_path = element.find("./AccessPath")
        path_elements.append(
            {
                "method": element.attrib["Method"],
                "statement": element.attrib["Statement"],
                "access_path": dict(access_path.attrib) if access_path is not None else {},
            }
        )

    semantic_result = {
        "termination_state": "Success",
        "result_count": 1,
        "source": {
            "definition": source.attrib["MethodSourceSinkDefinition"],
            "method": source.attrib["Method"],
            "statement": source.attrib["Statement"],
            "debug_line": int(source.attrib["LineNumber"]),
        },
        "path": path_elements,
        "sink": {
            "definition": sink.attrib["MethodSourceSinkDefinition"],
            "method": sink.attrib["Method"],
            "statement": sink.attrib["Statement"],
            "debug_line": int(sink.attrib["LineNumber"]),
        },
    }

    performance = {
        entry.attrib["Name"]: int(entry.attrib["Value"])
        for entry in root.findall("./PerformanceData/PerformanceEntry")
    }
    return semantic_result, performance


def validate_expected_path(semantic: dict[str, Any]) -> None:
    if semantic["source"]["definition"] != SOURCE_SIGNATURE:
        raise ValueError("Unexpected positive Source definition")
    if semantic["sink"]["definition"] != SINK_SIGNATURE:
        raise ValueError("Unexpected positive Sink definition")
    expected_tokens = [
        "Settings$Secure: java.lang.String getString",
        "return $r1",
        "forwardToNetwork(java.lang.String)",
        "transmit(java.lang.String)",
        "java.lang.String: byte[] getBytes",
        "java.io.OutputStream: void write(byte[])",
    ]
    statements = [node["statement"] for node in semantic["path"]]
    if len(statements) != len(expected_tokens):
        raise ValueError(f"Unexpected path length: {len(statements)}")
    for statement, expected_token in zip(statements, expected_tokens):
        if expected_token not in statement:
            raise ValueError(
                f"Path statement does not contain {expected_token}: {statement}"
            )


def validate_anchor_lines(
    dexdump_text: str, anchors: list[dict[str, Any]]
) -> None:
    for anchor in anchors:
        expected = f"{anchor['dex_file_offset'][2:]}:"
        matching_lines = [
            line
            for line in dexdump_text.splitlines()
            if line.startswith(expected)
        ]
        if len(matching_lines) != 1:
            raise ValueError(f"DEX offset not unique: {expected}")
        if anchor["instruction_token"] not in matching_lines[0]:
            raise ValueError(
                f"DEX anchor mismatch at {expected}: "
                f"{anchor['instruction_token']}"
            )


def evidence_id(namespace: str, value: Any) -> str:
    return f"{namespace}:{digest_json(value)}"


positive_path_anchor_specs = [
    {
        "role": "source",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->readDeviceIdentifier()Ljava/lang/String;"
        ),
        "dex_file_offset": "0x0002be",
        "method_code_unit_offset": "0x0007",
        "source_debug_line": 32,
        "jadx_display_line": 26,
        "jimple_display_line": 42,
        "instruction_token": "Settings$Secure;.getString:",
    },
    {
        "role": "propagation_return",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->readDeviceIdentifier()Ljava/lang/String;"
        ),
        "dex_file_offset": "0x0002c6",
        "method_code_unit_offset": "0x000b",
        "source_debug_line": 32,
        "jadx_display_line": 26,
        "jimple_display_line": 44,
        "instruction_token": "return-object v0",
    },
    {
        "role": "propagation_call",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->onCreate(Landroid/os/Bundle;)V"
        ),
        "dex_file_offset": "0x000316",
        "method_code_unit_offset": "0x0007",
        "source_debug_line": 28,
        "jadx_display_line": 22,
        "jimple_display_line": 160,
        "instruction_token": "forwardToNetwork:",
    },
    {
        "role": "propagation_call",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->forwardToNetwork(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x0002f0",
        "method_code_unit_offset": "0x0000",
        "source_debug_line": 38,
        "jadx_display_line": 30,
        "jimple_display_line": 27,
        "instruction_token": ".transmit:",
    },
    {
        "role": "propagation_transform",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x000364",
        "method_code_unit_offset": "0x001a",
        "source_debug_line": 48,
        "jadx_display_line": 40,
        "jimple_display_line": 87,
        "instruction_token": "String;.getBytes:",
    },
    {
        "role": "sink",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x000374",
        "method_code_unit_offset": "0x0022",
        "source_debug_line": 50,
        "jadx_display_line": 42,
        "jimple_display_line": 91,
        "instruction_token": "OutputStream;.write:",
    },
]

positive_network_anchor_specs = [
    {
        "role": "endpoint_literal",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x000338",
        "method_code_unit_offset": "0x0004",
        "source_debug_line": 45,
        "instruction_token": '"https://collector.invalid/upload"',
    },
    {
        "role": "url_constructor",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x00033c",
        "method_code_unit_offset": "0x0006",
        "source_debug_line": 45,
        "instruction_token": "Ljava/net/URL;.<init>:",
    },
    {
        "role": "open_connection",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x000342",
        "method_code_unit_offset": "0x0009",
        "source_debug_line": 45,
        "instruction_token": "URL;.openConnection:",
    },
    {
        "role": "obtain_network_output_stream",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x00036c",
        "method_code_unit_offset": "0x001e",
        "source_debug_line": 49,
        "instruction_token": "HttpURLConnection;.getOutputStream:",
    },
    {
        "role": "network_write",
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "dex_file_offset": "0x000374",
        "method_code_unit_offset": "0x0022",
        "source_debug_line": 50,
        "instruction_token": "OutputStream;.write:",
    },
]

negative_control_anchor_specs = [
    {
        "role": "source",
        "dex_file_offset": "0x0002ce",
        "method_code_unit_offset": "0x0007",
        "instruction_token": "Settings$Secure;.getString:",
    },
    {
        "role": "store_source_outside_network_argument",
        "dex_file_offset": "0x000326",
        "method_code_unit_offset": "0x0007",
        "instruction_token": "iput-object v1",
    },
    {
        "role": "constant_network_argument",
        "dex_file_offset": "0x00032a",
        "method_code_unit_offset": "0x0009",
        "instruction_token": '"healthcheck"',
    },
    {
        "role": "network_helper_call",
        "dex_file_offset": "0x00032e",
        "method_code_unit_offset": "0x000b",
        "instruction_token": "forwardToNetwork:",
    },
    {
        "role": "network_write",
        "dex_file_offset": "0x00038c",
        "method_code_unit_offset": "0x0022",
        "instruction_token": "OutputStream;.write:",
    },
]


def attach_path_anchors(
    semantic: dict[str, Any],
) -> tuple[list[dict[str, Any]], list[str]]:
    nodes: list[dict[str, Any]] = []
    refs: list[str] = []
    for path_node, anchor_spec in zip(
        semantic["path"], positive_path_anchor_specs
    ):
        anchor_core = {
            "schema_version": "dex-anchor/v1",
            "artifact_sha256": digest_file(POSITIVE_APK),
            "dex_entry": "classes.dex",
            **{
                key: value
                for key, value in anchor_spec.items()
                if key != "instruction_token"
            },
            "mapping_confidence": "EXACT_INSTRUCTION",
        }
        anchor_id = evidence_id("ev", anchor_core)
        nodes.append(
            {
                "path_index": len(nodes),
                "jimple": path_node,
                "dex_anchor": {"anchor_id": anchor_id, **anchor_core},
            }
        )
        refs.append(anchor_id)
    return nodes, refs


def build_run_summary() -> tuple[dict[str, Any], dict[str, Any]]:
    fixture_runs: dict[str, list[dict[str, Any]]] = {
        "positive": [],
        "negative": [],
    }
    positive_semantics: list[dict[str, Any]] = []
    negative_semantics: list[dict[str, Any]] = []

    for fixture in ("positive", "negative"):
        for run_number in (1, 2, 3):
            run_dir = FORMAL_ROOT / fixture / f"run-{run_number}"
            status = (
                run_dir / "analysis-status.txt"
            ).read_text(encoding="utf-8").strip()
            if status != "complete":
                raise ValueError(
                    f"Incomplete formal run: {fixture} {run_number}: {status}"
                )
            console_path = run_dir / "console.log"
            console_text = console_path.read_text(encoding="utf-8")
            metadata_path = run_dir / "run-metadata.txt"
            metadata = parse_key_value(metadata_path)
            metrics = parse_time_metrics(console_text)

            if fixture == "positive":
                result_path = run_dir / "result.xml"
                semantic, engine_performance = parse_positive_xml(result_path)
                validate_expected_path(semantic)
                positive_semantics.append(semantic)
                result_artifact = {
                    "present": True,
                    "sha256": digest_file(result_path),
                    "path": (
                        f"raw/flowdroid/positive/run-{run_number}/result.xml"
                    ),
                }
            else:
                if "Found 0 leaks from 0 sources" not in console_text:
                    raise ValueError(
                        f"Missing negative completion marker: {run_number}"
                    )
                result_path = run_dir / "result.xml"
                if result_path.exists():
                    raise ValueError(
                        "FlowDroid unexpectedly emitted negative result XML"
                    )
                semantic = {
                    "termination_state": "Success",
                    "result_count": 0,
                    "paths": [],
                }
                engine_performance = {
                    "TotalRuntimeSeconds": round(metrics["real_seconds"]),
                    "MaxMemoryConsumption": None,
                    "SourceCount": 0,
                    "SinkCount": 0,
                }
                negative_semantics.append(semantic)
                result_artifact = {
                    "present": False,
                    "reason": "FlowDroid 2.15.1 emits no XML for zero results",
                    "path": None,
                }

            fixture_runs[fixture].append(
                {
                    "run_id": f"exp001-{fixture}-{run_number}",
                    "analysis_status": status,
                    "metadata": metadata,
                    "console_sha256": digest_file(console_path),
                    "metadata_sha256": digest_file(metadata_path),
                    "result_artifact": result_artifact,
                    "semantic_sha256": digest_json(semantic),
                    "result_count": semantic["result_count"],
                    "engine_performance": engine_performance,
                    "os_process_metrics": metrics,
                }
            )

    positive_semantic_hashes = {
        digest_json(semantic) for semantic in positive_semantics
    }
    negative_semantic_hashes = {
        digest_json(semantic) for semantic in negative_semantics
    }
    if len(positive_semantic_hashes) != 1:
        raise ValueError("Positive semantic results are not deterministic")
    if len(negative_semantic_hashes) != 1:
        raise ValueError("Negative semantic results are not deterministic")

    positive_raw_hashes = {
        run["result_artifact"]["sha256"]
        for run in fixture_runs["positive"]
    }
    summary = {
        "schema_version": "exp001-run-summary/v1",
        "experiment_id": "EXP-001",
        "formal_run_count": 6,
        "execution_boundary": {
            "deployment": "single-tenant local",
            "network": "deny network* via macOS sandbox-exec",
            "concurrency": 1,
            "max_threads": 4,
            "java_max_heap_bytes": 8 * 1024 * 1024 * 1024,
            "phase_timeouts_seconds": 600,
        },
        "runs": fixture_runs,
        "determinism": {
            "positive_semantic_identical": True,
            "negative_semantic_identical": True,
            "positive_semantic_sha256": next(iter(positive_semantic_hashes)),
            "negative_semantic_sha256": next(iter(negative_semantic_hashes)),
            "positive_raw_xml_byte_identical": len(positive_raw_hashes) == 1,
            "positive_raw_xml_unique_hashes": sorted(positive_raw_hashes),
            "raw_difference_explanation": (
                "The path is identical. FlowDroid embeds runtime "
                "MaxMemoryConsumption in XML, so telemetry is excluded from "
                "Finding Core identity."
            ),
        },
    }
    return summary, positive_semantics[0]


def build_toolchain_identity() -> dict[str, Any]:
    summary_entries = []
    for path in sorted(SUMMARY_DIR.glob("*.xml")):
        summary_entries.append(
            {
                "path": path.name,
                "sha256": digest_file(path),
            }
        )
    fixture_commit = subprocess.check_output(
        ["git", "-C", str(EXP_ROOT / "fixtures"), "rev-parse", "HEAD"],
        text=True,
    ).strip()
    return {
        "fixture_source_commit": fixture_commit,
        "fixture_source_repository": "fixtures/.git (local, included as bundle)",
        "flowdroid": {
            "artifact": FLOWDROID_JAR.name,
            "version": "2.15.1",
            "sha256": digest_file(FLOWDROID_JAR),
            "checksum_source": "Maven Central published .sha256",
        },
        "soot": {
            "distribution": "embedded in FlowDroid command fat JAR",
            "role": "call graph, Jimple IR, IFDS/IDE data-flow substrate",
        },
        "stubdroid_summaries": {
            "source": "summariesManual/ extracted from verified FlowDroid JAR",
            "entry_count": len(summary_entries),
            "manifest_sha256": digest_json(summary_entries),
        },
        "jadx": {
            "version": "1.5.5",
            "role": "non-binding Java-like readable view",
        },
        "android_platform": {
            "path_label": "Android SDK platform android-36.1/android.jar",
            "sha256": digest_file(PLATFORM_JAR),
            "fixture_target_sdk": 35,
        },
        "build": {
            "jdk": "OpenJDK javac 11.0.31",
            "android_build_tools": "36.1.0",
            "d8": "9.0.3-dev",
            "apksigner": "0.9",
        },
        "analysis_runtime": "OpenJDK 25.0.2",
        "configuration": {
            "source_sink_sha256": digest_file(SOURCES_SINKS),
            "sandbox_profile_sha256": digest_file(SANDBOX_PROFILE),
        },
    }


def main() -> None:
    required = [
        POSITIVE_APK,
        NEGATIVE_APK,
        POSITIVE_DEXDUMP,
        NEGATIVE_DEXDUMP,
        POSITIVE_JADX,
        NEGATIVE_JADX,
        POSITIVE_JIMPLE,
        NEGATIVE_JIMPLE,
        FLOWDROID_JAR,
        PLATFORM_JAR,
        SOURCES_SINKS,
        SANDBOX_PROFILE,
    ]
    for path in required:
        if not path.exists():
            raise FileNotFoundError(path)

    positive_dexdump_text = POSITIVE_DEXDUMP.read_text(encoding="utf-8")
    negative_dexdump_text = NEGATIVE_DEXDUMP.read_text(encoding="utf-8")
    validate_anchor_lines(
        positive_dexdump_text,
        positive_path_anchor_specs + positive_network_anchor_specs,
    )
    validate_anchor_lines(
        negative_dexdump_text,
        negative_control_anchor_specs,
    )

    run_summary, semantic = build_run_summary()
    anchored_path, path_anchor_refs = attach_path_anchors(semantic)

    network_evidence_core = {
        "schema_version": "network-binding-evidence/v1",
        "artifact_sha256": digest_file(POSITIVE_APK),
        "method_descriptor": (
            "Lcom/example/exp001/positive/MainActivity;"
            "->transmit(Ljava/lang/String;)V"
        ),
        "endpoint": ENDPOINT,
        "allowed_domains": [],
        "endpoint_allowed": False,
        "binding": (
            "The URL literal creates the HttpURLConnection whose output "
            "stream receiver is used by the tainted write in the same method."
        ),
        "dex_anchors": [
            {
                key: value
                for key, value in anchor.items()
                if key != "instruction_token"
            }
            for anchor in positive_network_anchor_specs
        ],
        "mapping_confidence": "EXACT_INSTRUCTION",
    }
    network_evidence_id = evidence_id("ev", network_evidence_core)

    taint_path_core = {
        "schema_version": "taint-path/v1",
        "artifact_sha256": digest_file(POSITIVE_APK),
        "producer": {
            "name": "FlowDroid/Soot",
            "version": "2.15.1",
            "configuration": {
                "call_graph": "SPARK",
                "path_reconstruction": "FAST",
                "path_specific_results": True,
                "taint_wrapper": "STUBDROID",
                "max_threads": 4,
            },
        },
        "source": semantic["source"],
        "nodes": anchored_path,
        "sink": semantic["sink"],
        "network_binding_evidence_ref": network_evidence_id,
        "analysis": {
            "static_reachable": True,
            "path_complete": True,
            "sanitizer_state": "NONE_FOUND",
            "runtime_confirmed": False,
        },
    }
    taint_path_id = evidence_id("tp", taint_path_core)

    decision_policy = {
        "rule_id": RULE_ID,
        "rule_version": RULE_VERSION,
        "required_source": SOURCE_SIGNATURE,
        "required_sink": SINK_SIGNATURE,
        "required_endpoint_state": "NOT_ALLOWED",
        "required_path_state": "COMPLETE_WITH_EXACT_DEX_ANCHORS",
        "sanitizer_state": "NONE_FOUND",
        "result": "E3",
    }
    policy_digest = digest_json(decision_policy)

    stable_finding_input = {
        "artifact_sha256": digest_file(POSITIVE_APK),
        "rule_id": RULE_ID,
        "rule_version": RULE_VERSION,
        "taint_path_id": taint_path_id,
        "network_evidence_id": network_evidence_id,
    }
    finding_id = evidence_id("finding", stable_finding_input)
    finding_core = {
        "schema_version": "finding-core/v1",
        "finding_id": finding_id,
        "version": 1,
        "scan_id": "scan:EXP-001-positive",
        "rule_id": RULE_ID,
        "rule_version": RULE_VERSION,
        "decision_owner": {
            "component": "deterministic-exp001-finding-engine",
            "version": "1.0.0",
            "policy_digest": policy_digest,
        },
        "title_key": "device_identifier_to_unapproved_network_domain",
        "severity": {
            "rating": "medium",
            "cvss_version": None,
            "cvss_vector": None,
            "rationale": (
                "EXP-001 has no production threat model; CVSS is intentionally "
                "not inferred from a synthetic fixture."
            ),
        },
        "evidence_level": "E3",
        "confidence": "high",
        "verdict": "HIGH_CONFIDENCE_STATIC",
        "evidence_refs": [
            taint_path_id,
            network_evidence_id,
            *path_anchor_refs,
        ],
        "runtime_status": "NOT_REQUESTED",
        "coverage_status": "STATIC_COMPLETE_FOR_TARGET_RULE",
        "limitations": [
            "Synthetic, team-owned, single-DEX, un-obfuscated fixture only.",
            "Static reachability is not proof that a runtime request succeeded.",
            "JADX is a non-binding display view and does not decide the Finding.",
            (
                "StubDroid summaries from the verified FlowDroid distribution "
                "are required to model String.getBytes propagation."
            ),
            (
                "The Android 36.1 platform JAR was used to analyze a targetSdk "
                "35 fixture because no android-35 platform was installed."
            ),
        ],
    }
    finding_core_sha256 = digest_json(finding_core)

    negative_control = {
        "schema_version": "negative-control/v1",
        "artifact_sha256": digest_file(NEGATIVE_APK),
        "target_rule_id": RULE_ID,
        "formal_runs": 3,
        "result_count_each_run": [0, 0, 0],
        "finding_created": False,
        "engine_completion_evidence": (
            "Each console log contains 'Found 0 leaks from 0 sources'; "
            "analysis-status is complete."
        ),
        "engine_result_artifact": (
            "FlowDroid 2.15.1 emits no XML when zero results are found. "
            "The normalizer therefore distinguishes explicit successful-zero "
            "logs from missing output caused by failure."
        ),
        "control_facts": {
            "source_read": True,
            "network_sink_present": True,
            "network_argument": "healthcheck",
            "source_passed_to_sink": False,
            "jimple_constant_propagation_evidence": {
                "on_create_display_line": 163,
                "forward_helper_display_line": 28,
            },
            "jadx_display_lines": {
                "source": 28,
                "constant_network_call": 24,
                "sink": 44,
            },
            "dex_anchors": [
                {
                    key: value
                    for key, value in anchor.items()
                    if key != "instruction_token"
                }
                for anchor in negative_control_anchor_specs
            ],
        },
    }

    report = {
        "schema_version": "exp001-template-report/v1",
        "experiment_id": "EXP-001",
        "status": "PASS",
        "finding_count": 1,
        "finding": {
            "finding_core": finding_core,
            "description": {
                "what": (
                    "The application reads ANDROID_ID and propagates it through "
                    "application methods into the request body written through "
                    "HttpURLConnection."
                ),
                "where": (
                    "com.example.exp001.positive.MainActivity.transmit"
                ),
                "destination": ENDPOINT,
                "preconditions": (
                    "MainActivity.onCreate executes and the connection reaches "
                    "getOutputStream. Static analysis proves reachability, not "
                    "successful network delivery."
                ),
                "impact": (
                    "A device identifier can leave the application through a "
                    "domain outside the empty EXP-001 allow-list."
                ),
            },
            "proof": {
                "type": "source_sink",
                "apk_sha256": digest_file(POSITIVE_APK),
                "engine": "FlowDroid/Soot",
                "engine_version": "2.15.1",
                "taint_path_id": taint_path_id,
                "network_binding_evidence_id": network_evidence_id,
                "path": anchored_path,
                "sanitizer_assessment": "none_found",
                "static_reachable": True,
                "runtime_confirmed": False,
            },
            "remediation": {
                "summary": (
                    "Do not place ANDROID_ID in the request body. Send a fixed "
                    "non-sensitive status value, or remove the request if it is "
                    "not required. Enforce a reviewed endpoint allow-list."
                ),
                "affected_method": (
                    "Lcom/example/exp001/positive/MainActivity;"
                    "->transmit(Ljava/lang/String;)V"
                ),
                "bad_pattern": "forwardToNetwork(deviceIdentifier)",
                "safe_pattern": 'forwardToNetwork("healthcheck")',
                "verification": [
                    "Rebuild and sign the APK from the remediated source.",
                    (
                        "Run the same pinned rule and verify the original "
                        "taint-path ID is absent."
                    ),
                    (
                        "Verify analysis completed successfully; do not treat "
                        "missing engine output as zero findings."
                    ),
                    (
                        "Confirm the Source and network Sink may still exist "
                        "independently, but no Source-to-Sink path remains."
                    ),
                ],
            },
        },
        "negative_control": negative_control,
        "determinism": {
            **run_summary["determinism"],
            "finding_core_sha256": finding_core_sha256,
            "finding_core_hash_basis": (
                "SHA-256 of UTF-8 canonical JSON with sorted keys and no "
                "insignificant whitespace"
            ),
            "finding_id_each_positive_run": [finding_id, finding_id, finding_id],
            "finding_core_identical": True,
        },
        "coverage": {
            "target_rule_count": 1,
            "positive_expected": 1,
            "positive_observed_each_run": [1, 1, 1],
            "negative_expected": 0,
            "negative_observed_each_run": [0, 0, 0],
        },
    }

    toolchain = build_toolchain_identity()
    experiment_manifest = {
        "schema_version": "exp001-manifest/v1",
        "experiment_id": "EXP-001",
        "fixture_repository_commit": toolchain["fixture_source_commit"],
        "artifacts": {
            "positive_apk": {
                "file": "fixtures/positive-signed.apk",
                "sha256": digest_file(POSITIVE_APK),
                "size_bytes": POSITIVE_APK.stat().st_size,
                "classes_dex_sha256": (
                    "83c045ec4e36526452623ac9fb22eabd2ce5ecfb780e96b3d568bbe7b0b1f8c6"
                ),
                "dex_method_ids": 18,
                "defined_methods": 5,
                "class_defs": 1,
            },
            "negative_apk": {
                "file": "fixtures/negative-signed.apk",
                "sha256": digest_file(NEGATIVE_APK),
                "size_bytes": NEGATIVE_APK.stat().st_size,
                "classes_dex_sha256": (
                    "931dc5919cad04e028b9f2be122b56132533203f716b67487168a41100d09f50"
                ),
                "dex_method_ids": 18,
                "defined_methods": 5,
                "class_defs": 1,
            },
        },
        "signing_identity": {
            "certificate_subject": (
                "CN=EXP-001 Team-Owned Fixture, "
                "OU=Product Security Engineering, "
                "O=Local Test Fixtures, L=Shanghai, ST=Shanghai, C=CN"
            ),
            "certificate_sha256": (
                "22d067aafd500ef71b7f22ad0366361319c9a6274cde5a5d210bf1f165cb233a"
            ),
            "public_key_algorithm": "RSA",
            "public_key_bits": 3072,
            "valid_from": "2026-07-24T14:20:31+08:00",
            "valid_until": "2036-07-21T14:20:31+08:00",
            "purpose": "non-production EXP-001 fixture signing only",
        },
        "toolchain": toolchain,
        "result_refs": {
            "finding_core": "normalized/finding-core.json",
            "taint_path": "normalized/taint-path.json",
            "network_binding": "normalized/network-binding-evidence.json",
            "negative_control": "normalized/negative-control.json",
            "run_summary": "normalized/run-summary.json",
            "json_report": "report/EXP-001-report.json",
            "html_report": "report/EXP-001-report.html",
        },
    }

    write_json(SCRIPT_DIR / "run-summary.json", run_summary)
    write_json(
        SCRIPT_DIR / "network-binding-evidence.json",
        {"evidence_id": network_evidence_id, **network_evidence_core},
    )
    write_json(
        SCRIPT_DIR / "taint-path.json",
        {"taint_path_id": taint_path_id, **taint_path_core},
    )
    write_json(SCRIPT_DIR / "finding-core.json", finding_core)
    write_json(SCRIPT_DIR / "negative-control.json", negative_control)
    write_json(SCRIPT_DIR / "EXP-001-report.json", report)
    write_json(SCRIPT_DIR / "experiment-manifest.json", experiment_manifest)

    path_rows = "\n".join(
        (
            "<tr>"
            f"<td>{node['path_index'] + 1}</td>"
            f"<td>{html.escape(node['dex_anchor']['role'].replace('_', ' '))}</td>"
            f"<td><code>{html.escape(node['jimple']['method'])}</code></td>"
            f"<td><code>{html.escape(node['dex_anchor']['dex_file_offset'])}</code></td>"
            f"<td><code>{html.escape(node['jimple']['statement'])}</code></td>"
            "</tr>"
        )
        for node in anchored_path
    )
    html_report = f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>EXP-001 Static Data-Flow Report</title>
<style>
body {{ font: 15px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
       max-width: 1120px; margin: 40px auto; padding: 0 24px; color: #17202a; }}
h1, h2 {{ line-height: 1.2; }}
.status {{ display: inline-block; background: #e8f7ee; color: #176b3a;
           border: 1px solid #9bd7af; border-radius: 999px; padding: 4px 12px; }}
.warning {{ background: #fff8e5; border-left: 4px solid #d99b16; padding: 12px 16px; }}
code {{ font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }}
table {{ width: 100%; border-collapse: collapse; table-layout: fixed; font-size: 13px; }}
th, td {{ border: 1px solid #d7dde5; padding: 8px; text-align: left; vertical-align: top;
          overflow-wrap: anywhere; word-break: break-word; }}
th {{ background: #f4f6f8; }}
th:nth-child(1) {{ width: 3%; }}
th:nth-child(2) {{ width: 15%; }}
th:nth-child(3) {{ width: 30%; }}
th:nth-child(4) {{ width: 10%; }}
th:nth-child(5) {{ width: 42%; }}
td code {{ white-space: normal; overflow-wrap: anywhere; word-break: break-word; }}
.mono {{ overflow-wrap: anywhere; font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }}
</style>
</head>
<body>
<h1>EXP-001: Device identifier to unapproved network domain</h1>
<p><span class="status">PASS · E3 high-confidence static</span></p>
<p><strong>Finding ID:</strong> <span class="mono">{html.escape(finding_id)}</span></p>
<p><strong>What:</strong> ANDROID_ID reaches an HttpURLConnection request body
through application methods. The endpoint is
<code>{html.escape(ENDPOINT)}</code>, outside the empty EXP-001 allow-list.</p>
<p><strong>Where:</strong>
<code>com.example.exp001.positive.MainActivity.transmit</code></p>
<div class="warning"><strong>Evidence meaning:</strong> this proves a reachable
static data flow in the pinned analysis model. It does not prove that a runtime
request succeeded. JADX is display-only and did not decide this result.</div>

<h2>Source–Sink proof</h2>
<table>
<thead><tr><th>#</th><th>Role</th><th>Method</th><th>DEX offset</th><th>Jimple statement</th></tr></thead>
<tbody>{path_rows}</tbody>
</table>

<h2>Determinism and negative control</h2>
<ul>
<li>Positive runs: 1, 1, 1 target path.</li>
<li>Negative runs: 0, 0, 0 target paths.</li>
<li>Canonical Finding Core SHA-256:
<span class="mono">{finding_core_sha256}</span>.</li>
<li>All three normalized positive Finding Core objects are identical.</li>
<li>Raw XML telemetry is not used in stable identity.</li>
</ul>

<h2>Remediation</h2>
<p>Do not put ANDROID_ID in the request body. Send a fixed non-sensitive status
value or remove the request, and enforce a reviewed endpoint allow-list.</p>
<ol>
<li>Rebuild and sign the remediated APK.</li>
<li>Run the same pinned rule and confirm the original taint path is absent.</li>
<li>Confirm analysis completed; missing output must not be treated as zero findings.</li>
<li>Verify Source and Sink may exist independently without a path between them.</li>
</ol>

<h2>Limitations</h2>
<ul>
{''.join(f'<li>{html.escape(item)}</li>' for item in finding_core['limitations'])}
</ul>
</body>
</html>
"""
    (SCRIPT_DIR / "EXP-001-report.html").write_text(
        html_report, encoding="utf-8"
    )

    validation_summary = {
        "status": "PASS",
        "positive_results": [1, 1, 1],
        "negative_results": [0, 0, 0],
        "positive_semantic_identical": True,
        "finding_core_identical": True,
        "finding_id": finding_id,
        "finding_core_sha256": finding_core_sha256,
        "finding_core_hash_basis": (
            "SHA-256 of UTF-8 canonical JSON with sorted keys and no "
            "insignificant whitespace"
        ),
        "taint_path_id": taint_path_id,
        "network_evidence_id": network_evidence_id,
        "path_node_count": len(anchored_path),
        "exact_dex_anchor_count": len(anchored_path),
    }
    write_json(SCRIPT_DIR / "validation-summary.json", validation_summary)
    print(json.dumps(validation_summary, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
