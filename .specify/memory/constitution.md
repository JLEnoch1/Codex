<!--
Sync Impact Report
- Version change: template (unratified) → 1.0.0
- Modified principles:
  - Placeholder Principle 1 → I. Authorized Inputs Only
  - Placeholder Principle 2 → II. Deterministic Decision Authority
  - Placeholder Principle 3 → III. Honest Outcomes and Evidence Integrity
  - Placeholder Principle 4 → IV. Least-Privilege Offline Containment
  - Placeholder Principle 5 → V. Versioned Contracts and Reproducibility
  - Added Principle 6 → VI. Thin Vertical Slices and Evidence-First Change
- Added sections:
  - Security and Operational Constraints
  - Development Workflow and Quality Gates
- Removed sections: none
- Templates:
  - ✅ updated: .specify/templates/plan-template.md
  - ✅ updated: .specify/templates/spec-template.md
  - ✅ updated: .specify/templates/tasks-template.md
  - ✅ reviewed: .specify/templates/checklist-template.md (no update required)
  - ✅ reviewed: .specify/templates/commands/ (directory absent; no command files)
- Runtime guidance:
  - ✅ reviewed: AGENTS.md (already directs agents to the accepted current plan)
  - ✅ reviewed: README.md and docs/quickstart.md (absent)
- Authoritative sources:
  - outputs/01_product_brief.md
  - outputs/03_system_design.md
  - outputs/04_acceptance_plan.md
  - outputs/decision_log.md (accepted decisions only)
- Deferred items: none
-->
# APK Source–Sink Constitution

## Core Principles

### I. Authorized Inputs Only

**Rationale**: Artifact analysis without current, artifact-bound authorization violates the
product boundary and can expose untrusted or third-party material to processing.

**Mandatory rules**:

- Source–Sink analysis MUST NOT begin unless authorization is valid, unexpired, within
  scope, and bound to the actual APK identity.
- The gate MUST compare the authorization binding with a streaming digest of the submitted
  artifact. Pre-authorization work MUST be limited to safe identity extraction needed for
  that comparison.
- A missing, expired, malformed, out-of-scope, or identity-mismatched authorization MUST
  reject the request before a scan or Finding is created.
- The resulting audit evidence MUST identify the authorization authority/reference,
  authorization digest, artifact digest, decision, and decision time without copying
  unnecessary credentials or personal data.

**Verification**: Contract and end-to-end tests MUST cover valid, absent, expired,
out-of-scope, and digest-mismatched authorization and prove that rejected requests start no
analysis process and create no scan or Finding.

**Exceptions**: No implementation exception may bypass or weaken the authorization gate.
A product-scope amendment approved under Governance is required before this boundary can
change.

### II. Deterministic Decision Authority

**Rationale**: Facts and readable views are useful inputs, but only a stable policy kernel
can make Findings repeatable, reviewable, and independent of probabilistic or presentation
behavior.

**Mandatory rules**:

- Analysis engines may produce facts, and renderers or probabilistic systems may produce
  views or advice, but they MUST NOT independently create, suppress, reclassify, or mutate a
  Finding or terminal outcome.
- Findings and terminal outcomes MUST be produced by deterministic, versioned policy over
  validated, versioned evidence contracts.
- Runtime telemetry, display text, timestamps, run identifiers, and renderer output MUST
  NOT affect canonical Finding identity.
- A producer whose decision role or determinism cannot be verified MUST be rejected at the
  relevant trust boundary; it MUST NOT be accepted through silent compatibility fallback.

**Verification**: Tests MUST replay identical semantic inputs at least three times, compare
canonical Finding and evidence identities, inject renderer failure, and attempt output from
an unauthorized producer. Expected stable identities MUST match and unauthorized influence
MUST be rejected.

**Exceptions**: A temporary exception may change a non-authoritative view only. Changing
Finding or terminal-outcome authority requires a constitution amendment, decision-log entry,
migration impact analysis, and full acceptance revalidation.

### III. Honest Outcomes and Evidence Integrity

**Rationale**: A complete zero-result is a positive claim about analysis completion.
Conflating it with failure, timeout, unsupported input, or missing evidence creates a false
safety signal.

**Mandatory rules**:

- `COMPLETE_FINDINGS`, `COMPLETE_NO_TARGET_FINDING`, `UNSUPPORTED`, and `INCOMPLETE`
  MUST remain mutually exclusive and user distinguishable.
- Failure, timeout, abnormal termination, invalid configuration, unresolved evidence, or
  missing completion proof MUST NOT be represented as zero Findings.
- `UNSUPPORTED` and `INCOMPLETE` MUST carry unknown Finding count and explicit reason
  evidence; a complete zero-result MUST include positive, validated completion proof.
- Every Finding and complete-zero conclusion MUST resolve through validated references to
  one artifact identity, its DEX identity, the executed profile, and replayable
  Source–Sink or completion evidence.
- Readable views and advice MUST be labeled non-authoritative and MUST NOT overstate static
  reachability as runtime execution or claim whole-APK safety.

**Verification**: The acceptance suite MUST include success-with-findings, complete zero,
unsupported, fatal-exit, timeout, missing-result, malformed-reference, and view-failure
fixtures. It MUST resolve every conclusion reference and prove that no incomplete case
publishes a zero count.

**Exceptions**: Presentation wording may receive a documented, time-bounded exception only
if outcome identity and evidence remain unambiguous. Outcome semantics, completion proof,
and evidence resolution cannot be waived by an ordinary implementation exception.

### IV. Least-Privilege Offline Containment

**Rationale**: APKs, parsers, analysis engines, and renderers are compromise-assumed inputs
and tools; host-enforced isolation limits damage without expanding the product into dynamic
analysis.

**Mandatory rules**:

- Untrusted APK processing MUST run without external network, credentials, proxy settings,
  runtime or agent sockets, host devices, the host home, the source repository, or broad
  host mounts.
- Workers MUST be rootless and single-use, drop all capabilities, prohibit privilege
  escalation, use a read-only root, allow only narrow read-only inputs and a scan-specific
  output mount, and apply enforced process, CPU, memory, storage, and wall-clock limits.
- The resolved isolation configuration MUST be verified before processing; inability to
  establish a mandatory control MUST reject the request or produce `INCOMPLETE`, never a
  weaker transparent fallback.
- The APK MUST NOT be installed or executed. Analysis remains static and offline.
- Isolation evidence MUST be independently observable from the host and MUST include
  effective identity, privileges, mounts, network, limits, policy identities, probe
  results, and post-run cleanup.

**Verification**: Security acceptance MUST exercise network, credential, socket, mount,
filesystem-write, device, privilege, namespace, resource-exhaustion, and cleanup probes,
with host-side evidence showing zero external packets and no surviving worker resources.

**Exceptions**: Authorization, offline operation, credential/socket exclusion, and the
minimum isolation boundary cannot be waived through an ordinary implementation exception.
Changing them requires a constitution amendment and product security approval.

### V. Versioned Contracts and Reproducibility

**Rationale**: Explicit contracts and content identities make cross-boundary behavior
auditable and keep results reproducible when tools or configuration change.

**Mandatory rules**:

- Every cross-boundary data object MUST use an explicit schema version, required fields,
  size bounds, producer identity, and deterministic unknown-version failure behavior.
- Executed tools, images, adapters, rules, policies, configurations, profiles, platforms,
  summaries, renderers, templates, and isolation policies MUST be identified by immutable
  content digest; a mutable tag or version string alone is insufficient.
- Canonicalization and stable-identity algorithms MUST be specified and tested. Semantic
  input changes MUST change the appropriate result identity.
- Published bundles MUST be staged, reference-validated, indexed by digest, committed
  atomically, self-verifying, and non-overwriting. Existing inputs and result directories
  MUST remain byte-identical on rejection or failure.
- Contract or producer changes MUST declare compatibility and migration impact; silent
  coercion or downgrade is forbidden.

**Verification**: Contract tests MUST cover round-trip, missing fields, unknown versions,
size limits, digest mismatch, canonicalization, and reference integrity. Publication tests
MUST verify atomic commit, manifest hashes, replay stability, and refusal to overwrite.

**Exceptions**: A time-bounded exception may add a parallel, versioned adapter while
preserving the authoritative contract and migration path. Digest identity, reference
validation, atomic publication, and non-overwrite behavior cannot be waived.

### VI. Thin Vertical Slices and Evidence-First Change

**Rationale**: The accepted vertical slice is the shortest path to product evidence.
Untraced architecture and document-only confidence increase complexity without proving
user value or safety.

**Mandatory rules**:

- Implementation MUST advance an accepted scenario, acceptance criterion, or measurable
  quality attribute in the current vertical slice.
- Every new component, service, abstraction, dependency, or persistence mechanism MUST
  trace to that accepted need and record why the existing simpler structure is insufficient.
- Feasibility, security, performance, quality, and product-acceptance claims MUST cite
  replayable execution evidence. A design, declaration, mock-only result, or `EXP-001`
  baseline MUST NOT be treated as product acceptance evidence.
- Unverified assumptions MUST remain explicitly unverified until their stated test passes.
- Scope MUST NOT introduce dynamic analysis, LLM adjudication, Native analysis,
  multi-tenancy, graph databases, or automated remediation without a separately accepted
  product-scope amendment and vertical slice.

**Verification**: Spec, plan, and task reviews MUST map work to accepted scenarios and
criteria. Implementation review MUST link each claimed gate to test commands, immutable
inputs, raw evidence paths, and results from the required environment.

**Exceptions**: Exploratory work may be approved with an owner, isolated scope, expiry,
budget, and an explicit prohibition on representing its output as accepted product evidence.
It MUST NOT silently enter the implementation baseline.

## Security and Operational Constraints

- The accepted current Product Brief, System Design, Acceptance Plan, and accepted entries
  in the decision log define the present product boundary. Historical wide-scope documents
  are context only and MUST NOT become requirements without a recorded amendment.
- The system MUST remain local or controlled-internal, single-tenant, static, offline during
  scanning, and non-destructive. It MUST NOT transmit APK content to external services.
- Runtime limits, contract bounds, output permissions, retention controls, and audit
  evidence MUST be explicit in the applicable plan and verified before release.
- Logs and reports MUST exclude secrets, credentials, raw authorization documents,
  uncontrolled environment dumps, and active external content. Untrusted strings MUST be
  escaped, and offline reports MUST make zero network requests.
- Exact tool or runtime versions belong in digest-pinned implementation profiles, not in
  this constitution. A profile change MUST trigger the identity and regression rules above.
- Stop conditions in the accepted Acceptance Plan are binding. A blocked or failed
  criterion MUST NOT be reported as passed, and there is no partial-pass substitute.

## Development Workflow and Quality Gates

1. **Specification**: Each spec MUST state authorization preconditions, artifact identity,
   supported and excluded scope, all applicable terminal outcomes, evidence expectations,
   and measurable acceptance criteria. Assumptions MUST be labeled and assigned validation.
2. **Plan**: Before research and again after design, the plan MUST pass a Constitution Check
   covering decision authority, outcome integrity, containment, contracts and identities,
   non-destructive publication, slice traceability, and evidence ownership. Any justified
   complexity MUST identify an approver and expiry.
3. **Tasks**: Tasks MUST include executable contract, negative-path, security, replay,
   publication, and acceptance-evidence work required by the plan. Mandatory gates are not
   optional testing. Each task MUST name its requirement or criterion and expected evidence.
4. **Implementation**: Tests and probes MUST be run in the environment required by the
   acceptance criterion. Results MUST record the build/profile digest, run identity,
   command, timestamp, outcome, and raw evidence path.
5. **Review and release**: Reviewers MUST reject unresolved constitution violations, broken
   traceability, unsupported acceptance claims, missing negative-path evidence, or any
   weakening of authorization or isolation. Release requires every in-scope mandatory gate
   to be `PASS`; `FAIL`, `BLOCKED`, or missing evidence stops release.

## Governance

- This constitution governs specifications, plans, tasks, implementation, review, and
  release. If it conflicts with a lower-level artifact, the constitution prevails. Product
  boundaries remain owned by accepted product decisions; a conflict MUST stop work and be
  resolved through amendment rather than silently reinterpreted.
- An amendment requires a written proposal, approval by the product owner and the owners
  affected by the change, and product security approval for authorization, trust, isolation,
  evidence, or privacy changes. The accepted amendment MUST be recorded in
  `outputs/decision_log.md`.
- Every amendment MUST include affected principles and artifacts, migration and
  compatibility impact, required evidence and revalidation, rollout or rollback treatment,
  and the effective date.
- Constitution versions follow semantic versioning: MAJOR for removal or incompatible
  redefinition of a principle or governance guarantee; MINOR for a new principle/section or
  materially expanded mandatory guidance; PATCH for non-semantic clarification or wording.
- Compliance MUST be reviewed and recorded during specification, planning, task generation,
  implementation review, and release. Review evidence MUST identify each applicable rule as
  satisfied, violated, or not applicable with rationale.
- An ordinary exception MUST name its owner, exact rule and scope, reason, compensating
  controls, required evidence, approval, start date, expiry, and closure criteria. Exceptions
  MUST be narrow, time-bounded, visible in the plan and decision log, and re-reviewed before
  expiry. Expired or unevidenced exceptions are violations.
- Ordinary implementation exceptions MUST NOT waive valid artifact-bound authorization or
  the minimum offline isolation boundary. Such a change requires a constitution amendment,
  affected-owner approval, migration analysis, and new acceptance evidence before use.

**Version**: 1.0.0 | **Ratified**: 2026-07-27 | **Last Amended**: 2026-07-27
