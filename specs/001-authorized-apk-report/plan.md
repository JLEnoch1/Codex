# Implementation Plan: Authorized APK Source–Sink Report

**Branch**: `(none; setup returned an empty BRANCH because this workspace is not a Git repository)` |
**Date**: 2026-07-27 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-authorized-apk-report/spec.md`

## Summary

Build one trusted local Go CLI/coordinator that validates an artifact-bound authorization,
orchestrates compromise-assumed single-use static-analysis and readable-view workers, applies
deterministic evidence policy, and atomically publishes one self-verifying offline JSON/HTML
bundle. FlowDroid 2.15.1 with Soot 4.7.1, accepted StubDroid summaries, the fixed rule, JDK
17.0.20, and Android Platform 35 Revision 1 are digest-pinned analysis inputs. JADX 1.5.5 is
view-only. All 19 cross-boundary contracts use bounded JSON Schema 2020-12 and RFC 8785
canonical identities. Mandatory containment and publication controls fail closed.

## Technical Context

**Language/Version**: Go 1.26.5 for the trusted Linux/amd64 host binary; Java worker tools
run only in a digest-pinned OpenJDK/Temurin 17.0.20 worker image.

**Primary Dependencies**:

- Go standard library for CLI parsing, hashing, templates, filesystem access, process
  lifecycle, and testing.
- `json-canonicalization` pseudo-version
  `v0.0.0-20241213102144-19d51d7fe467` for RFC 8785.
- `jsonschema/v6 v6.0.2` for locally loaded JSON Schema 2020-12.
- FlowDroid 2.15.1/Soot 4.7.1 plus explicit StubDroid summaries and fixed rule bundle in the
  analysis worker.
- JADX 1.5.5 in the readable-view worker only.
- Rootless Podman-compatible OCI runtime is an external platform prerequisite, not a linked
  Go dependency.
- Test-only Playwright 1.60.0 with matching pinned Chrome-for-Testing bundle for inert/offline
  HTML validation.
- Build-only Syft 1.49.0 for SPDX JSON SBOM generation.

All dependency purposes, pins, sums, licenses, assessments, alternatives, and invalidation
conditions are in [research.md](research.md). No DI, ORM, Web, plugin, RPC, database, queue,
or repository framework is introduced.

**Storage**: One local filesystem result bundle. The output root may be absent or an existing
safely empty directory and is exclusively claimed before `scan_id` allocation. Scan-specific
staging is `0700`; bounded relative regular files are validated and synced; files are promoted
with no-replace semantics; `bundle-manifest/v1` is written last as the sole logical commit
marker. No database or secondary authoritative store exists.

**Testing**: Go unit/module tests; JSON Schema producer/consumer tests for `DC-001`–`DC-019`;
fake-executor worker lifecycle/failure tests; Linux rootless integration/E2E; host-side
network/cgroup/process/mount/filesystem probes; test-only browser automation; accepted
functional, fault, security, operational, and usability fixtures.

**Target Platform**: Controlled single-tenant Linux x86_64; unified cgroup v2; rootless
Podman-compatible OCI runtime; SELinux or AppArmor enforcing; all runtime artifacts available
locally by digest; scan execution offline.

**Project Type**: Single local CLI repository with one trusted host binary and two isolated
worker operation types. The seven accepted components are logical module boundaries, not
services.

**Performance Goals**: One accepted scan and one active worker at a time; supported fixture
completes within 600 seconds; at most 4 analysis CPUs/threads, 8 GiB Java heap, 10 GiB worker
memory, and 256 worker PIDs; 3/3 target developers identify issue, location, remediation,
and retest within five minutes.

**Constraints**: Artifact-bound authorization before analysis; static-only APK handling;
zero external packets; no worker credentials/runtime socket/home/repository/devices; all
capabilities dropped; no-new-privileges; read-only root; narrow mounts; checked-in seccomp;
hard resource bounds; deterministic Finding authority; explicit completion proof; exact
evidence anchors; no overwrite/merge/repair/deletion; inert offline report; immutable
supply-chain identities.

**Scale/Scope**: One local operator, one tenant, one APK per scan, one fixed
device-identifier-to-non-allowed-domain rule, intentionally narrow APK profile, one
authoritative result bundle. No remote user, dynamic execution, Native/cross-language
analysis, general rule family, graph/search platform, or automated remediation.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Phase 0 check — PASS

| Gate | Result | Planning evidence |
|---|---|---|
| Authorized inputs | PASS | `CMP-002`; `DC-001`–`DC-005`; FR-001–FR-004; inspection is limited to identity facts before authorization. |
| Deterministic authority | PASS | `CMP-005` is sole Finding/evidence owner; API-backed completion belongs to `CMP-004`; renderer/report cannot mutate decisions. |
| Honest outcomes/evidence | PASS | State/count/exit invariants in `data-model.md`; `DC-009`, `DC-014`, `DC-017`; failure and unsupported never become zero. |
| Offline containment | PASS | `CMP-003`, R-006/R-007, fail-closed host-side proof, separate single-use workers, no weaker fallback. |
| Contracts/reproducibility | PASS | 19 bounded Draft 2020-12 schemas, strict parser, RFC 8785/SHA-256, immutable profiles/tools, manifest-last publication. |
| Slice/evidence traceability | PASS | All modules map to P1, FR, scenario, QA, and accepted contracts below; no speculative service exists. |
| Scope exclusions | PASS | Dynamic/LLM/Native/multi-tenant/graph/automated-remediation work is explicitly absent. |

No contradiction exists among the constitution, specification, accepted System Design, and
accepted Acceptance Plan. Phase 0 may proceed.

### Post-Phase 1 check — PASS

| Gate | Result | Phase 1 evidence |
|---|---|---|
| Authorized inputs | PASS | Domain validation/state model plus schemas `DC-001`–`DC-005` keep rejection before `scan_id`; quickstart includes rejection. |
| Deterministic authority | PASS | `finding-core/v1` restricts kernel producer; `code-view/v1` fixes `authoritative=false`; module forbidden-decision table is explicit. |
| Honest outcomes/evidence | PASS | `scan-summary/v1` conditionally enforces exact state/count/exit mapping; empty result requires completion ref. |
| Offline containment | PASS | Worker request fixes `network=NONE`; project structure separates supervisor and workers; host proof and security tests are planned. |
| Contracts/reproducibility | PASS | Exactly 19 valid JSON schemas plus indexed compatibility, bounds, identity, path, and failure rules; publication protocol is complete. |
| Slice/evidence traceability | PASS | P1/scenario, FR, CMP, DC, QA, DR, and dependency mappings below have no omission. |
| Scope exclusions | PASS | Concrete tree contains no server, frontend, database, message bus, plugin registry, or generic repository layer. |

No Complexity Tracking exception is used. Authorization, honest outcomes, evidence
resolution, and minimum isolation remain non-waivable.

## Design

### Trusted and untrusted execution boundary

The trusted Go process contains `CMP-001`, `CMP-002`, `CMP-005`, and `CMP-007` as packages.
`CMP-003` is also host-side Go but is isolated as a privilege-minimal supervisor package.
`CMP-004` and `CMP-006` execute only as separate operations in single-use workers. Inspection
and analysis may share one image digest, but use distinct operation values, deadlines,
mounts, expected outputs, and result directories. No Java runtime object crosses the worker
boundary.

### Module responsibilities

| Component / source | Scenario and FR ownership | Input → output contracts | Decisions owned | Decisions forbidden | Failure behavior | Tests and required evidence |
|---|---|---|---|---|---|---|
| `CMP-001` → `cmd/apk-source-sink`, `internal/cli`, `internal/coordinator` | S01/S04/S11; FR-001, FR-011, FR-012, FR-020 | CLI args → DC-001, DC-008, DC-019; consumes DC-017/DC-018 | Syntax, request/scan orchestration, event order, committed terminal state to exit mapping | Authorization, support, engine completion, evidence, Finding, report facts | Invalid syntax/input delegates stable rejection; post-acceptance component failure becomes typed incomplete; never maps raw engine exit directly | Go CLI/state tests, E2E outcome matrix, audit sequence; request/scan events and final-line evidence |
| `CMP-002` → `internal/gate` | S02–S04; FR-002–FR-005, FR-014 | DC-001–DC-004/DC-006/DC-007 → DC-005, accepted frozen inputs, rejection or unsupported reason | Artifact identity, authorization/allowlist validity, profile support | Analysis semantics, paths, E3, view, report wording | Rejects invalid request before scan; unsupported only after acceptance; inspection environment failure remains precheck rejection | Authorization and support matrix, malformed inspection, byte-preservation; QA-001/004/010/012 evidence |
| `CMP-003` → `internal/supervisor` | supports S02/S05/S09; FR-019, FR-020 | DC-006–DC-008 plus local image → process/control telemetry and environment failure | Effective worker containment, startup, deadline, signal/cgroup cleanup | Analysis completeness, path/Finding/count, report | Any unavailable/ineffective mandatory control fails closed; timeout/kill/cleanup is incomplete; no restart/fallback | Fake executor; rootless integration; host cgroup/LSM/seccomp/network/mount probes; QA-002/007/011/012 |
| `CMP-004` → `internal/analysis`, `worker/entrypoint` | S05/S06; FR-005, FR-006, FR-013, FR-014 | DC-006–DC-008 + readonly APK/profile → DC-004 in inspect mode or DC-009/raw bounded refs in analyze mode | Tool invocation, exact success/empty/failure completion protocol, fatal classification, DEX facts | Authorization, allowlist business result, evidence identity, E3, user text | Exit/log/result presence alone never proves completion; exception/non-success/missing proof/partial path → incomplete | API adapter unit/fault matrix, positive/negative/malformed E2E; QA-002/004/007/011 and EXP-SD-004/005 |
| `CMP-005` → `internal/evidence`, `internal/decision` | S07/S08; FR-006–FR-010, FR-013 | DC-003/DC-004/DC-006/DC-009 → DC-010–DC-014 | Normalization, exact anchors, network binding, allowlist match, stable IDs, evidence completion, E3 or explicit empty | External tool calls, code display, free-text explanation, publication | Any unresolved/cross-artifact/partial evidence → incomplete; unsupported/incomplete cannot emit DC-014 | Canonical vectors, path/anchor/binding tests, three-run replay, unauthorized-producer tests; QA-003–005/008 |
| `CMP-006` → `internal/view`, isolated worker operation | S09; FR-007, FR-017 | DC-004/DC-006/DC-008/DC-011 → DC-015 or `RENDER_*` degradation | View production and mapping/degradation status | Finding creation/deletion/reclassification, outcome, anchor authority | Failure preserves Core and uses validated fallback; without trustworthy minimum view/report, incomplete | Renderer fault injection, anchor mapping, byte-identical Core; QA-002/008/011 |
| `CMP-007` → `internal/report`, `internal/bundle`, `internal/audit` | S10/S11; FR-015–FR-018, FR-021, FR-022 | DC-004–DC-006/DC-009–DC-015 + telemetry → DC-016–DC-018 | Fixed presentation, reference/hash validation, committed bundle truth | Finding/evidence recomputation, overwrite, merge, repair, deletion | Invalid report/ref/hash/sync/rename remains uncommitted and produces product-internal incomplete; never presents partial as complete | Template/golden tests, hostile HTML, crash/tamper/non-overwrite publication, usability; QA-005/006/009/010/012/013 |

### Worker completion and decision flow

1. `CMP-004` calls the pinned API under a worker adapter; it does not wrap only the stock CLI.
2. Adapter catches and records every exception and termination status.
3. `PATHS` or `EMPTY` is legal only with exact-success termination and explicit adapter
   completion proof. `EMPTY` is not inferred from missing output.
4. `CMP-005` accepts only schema-valid complete results matching artifact/profile identities.
5. Complete paths must resolve anchors and endpoint binding before E3. Complete empty input
   plus policy evaluation produces `explicit-empty-result/v1`.
6. `CMP-006` may add a non-authoritative view after the decision.
7. `CMP-007` publishes only after report, schema, reference, and hash validation.

### Local publication and recovery

1. Preflight opens a trusted local parent and proves exclusive/no-follow creation,
   no-replace file promotion, and directory-sync behavior.
2. Accept an absent output path or an existing safely empty real directory. Create the absent
   path exclusively as mode `0700`; reject a non-empty, symlinked, unsafe, or concurrently
   claimed target without changing its pre-existing files.
3. Claim the output root with an exclusive product-owned lock before allocating `scan_id`.
   Create a unique scan staging directory below it with mode `0700`; files default `0600`,
   remain bounded, and are relative regular files only.
4. Sync each completed staged file. Validate all schemas, identities, references, sizes, and
   hashes from disk.
5. Promote every final relative file without replacement, sync the containing directories,
   and remove only successful temporary claim/staging artifacts.
6. Create and sync `bundle-manifest/v1` last, then sync the output root. Its valid presence is
   the atomic logical commit; individual files visible before it are explicitly uncommitted.
7. A verifier recomputes every invariant. Missing/tampered manifest, symlink, traversal,
   unexpected file, size/hash mismatch, or broken reference invalidates the bundle.
8. Interrupted claim/staging is left uncommitted with a disclosed recovery path. The program
   never repairs, merges, overwrites, or resumes it in place; a rerun uses another new or
   empty output location and gets new IDs.

### Reporting

`report.json` follows DC-016. `report.html` is generated from the same validated model and a
fixed versioned template using context-aware escaping. It has only minimal inline CSS and a
restrictive `default-src 'none'` CSP; no scripts, handlers, forms, active URLs, external or
local assets, frames, objects, manifests, refresh, or base tag. Every Finding assertion
resolves to evidence. Views are labeled non-authoritative. Static reachability is not runtime
transmission; complete zero is not whole-APK safety. Remediation/retest wording is fixed and
digest-pinned. Playwright is test-only.

## Project Structure

### Documentation (this feature)

```text
specs/001-authorized-apk-report/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── index.md
│   └── *-v1.schema.json            # exactly 19 accepted contract schemas
└── checklists/
    └── requirements.md
```

`tasks.md` is intentionally absent and is created only by `/speckit-tasks`.

### Source Code (repository root)

```text
cmd/
└── apk-source-sink/

internal/
├── cli/
├── coordinator/
├── gate/
├── supervisor/
├── analysis/
├── evidence/
├── decision/
├── view/
├── report/
├── bundle/
├── contracts/
└── audit/

schemas/
├── v1/
└── testdata/

profiles/
├── rules/
├── summaries/
├── templates/
├── isolation/
└── manifests/

worker/
├── Containerfile
├── entrypoint/
└── tool-bundle/

testdata/
├── fixtures/
├── contracts/
├── fault-injection/
└── security/

tests/
├── contract/
├── integration/
├── e2e/
├── security/
├── operational/
└── usability/

build/
├── lockfiles/
├── sbom/
└── manifests/

Makefile
```

**Structure Decision**: One repository and one trusted Go binary preserve simple in-process
module boundaries. The worker directory builds digest-pinned, single-use operation images;
it is not a service. There is no server, frontend, database, object store, message bus,
plugin registry, or generic repository layer.

## Verification Strategy

### Stable command interface

| Command | Purpose | Environment |
|---|---|---|
| `make test-unit` | Trusted-host units, strict JSON, state/policy functions | Developer |
| `make test-contract` | DC-001–DC-019 producer/consumer, valid/invalid/bounds | Developer |
| `make test-integration` | Fake executor, worker lifecycle, failure propagation, publication | Developer; Linux cases where required |
| `make test-e2e` | Accepted CLI scenarios and fixtures | Linux integration |
| `make test-security` | Isolation, malformed input, non-destructive, HTML safety | `ENV-REF-LINUX` / report harness |
| `make test-operational` | Recovery, determinism, audit, supply chain, verifier | `ENV-REF-LINUX` |
| `make test-usability` | 3-person, five-minute report comprehension | Controlled UX session |
| `make acceptance-preflight` | Candidate/environment/fixture/identity/control entry gates | `ENV-REF-LINUX` |
| `make acceptance` | Complete accepted matrix with new run/evidence root | `ENV-REF-LINUX` |
| `make acceptance-verify` | Independent evidence/bundle hash/ref/state verification | Isolated verifier |

These interfaces are planned. No `PLANNED` acceptance criterion is marked `PASS`.

### Evidence discipline

Each formal run records candidate commit/build/profile digests, environment identity,
command, run ID, time, raw output, host observations, result, and evidence path. Baseline
`EXP-001` may supply fixture oracles but cannot substitute for candidate evidence. A missing
entry condition is `BLOCKED`; any stop condition preserves evidence and stops the run.

## Traceability

### P1 acceptance scenarios to modules

| Scenario(s) | Primary modules |
|---|---|
| 1 positive three-run determinism | CMP-001, CMP-003, CMP-004, CMP-005, CMP-007 |
| 2 evidence resolution | CMP-002, CMP-005, CMP-007 |
| 3 report content | CMP-006, CMP-007 |
| 4 negative three-run complete zero | CMP-004, CMP-005, CMP-007 |
| 5–8 rejection/allowlist/output | CMP-001, CMP-002, CMP-007 audit |
| 9 unsupported | CMP-002, CMP-001, CMP-007 |
| 10–12 fatal/missing/timeout | CMP-003, CMP-004, CMP-001, CMP-007 |
| 13 environment vs publication | CMP-003, CMP-007, CMP-001 |
| 14 view degradation | CMP-003, CMP-006, CMP-007 |
| 15 offline/resource/concurrency | CMP-001, CMP-003 |
| 16 comprehension | CMP-006, CMP-007 |
| 17 allowlisted endpoint | CMP-005, CMP-007 |
| 18 invalid profile | CMP-002, CMP-004, CMP-001 |
| 19 inert offline HTML | CMP-007 |
| 20 outcome distinction | CMP-001, CMP-002, CMP-004, CMP-005, CMP-007 |

### FR-001 through FR-022

| FR | Modules | Principal contracts |
|---|---|---|
| FR-001 | CMP-001, CMP-002 | DC-001–DC-003 |
| FR-002 | CMP-002, CMP-003, CMP-004 inspect | DC-002, DC-004, DC-005 |
| FR-003 | CMP-001, CMP-002 | DC-001–DC-005, DC-019 |
| FR-004 | CMP-002 | DC-003 |
| FR-005 | CMP-002, CMP-004 inspect | DC-004, DC-006, DC-007 |
| FR-006 | CMP-004, CMP-005 | DC-006, DC-009, DC-010, DC-012–DC-014 |
| FR-007 | CMP-004, CMP-005, CMP-006 | DC-009, DC-013–DC-015 |
| FR-008 | CMP-004, CMP-005 | DC-009, DC-010, DC-012, DC-013 |
| FR-009 | CMP-002, CMP-005 | DC-004, DC-010–DC-013 |
| FR-010 | CMP-005 | DC-010–DC-014 |
| FR-011 | CMP-001, CMP-002, CMP-004, CMP-005, CMP-007 | DC-009, DC-014, DC-017, DC-019 |
| FR-012 | CMP-001, CMP-007 | DC-017–DC-019 |
| FR-013 | CMP-004, CMP-005 | DC-009, DC-014, DC-017 |
| FR-014 | CMP-001–CMP-005, CMP-007 | DC-005, DC-009, DC-017, DC-019 |
| FR-015 | CMP-007 | DC-016–DC-018 |
| FR-016 | CMP-005, CMP-006, CMP-007 | DC-010–DC-013, DC-015, DC-016 |
| FR-017 | CMP-005, CMP-006, CMP-007 | DC-013, DC-015–DC-017 |
| FR-018 | CMP-005, CMP-007 | DC-014, DC-016, DC-017 |
| FR-019 | CMP-003, CMP-007 | DC-008, DC-016, DC-018 |
| FR-020 | CMP-001, CMP-003, CMP-004 | DC-006, DC-008, DC-009, DC-017 |
| FR-021 | CMP-002, CMP-007 | DC-001, DC-016–DC-018 |
| FR-022 | CMP-006, CMP-007 | DC-015, DC-016 |

### CMP-001 through CMP-007 source mapping

| Component | Source directories |
|---|---|
| CMP-001 | `cmd/apk-source-sink/`, `internal/cli/`, `internal/coordinator/` |
| CMP-002 | `internal/gate/` |
| CMP-003 | `internal/supervisor/`, `profiles/isolation/` |
| CMP-004 | `internal/analysis/`, `worker/entrypoint/`, `worker/tool-bundle/` |
| CMP-005 | `internal/evidence/`, `internal/decision/` |
| CMP-006 | `internal/view/`, `worker/entrypoint/` render operation |
| CMP-007 | `internal/report/`, `internal/bundle/`, `internal/audit/`, `profiles/templates/` |

### DC-001 through DC-019 schema/producer/consumer mapping

| DC | Schema file | Producer → consumer |
|---|---|---|
| DC-001 | `contracts/scan-request-v1.schema.json` | CMP-001 → CMP-002 |
| DC-002 | `contracts/authorization-attestation-v1.schema.json` | Operator → CMP-002 |
| DC-003 | `contracts/allowed-domains-v1.schema.json` | Operator → CMP-002/CMP-005 |
| DC-004 | `contracts/artifact-manifest-v1.schema.json` | CMP-004 inspect → CMP-002/CMP-005/CMP-007 |
| DC-005 | `contracts/authorization-receipt-v1.schema.json` | CMP-002 → CMP-007 |
| DC-006 | `contracts/scan-profile-v1.schema.json` | Trusted profile → all components |
| DC-007 | `contracts/engine-capability-manifest-v1.schema.json` | Build/release → CMP-002/CMP-004 |
| DC-008 | `contracts/worker-request-v1.schema.json` | CMP-001 → CMP-003/worker |
| DC-009 | `contracts/analysis-result-v1.schema.json` | CMP-004 → CMP-005/CMP-007 |
| DC-010 | `contracts/taint-path-v1.schema.json` | CMP-005 → decision/CMP-007 |
| DC-011 | `contracts/dex-anchor-v1.schema.json` | CMP-005 → CMP-006/CMP-007 |
| DC-012 | `contracts/network-binding-evidence-v1.schema.json` | CMP-005 → decision/CMP-007 |
| DC-013 | `contracts/finding-core-v1.schema.json` | CMP-005 → CMP-007 |
| DC-014 | `contracts/explicit-empty-result-v1.schema.json` | CMP-005 → CMP-007 |
| DC-015 | `contracts/code-view-v1.schema.json` | CMP-006 → CMP-007 |
| DC-016 | `contracts/report-v1.schema.json` | CMP-007 → operator |
| DC-017 | `contracts/scan-summary-v1.schema.json` | CMP-007 → CMP-001/operator |
| DC-018 | `contracts/bundle-manifest-v1.schema.json` | CMP-007 → CMP-001/operator |
| DC-019 | `contracts/cli-event-v1.schema.json` | Components through CMP-001 → operator |

Cross-contract bounds, identities, failures, compatibility, migration, and representative
valid/invalid examples are indexed in [contracts/index.md](contracts/index.md).

### QA-001 through QA-013

| QA | Verification layer | Required evidence |
|---|---|---|
| QA-001 authorization | E2E rejection | Missing/expired/mismatch events; no scan/process/Finding |
| QA-002 isolation | Security/host probes | Effective controls, zero packets, denied escape, cleanup |
| QA-003 determinism | E2E + operational | Three-run stable Path/Evidence/Finding IDs |
| QA-004 outcome correctness | Unit/contract/E2E | Full rejection/terminal matrix; no false zero |
| QA-005 evidence integrity | Contract/E2E | 100% same-artifact refs and exact anchors |
| QA-006 publication integrity | Operational/tamper | Manifest-last, hashes/refs, interrupted invalid |
| QA-007 resource bound | E2E/security | 600 s, CPU/memory/PID/concurrency host evidence |
| QA-008 view independence | Integration/E2E | Core unchanged; fallback or correct incomplete |
| QA-009 usability | Usability | 3/3 within five minutes |
| QA-010 auditability | Operational | Required identity/state/process/file facts in all bundles |
| QA-011 supply chain | Security/release | 100% digests, SBOM/NOTICE, zero pull/network |
| QA-012 non-destructive | E2E/security/operational | Inputs/existing outputs byte-identical |
| QA-013 report safety | Security/browser | Escaped hostile strings; zero activity/external requests |

### DR-001 through DR-012 closure

| DR | Research decision / planned closure |
|---|---|
| DR-001 | R-006/R-007; `EXP-SD-001` isolation/escape/resource |
| DR-002 | R-009; `EXP-SD-002` Android 35 platform |
| DR-003 | R-009/R-010; `EXP-SD-003` authorized representative APK |
| DR-004 | R-011; `EXP-SD-004` malformed inspection |
| DR-005 | R-010; `EXP-SD-005` completion/fatal matrix |
| DR-006 | R-012/R-013; `EXP-SD-006` 3-person view/report test |
| DR-007 | R-002/R-003; `EXP-SD-007` adversarial contracts |
| DR-008 | R-014; `REV-SD-001` license/NOTICE/source review |
| DR-009 | R-006; `EXP-SD-008` effective cgroup preflight |
| DR-010 | R-005; `REV-SD-002` deployment retention review |
| DR-011 | R-011; `EXP-SD-009` support-classifier matrix |
| DR-012 | R-013; `EXP-SD-010` hostile HTML/browser observation |

### External dependency justification

| Dependency | Research | Trace target |
|---|---|---|
| Go 1.26.5 | R-001 | Trusted host implementation for all host CMPs |
| JCS module | R-002/R-003 | QA-003, DC-010–DC-014/DC-018 identities |
| JSON Schema module | R-002 | DC-001–DC-019 and QA-004/005/006 |
| Rootless Podman-compatible runtime | R-006 | CMP-003, QA-002/007/011/012 |
| Seccomp profile | R-007 | CMP-003, QA-002 |
| OpenJDK 17.0.20 | R-008 | CMP-004/CMP-006 worker runtime |
| FlowDroid 2.15.1/Soot 4.7.1 | R-008/R-010 | CMP-004, FR-006/008/013 |
| Android Platform 35 Rev 1 | R-009 | CMP-004, DR-002 |
| StubDroid summaries/fixed rule | R-009 | CMP-004/CMP-005, FR-006/008 |
| JADX 1.5.5 | R-008/R-012 | CMP-006, FR-017/022 |
| Playwright 1.60.0 + matching browser, test-only | R-013 | QA-013 |
| Syft 1.49.0, build-only | R-014 | QA-011 and legal release gate |

Acquired Playwright/browser and Syft binary artifacts are accepted only after their package
lock or signed upstream checksum material records the exact archive digest. They never enter
the product runtime.

## Complexity Tracking

No constitution violation or exception is present. The seven components are accepted logical
responsibilities inside one repository, not seven services. The two isolated worker
operations are required trust boundaries rather than horizontal product architecture.
