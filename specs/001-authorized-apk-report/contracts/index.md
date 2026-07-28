# Contract Index

## Cross-contract rules

All 19 contracts are UTF-8 JSON governed by JSON Schema 2020-12. The schema files in this
directory are planning artifacts and are the source for producer/consumer contract tests.

- Parsers reject duplicate object keys before schema validation and reject non-finite
  numbers.
- `schema_version` is a fixed `<name>/v1` value. Unknown major versions fail closed as
  `INTERNAL_CONTRACT_UNSUPPORTED`, except pre-scan input contracts, which use their stated
  request-rejection code.
- Digests use `sha256:<64 lowercase hexadecimal characters>`.
- Stable IDs use the contract prefix plus the SHA-256 of RFC 8785 canonical JSON after
  removing fields explicitly marked run-specific.
- Paths are normalized relative POSIX paths. Absolute paths, empty segments, `.`, `..`,
  backslashes, NUL, and symlinks are rejected.
- Each JSON document is at most 16 MiB, nesting is at most 32, an object has at most 256
  properties, an array has at most 20,000 elements, and a string is at most 1 MiB unless a
  schema below is stricter. Producers write large raw logs or views as bounded referenced
  files, not embedded unbounded strings.
- Required fields and enum meaning do not change within `v1`. Optional additive fields are
  allowed only when consumers are specified to ignore and preserve them. Removal, semantic
  change, or decision-enum widening requires `v2` plus migration and acceptance revalidation.
- Engine, renderer, image, rule, policy, profile, platform, summary, template, and isolation
  changes update producer/profile digests even when schema major remains `v1`.
- Runtime objects, host descriptors, credentials, absolute host paths, and framework object
  graphs never cross a contract boundary.

## Catalog and representative examples

| ID | Schema | Producer → consumer | Bounds and identities | Failure | Representative valid / invalid |
|---|---|---|---|---|---|
| DC-001 | [scan-request-v1.schema.json](scan-request-v1.schema.json) | CMP-001 → CMP-002 | Five relative input/output refs; request ID and time | `INPUT_REQUEST_INVALID` | Valid: five distinct refs. Invalid: missing allowlist or absolute output. |
| DC-002 | [authorization-attestation-v1.schema.json](authorization-attestation-v1.schema.json) | Operator → CMP-002 | Subject/operator/purpose ≤256; APK digest; validity | `AUTH_REQUIRED`, `AUTH_EXPIRED`, `AUTH_ARTIFACT_MISMATCH` | Valid: current interval and matching digest. Invalid: expired or different digest. |
| DC-003 | [allowed-domains-v1.schema.json](allowed-domains-v1.schema.json) | Operator → CMP-002/CMP-005 | ≤1,024 unique normalized domains | `INPUT_ALLOWLIST_REQUIRED` | Valid: `domains:[]` with `explicit_empty:true`. Invalid: empty with false or URL entry. |
| DC-004 | [artifact-manifest-v1.schema.json](artifact-manifest-v1.schema.json) | CMP-004 inspection → CMP-002/CMP-005/CMP-007 | APK ≤profile limit; ≤16 DEX entries; producer digest | `INPUT_APK_INVALID` or `ENV_INSPECTION_UNAVAILABLE` | Valid: one DEX with hashes. Invalid: duplicate DEX path or missing signer. |
| DC-005 | [authorization-receipt-v1.schema.json](authorization-receipt-v1.schema.json) | CMP-002 → CMP-007 | Attestation/artifact digests, decision and time | `INTERNAL_AUTH_RECEIPT_INVALID` | Valid: verified receipt. Invalid: credential or absent authority ref. |
| DC-006 | [scan-profile-v1.schema.json](scan-profile-v1.schema.json) | Trusted profile bundle → all | Immutable digests and hard resource/contract bounds | `ANALYZER_PROFILE_INVALID` | Valid: all digests and limits present. Invalid: tag-only image or missing policy digest. |
| DC-007 | [engine-capability-manifest-v1.schema.json](engine-capability-manifest-v1.schema.json) | Build/release → CMP-002/CMP-004 | Supported/unsupported features; completion protocol | `ANALYZER_PROFILE_INVALID` | Valid: exact producer and schemas. Invalid: unknown completion mode. |
| DC-008 | [worker-request-v1.schema.json](worker-request-v1.schema.json) | CMP-001 → CMP-003/worker | Operation-specific mounts, deadline and outputs | `ENV_WORKER_REQUEST_INVALID` | Valid: network `NONE`, narrow mounts. Invalid: host network or writable input. |
| DC-009 | [analysis-result-v1.schema.json](analysis-result-v1.schema.json) | CMP-004 → CMP-005/CMP-007 | Exit/signal/fatal/completion plus producer/profile | `ANALYZER_RESULT_INVALID` | Valid: `EMPTY` with proof. Invalid: `EMPTY` without proof or fatal status. |
| DC-010 | [taint-path-v1.schema.json](taint-path-v1.schema.json) | CMP-005 → decision/CMP-007 | 2–20,000 ordered nodes and one artifact | `EVIDENCE_REF_INVALID` | Valid: complete Source…Sink path. Invalid: unresolved or cross-artifact node. |
| DC-011 | [dex-anchor-v1.schema.json](dex-anchor-v1.schema.json) | CMP-005 → CMP-006/CMP-007 | Method and non-negative file/code-unit offsets | `EVIDENCE_ANCHOR_UNRESOLVED` | Valid: DEX digest plus offsets. Invalid: display line only. |
| DC-012 | [network-binding-evidence-v1.schema.json](network-binding-evidence-v1.schema.json) | CMP-005 → decision/CMP-007 | Endpoint/connection/stream/Sink/policy chain | `EVIDENCE_NETWORK_BINDING_INCOMPLETE` | Valid: all four refs and `NOT_ALLOWED`. Invalid: missing stream binding. |
| DC-013 | [finding-core-v1.schema.json](finding-core-v1.schema.json) | CMP-005 → CMP-007 | Kernel producer, E3, evidence refs, canonical ID | `EVIDENCE_REF_INVALID` | Valid: E3 with path/anchor/binding refs. Invalid: renderer producer. |
| DC-014 | [explicit-empty-result-v1.schema.json](explicit-empty-result-v1.schema.json) | CMP-005 → CMP-007 | Count fixed to zero plus completion proof | `ANALYZER_RESULT_MISSING` | Valid: complete proof and optional exclusions. Invalid: unsupported/incomplete state. |
| DC-015 | [code-view-v1.schema.json](code-view-v1.schema.json) | CMP-006 → CMP-007 | Referenced method/anchors/content ≤4 MiB | `RENDER_READABLE_VIEW_FAILED` | Valid: mapped non-authoritative view. Invalid: claims Finding authority. |
| DC-016 | [report-v1.schema.json](report-v1.schema.json) | CMP-007 → operator | Outcome, identity, evidence, remediation/retest/limits | `INTERNAL_REPORT_INVALID` | Valid: all refs and fixed template digest. Invalid: missing limitations or broken ref. |
| DC-017 | [scan-summary-v1.schema.json](scan-summary-v1.schema.json) | CMP-007 → CMP-001/operator | Exact state/count/exit mapping | `INTERNAL_REPORT_INVALID` | Valid: incomplete/count null/exit 4. Invalid: unsupported/count 0. |
| DC-018 | [bundle-manifest-v1.schema.json](bundle-manifest-v1.schema.json) | CMP-007 → CMP-001/operator | ≤4,096 relative regular files with size/hash | `INTERNAL_PUBLICATION_FAILED` | Valid: last-written committed index. Invalid: traversal, symlink, or hash mismatch. |
| DC-019 | [cli-event-v1.schema.json](cli-event-v1.schema.json) | Components via CMP-001 → operator | Monotonic sequence, phase, time, optional IDs | `INTERNAL_EVENT_INVALID` | Valid: ordered event. Invalid: scan ID on pre-scan rejection or unknown state. |

The examples above are semantic test oracles. Phase 2 tasks must materialize representative
valid and invalid JSON fixtures for every row without changing these rules.
