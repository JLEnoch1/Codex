# Data Model: Authorized APK Source–Sink Report

## Model boundaries

This model refines the ten conceptual entities in `spec.md` and maps them to the accepted
versioned contracts. It does not define database tables, remote services, or framework
objects. The only authoritative durable representation is one committed local result bundle.

All content digests use lowercase SHA-256 in `sha256:<64 hexadecimal characters>` form.
Stable semantic identities are computed from deterministic canonical JSON after excluding
run-specific fields. Contract producers must reject duplicate object keys, non-finite
numbers, unknown major versions, absolute paths, symlinks, and path traversal.

## Entities

### Scan Request

**Purpose**: Captures the proposed CLI operation before it becomes a scan.

**Fields**:

- `request_id`: run-specific identifier.
- APK, authorization, allowed-domain-policy, profile, and output references.
- `received_at`: run-specific timestamp.

**Validation**: Exactly one of each required input is present; input references are readable
regular files. The output is either absent and exclusively creatable as a directory or an
existing safely empty real directory; either form must be exclusively claimable without
following a symlink or changing pre-existing files.

**Ownership**: `CMP-001` creates `scan-request/v1`; `CMP-002` accepts or rejects it.

**Relationships**: References one proposed Authorized APK, Authorization Attestation,
Allowed Domain Policy, and scan profile. A rejected request never gains a `scan_id`.

### Authorized APK

**Purpose**: The single untrusted APK whose analysis and report retention are authorized.

**Fields**: Artifact Identity plus the verified authorization receipt reference.

**Validation**: Authorization is current, scoped, and bound to the actual APK digest before
analysis. The APK remains read-only and is never installed or executed.

**Ownership**: `CMP-002` owns authorization and supported-profile decisions; isolated
inspection produces facts but cannot authorize the APK.

**Contract mapping**: `artifact-manifest/v1`, `authorization-receipt/v1`.

### Artifact Identity

**Purpose**: Prevents evidence or reports from crossing artifact boundaries.

**Canonical fields**: APK digest and size, ordered DEX identities, signer digests, structural
facts, and inspection-producer identity.

**Validation**: Every downstream Evidence Anchor, Finding, report, and bundle root resolves
to this identity. Digest or reference mismatch fails closed.

**Ownership**: Isolated inspection produces facts; `CMP-002` validates and freezes them.

**Contract mapping**: `artifact-manifest/v1`.

### Authorization Attestation

**Purpose**: Represents the operator-provided authority to assess one APK.

**Canonical fields**: Subject, operator, purpose, artifact digest, validity interval, and
authority reference.

**Run-specific fields**: Verification time exists only in the authorization receipt.

**Validation**: Required fields, `valid_from <= verification_time < valid_until`, matching
artifact digest, and accepted scope. Missing, expired, or mismatched data rejects the request.

**Ownership**: Operator supplies `authorization-attestation/v1`; `CMP-002` produces
`authorization-receipt/v1`.

### Allowed Domain Policy

**Purpose**: Declares domains excluded from the fixed target rule.

**Canonical fields**: Sorted normalized ASCII domain names, `explicit_empty`, source digest.

**Validation**: Missing policy is invalid. An empty `domains` collection is valid only when
`explicit_empty` is true. Entries are lower-case host names without schemes, ports, paths,
wildcards, or trailing dots.

**Ownership**: Operator supplies it; `CMP-002` validates it; `CMP-005` owns matching.

**Contract mapping**: `allowed-domains/v1`.

### Scan Outcome

**Purpose**: Gives the developer one unambiguous result.

**Request-rejection fields**: Exit `2`, reason code, no `scan_id`, no Finding count.

**Accepted-scan fields**: `scan_id`, exactly one terminal state, exit code, Finding count or
`null`, failure/degradation information, and references to minimum outputs.

**Ownership**: `CMP-002` owns request rejection and `UNSUPPORTED`; `CMP-003` owns environment
failure facts; `CMP-004` owns analysis completion; `CMP-005` owns evidence completion and
Finding/empty decision; `CMP-007` owns committed-bundle truth; `CMP-001` maps committed truth
to CLI exit code.

**Contract mapping**: `scan-summary/v1`, `cli-event/v1`.

### Finding

**Purpose**: Deterministic E3 conclusion for the one fixed rule.

**Canonical fields**: Stable Finding ID, rule and policy identities, E level, confidence,
verdict, coverage, evidence references, and limitations.

**Excluded run-specific fields**: Timestamps, `request_id`, `scan_id`, process information,
resource telemetry, report wording, and readable-view output.

**Validation**: Only `CMP-005` may produce it; every evidence reference resolves; path and
network binding are complete; no partial or cross-artifact reference exists.

**Contract mapping**: `finding-core/v1`.

### Source–Sink Evidence

**Purpose**: Replayable proof from device-identifier Source through ordered propagation
nodes to a network Sink and non-allowed endpoint.

**Canonical fields**: Stable path ID, Artifact Identity, Source, ordered nodes, Sink,
completeness, producer identity, network-binding evidence, and policy result.

**Validation**: Source and Sink occur exactly once at the ends of a complete ordered path;
all node anchors resolve; endpoint-to-connection-to-stream-to-Sink binding is complete.

**Ownership**: `CMP-005`.

**Contract mapping**: `taint-path/v1`, `network-binding-evidence/v1`.

### Evidence Anchor

**Purpose**: Resolves an evidence node to an exact location in the submitted APK and DEX.

**Canonical fields**: Stable anchor ID, artifact and DEX digests, method descriptor, DEX file
offset, code-unit offset, and confidence.

**Validation**: Offsets are non-negative and within the referenced DEX; a display line
number alone is never an anchor.

**Ownership**: `CMP-005`; `CMP-006` may consume but cannot change it.

**Contract mapping**: `dex-anchor/v1`.

### Remediation Report

**Purpose**: Gives the developer offline JSON and inert HTML views of the committed outcome.

**Canonical inputs**: Validated outcome, artifact/profile identities, Finding or explicit
empty result, evidence, fixed remediation/retest template identity, limitations, and optional
non-authoritative code view.

**Validation**: Every factual statement resolves to evidence; untrusted strings are escaped;
no active or external content exists; static reachability is not called runtime
transmission; complete zero is not called APK safety.

**Ownership**: `CMP-007`.

**Contract mapping**: `report/v1`, committed by `bundle-manifest/v1`.

## Relationships

```text
Scan Request
├── Authorization Attestation ──verified against──┐
├── Allowed Domain Policy                         │
└── proposed APK ──inspection──> Artifact Identity┘

accepted request ──> Scan Outcome
                      ├── UNSUPPORTED
                      ├── INCOMPLETE
                      ├── COMPLETE_NO_TARGET_FINDING ──> explicit-empty-result/v1
                      └── COMPLETE_FINDINGS ──> Finding
                                                └── Source–Sink Evidence
                                                    └── Evidence Anchors

Scan Outcome + validated references ──> Remediation Report ──> committed bundle
```

## State transitions

### Request lifecycle

```text
REQUEST_RECEIVED
├── REQUEST_REJECTED (exit 2; no scan_id; terminal request state)
└── SCAN_ACCEPTED (scan_id allocated)
```

Authorization or required-input failure cannot transition to `SCAN_ACCEPTED`. Safe identity
inspection needed for authorization binding does not constitute Source–Sink analysis.

### Accepted scan lifecycle

```text
SCAN_ACCEPTED
  → PROFILE_CHECK
      → UNSUPPORTED
      → ANALYZING
          → COMPLETION_CHECK
              → EVIDENCING
                  → DECIDED_FINDINGS or DECIDED_EMPTY
                      → VIEWING (success or disclosed degradation)
                          → REPORTING
                              → STAGING_VALIDATED
                                  → COMMITTED
```

Any required post-acceptance step may transition to `INCOMPLETE`. Exactly one of
`COMPLETE_FINDINGS`, `COMPLETE_NO_TARGET_FINDING`, `UNSUPPORTED`, or `INCOMPLETE` is the
terminal accepted-scan state.

### Publication lifecycle

```text
OUTPUT_ELIGIBLE → OUTPUT_CLAIMED → STAGING_CREATED → FILES_WRITTEN
→ REFERENCES_VALIDATED → FILES_SYNCED → FINAL_FILES_PROMOTED_NO_REPLACE
→ TEMPORARY_CLAIM_REMOVED → BUNDLE_MANIFEST_WRITTEN_LAST
→ DIRECTORY_SYNCED → COMMITTED
```

Interrupted or invalid staging remains uncommitted. Recovery may inspect or quarantine a
scan-specific staging directory but never repairs, merges, overwrites, or automatically
deletes it.

## Invariants

1. Request rejection has no `scan_id`, no Finding, and no accepted-scan terminal state.
2. `COMPLETE_FINDINGS` has exit `0`, Finding count greater than zero, and resolvable Finding
   references.
3. `COMPLETE_NO_TARGET_FINDING` has exit `0`, Finding count exactly `0`, and a resolvable
   explicit completion proof.
4. `UNSUPPORTED` has exit `3`, Finding count `null`, and at least one support reason.
5. `INCOMPLETE` has exit `4`, Finding count `null`, and a failure class and reason.
6. Neither `UNSUPPORTED` nor `INCOMPLETE` can reference `explicit-empty-result/v1`.
7. A renderer failure changes no Finding, path, evidence, or policy identity.
8. Only a valid last-written `bundle-manifest/v1` makes a bundle committed.
9. Every bundle reference is a normalized relative regular-file path below the bundle root.
10. Existing input files and every file present before invocation remain byte-identical on
    rejection or failure. An accepted directory that was initially empty may contain only
    disclosed uncommitted claim/staging artifacts after interruption; without a valid
    last-written manifest it is never a result.
