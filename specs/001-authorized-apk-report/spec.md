# Feature Specification: Authorized APK Source–Sink Report

**Feature Branch**: `001-authorized-apk-report`

**Created**: 2026-07-27

**Status**: Draft

**Input**: Define the first accepted vertical slice in which an Android developer scans an
explicitly authorized APK through a local CLI and receives a deterministic, evidence-backed
remediation report for device identifier data flowing to a network domain absent from the
operator-provided allowlist.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Scan an authorized APK and obtain a trustworthy remediation outcome (Priority: P1)

An Android application developer who owns or is explicitly authorized to assess an APK
submits the APK, its authorization attestation, an explicit allowed-domain policy, a scan
profile, and a new empty output location through a local CLI. The developer receives one
unambiguous result: request rejection before analysis, an unsupported accepted request, an
incomplete accepted scan, a complete result with Findings, or a complete result with no
target Finding.

For a complete positive result, the developer can determine which device identifier reaches
which non-allowed network endpoint, follow the complete Source–Sink proof back to exact
locations in the submitted APK and DEX, understand the affected behavior through a
non-authoritative readable view, apply the report's remediation guidance, and know the exact
condition for a successful retest. For a complete negative result, the developer learns only
that the fixed target rule was not found; the result never claims the APK is safe.

**Why this priority**: This is the single accepted vertical slice and the minimum complete
user-value loop. It combines authorization, trustworthy analysis status, replayable proof,
remediation guidance, and retest meaning without requiring the developer to understand the
analysis implementation.

**Independent Test**: Submit the accepted positive, negative, rejected, unsupported,
incomplete, degraded-view, and allowlisted-endpoint cases through the local CLI. Verify the
observable exit code, outcome, Finding count, report content, reference resolution, stable
identities, non-overwrite behavior, and developer comprehension without using any future
feature.

**Source capabilities exercised**: `CAP-001`, `CAP-002`, `CAP-003`, `CAP-004`, `CAP-005`,
`CAP-006`, `CAP-007`.

**Acceptance Scenarios**:

1. **Given** the fixed positive APK, matching current authorization, an explicit allowlist
   that does not contain the target endpoint, a valid scan profile, and a new empty output
   location, **When** the developer runs the CLI three times using a new empty output
   location each time, **Then** every run exits `0` as `COMPLETE_FINDINGS`, produces exactly
   one deterministic E3 Finding, and has identical Finding, path, evidence, and canonical
   Finding Core identities across the three runs. (`VS-AC-001`; `PB-AC-003`,
   `PB-AC-006`)
2. **Given** any complete positive result, **When** the developer follows its evidence
   references, **Then** the report identifies the submitted APK, DEX, signer, rule, and scan
   profile; every required Source, propagation, and Sink node resolves to an exact anchor in
   that APK and DEX; and the Source–Sink path and non-allowed endpoint binding are complete.
   (`VS-AC-002`; `PB-AC-002`, `PB-AC-005`, `PB-AC-008`)
3. **Given** a complete positive result, **When** the developer opens its JSON and HTML
   reports offline, **Then** both formats state the issue, impact, proof, affected behavior
   and location, remediation, retest condition, and limitations; all references resolve;
   and the report states that static reachability does not prove runtime transmission.
   (`VS-AC-003`; `PB-AC-008`)
4. **Given** the fixed negative APK and trustworthy completion evidence, **When** the
   developer runs the CLI three times, **Then** every run exits `0` as
   `COMPLETE_NO_TARGET_FINDING` with Finding count `0`, and each report says only that the
   fixed target rule was not found and does not claim that the APK is safe.
   (`VS-AC-004`; `PB-AC-004`, `PB-AC-007`)
5. **Given** the positive APK without an authorization attestation, **When** the developer
   submits the request, **Then** it exits `2` with a stable missing-authorization reason, no
   scan is created, core analysis does not start, and no Finding is produced.
   (`VS-AC-005`; `PB-AC-001`)
6. **Given** the positive APK and an authorization attestation bound to a different APK,
   **When** the developer submits the request, **Then** it exits `2` with an artifact-mismatch
   reason, no scan is created, core analysis does not start, no Finding is produced, and the
   actual submitted artifact identity is available for diagnosis. (`VS-AC-006`;
   `PB-AC-001`, `PB-AC-002`)
7. **Given** either no allowlist input or a purported empty allowlist that was not explicitly
   confirmed, **When** the developer submits the request, **Then** it exits `2` before scan
   creation and reports that an explicit allowed-domain policy is required; **Given** an
   explicitly confirmed empty allowlist, **When** all other request inputs are valid,
   **Then** the request may be accepted. (`VS-AC-007`)
8. **Given** a requested output location containing an existing file, **When** the developer
   submits the request, **Then** it exits `2`, creates no scan, and leaves every existing
   input and output byte unchanged. (`VS-AC-008`)
9. **Given** an authorized APK outside the intentionally narrow supported profile, **When**
   the request is accepted and its profile is evaluated, **Then** the CLI exits `3` as
   `UNSUPPORTED`, reports Finding count `null` and at least one uncovered characteristic,
   and makes no zero-Finding or safety claim. (`VS-AC-009`; `PB-AC-012`)
10. **Given** an accepted scan whose analyzer process exits `0` while also reporting a fatal
    condition, **When** completion is evaluated, **Then** the CLI exits `4` as `INCOMPLETE`
    with Finding count `null` and a reason distinguishing the fatal analysis condition from
    successful completion. (`VS-AC-010`; `PB-AC-007`)
11. **Given** two accepted scans with no result payload, one with trustworthy evidence that
    analysis completed with no target path and one without that evidence, **When** completion
    is evaluated, **Then** the first exits `0` as `COMPLETE_NO_TARGET_FINDING` with count `0`
    and the second exits `4` as `INCOMPLETE` with count `null` and a missing-result reason.
    (`VS-AC-011`; `PB-AC-004`, `PB-AC-007`)
12. **Given** an accepted scan that exceeds the accepted ten-minute user wait limit, **When**
    the limit expires, **Then** analysis is stopped and the CLI exits `4` as `INCOMPLETE`
    with Finding count `null`, a timeout reason, and no published Finding.
    (`VS-AC-012`; `PB-AC-007`, `PB-AC-010`)
13. **Given** one accepted scan that cannot continue because its required execution
    environment fails and another whose otherwise completed result cannot be validated or
    published by the product, **When** each terminates, **Then** both exit `4` as
    `INCOMPLETE` with Finding count `null`, but the outcomes distinguish environment failure
    from product-internal publication failure using different stable reasons.
    (`VS-AC-013`; `PB-AC-007`)
14. **Given** a complete positive Finding and a failure producing its preferred readable
    view, **When** the report is completed, **Then** it remains `COMPLETE_FINDINGS`; the
    Finding identity, canonical Core, and E3 result remain unchanged; and the report discloses
    degradation and provides a readable evidence fallback. (`VS-AC-014`; `PB-AC-009`)
15. **Given** the fixed positive APK and the accepted scan profile, **When** a supported scan
    runs, **Then** it performs no external network access, processes no concurrent second
    APK, and completes within the accepted ten-minute user wait limit.
    (`VS-AC-015`; `PB-AC-010`)
16. **Given** three target Android developers who did not participate in the feature design
    and the same complete positive report, **When** each independently reads the report for
    at most five minutes, **Then** all three correctly identify the sensitive data, Source
    and Sink location, behavior to remediate, and retest pass condition.
    (`VS-AC-016`; `PB-AC-011`)
17. **Given** the positive APK and an explicit allowlist containing the target endpoint,
    **When** the developer runs the CLI, **Then** it exits `0` as
    `COMPLETE_NO_TARGET_FINDING` with Finding count `0`, explains that the endpoint was
    excluded by operator policy, and does not claim that the APK is safe.
    (`VS-AC-017`; `PB-AC-004`)
18. **Given** a scan profile that is present but invalid or whose required identities cannot
    be resolved, **When** the accepted scan evaluates the profile, **Then** it exits `4` as
    `INCOMPLETE` with Finding count `null`, reports an invalid-profile reason, and does not
    substitute an unrecorded default profile. (`VS-AC-018`; `PB-AC-007`)
19. **Given** any complete offline HTML report containing untrusted APK-derived text,
    **When** the developer opens it without network access, **Then** the content remains
    inert and the report initiates no external network request. (`PB-AC-008`,
    `PB-AC-010`)
20. **Given** any rejected, unsupported, incomplete, or complete request, **When** the
    developer examines the CLI result, **Then** request rejection is visibly distinct from
    all accepted-scan outcomes; each accepted scan has exactly one terminal state; and exit
    code `0` means only that analysis completed, never that the APK is safe.
    (`PB-AC-007`, `PB-AC-012`; `VS-AC-004`, `VS-AC-005`, `VS-AC-009`–`VS-AC-013`)

### Edge Cases

- A request that fails authorization or input validation is never accepted: exit `2`, no
  scan identity, no core analysis, and no Finding.
- An accepted APK whose characteristics are outside or uncertain against the supported
  profile is `UNSUPPORTED`: exit `3`, Finding count `null`, and no safety conclusion.
- An accepted scan lacking trustworthy completion evidence is `INCOMPLETE`: exit `4`,
  Finding count `null`, even if its process exit code is `0` or its result payload is absent.
- Only an accepted scan with trustworthy positive completion evidence may report
  `COMPLETE_NO_TARGET_FINDING`: exit `0`, Finding count `0`, limited to the fixed rule.
- An expired authorization is treated like missing or mismatched authorization and is
  rejected before analysis.
- A missing allowlist and an explicitly confirmed empty allowlist have different meanings;
  only the latter is a valid policy input.
- A non-empty, unsafe, or unusable output location causes rejection without overwriting,
  merging, deleting, or changing existing content.
- A failure of the readable view is degradation only when authoritative evidence and both
  required report formats remain complete; otherwise the accepted scan is `INCOMPLETE`.
- Evidence that resolves to another APK, DEX, or scan profile invalidates the conclusion
  rather than producing a partial Finding.
- A policy change that adds the target endpoint to the allowlist may yield a complete
  zero-target result, but does not establish whole-APK safety.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The CLI MUST require exactly one APK, one authorization attestation, one
  explicitly supplied allowed-domain policy, one scan profile, and one new or empty output
  location for a scan request.  
  **Trace**: `CAP-001`, `CAP-002`, `CAP-007`; `VS-AC-005`, `VS-AC-007`, `VS-AC-008`.
- **FR-002**: The system MUST establish the submitted APK's artifact identity and validate
  that authorization is current, in scope, and bound to that identity before creating a scan
  or starting core analysis.  
  **Trace**: `CAP-001`; `PB-AC-001`, `PB-AC-002`; `VS-AC-005`, `VS-AC-006`.
- **FR-003**: The system MUST reject a request with exit code `2` when required input is
  missing or invalid, authorization is missing, expired, or mismatched, or the output
  location is not safely empty; rejection MUST create no scan, start no core analysis,
  produce no Finding, state a stable reason, and preserve all existing inputs and outputs.  
  **Trace**: `CAP-001`, `CAP-007`; `PB-AC-001`; `VS-AC-005`–`VS-AC-008`.
- **FR-004**: The allowed-domain policy MUST distinguish a missing policy from an explicitly
  confirmed empty allowlist; the former MUST be rejected and the latter MUST be eligible for
  an accepted scan.  
  **Trace**: `CAP-001`, `CAP-002`; `VS-AC-007`.
- **FR-005**: After request acceptance, the system MUST determine whether the APK and target
  behavior are within the intentionally narrow supported profile before issuing a complete
  result.  
  **Trace**: `CAP-001`, `CAP-002`, `CAP-004`; `PB-AC-012`; `VS-AC-009`.
- **FR-006**: The system MUST evaluate exactly the fixed rule in which device identifier data
  reaches a network domain absent from the operator-provided allowlist, and MUST NOT treat
  other vulnerability families as part of this feature.  
  **Trace**: `CAP-002`; `PB-AC-003`, `PB-AC-004`; `VS-AC-001`, `VS-AC-004`,
  `VS-AC-017`.
- **FR-007**: Only deterministic, versioned policy over complete validated evidence MUST
  create, suppress, or identify an E3 Finding or terminal outcome; readable views,
  presentation text, runtime telemetry, and probabilistic output MUST NOT alter that
  decision.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-006`, `PB-AC-009`; `VS-AC-001`,
  `VS-AC-014`.
- **FR-008**: A positive result MUST include a complete Source–Sink path from the device
  identifier Source through every required propagation node to the network Sink and MUST
  include deterministic evidence that binds the Sink to a domain absent from the explicit
  allowlist.  
  **Trace**: `CAP-002`, `CAP-003`, `CAP-004`; `PB-AC-003`, `PB-AC-005`;
  `VS-AC-001`, `VS-AC-002`.
- **FR-009**: Every required Source, propagation, and Sink node MUST include an exact
  Evidence Anchor that resolves to the submitted APK and DEX, and every conclusion reference
  MUST resolve without crossing artifact identities.  
  **Trace**: `CAP-001`, `CAP-003`, `CAP-005`, `CAP-007`; `PB-AC-002`,
  `PB-AC-005`; `VS-AC-002`.
- **FR-010**: Repeated scans with identical semantic APK, authorization scope, allowlist,
  rule, and scan-profile inputs MUST produce identical Finding, path, evidence, and canonical
  Finding Core identities while allowing run-specific and scan-specific identities to
  differ.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-006`; `VS-AC-001`.
- **FR-011**: Every accepted scan MUST terminate in exactly one of
  `COMPLETE_FINDINGS`, `COMPLETE_NO_TARGET_FINDING`, `UNSUPPORTED`, or `INCOMPLETE`;
  request rejection MUST remain outside those four scan outcomes.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-007`, `PB-AC-012`; `VS-AC-004`,
  `VS-AC-005`, `VS-AC-009`–`VS-AC-013`.
- **FR-012**: The CLI MUST use exit `0` with a positive Finding count for
  `COMPLETE_FINDINGS`, exit `0` with count `0` for `COMPLETE_NO_TARGET_FINDING`, exit `3`
  with count `null` for `UNSUPPORTED`, and exit `4` with count `null` for `INCOMPLETE`;
  exit `0` MUST mean only that the scan completed and MUST NOT mean that the APK is safe.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-004`, `PB-AC-007`, `PB-AC-012`;
  `VS-AC-001`, `VS-AC-004`, `VS-AC-009`–`VS-AC-013`, `VS-AC-017`,
  `VS-AC-018`.
- **FR-013**: A complete zero-target outcome MUST require trustworthy evidence that analysis
  completed and found no path satisfying the fixed rule; failure, timeout, fatal output,
  missing completion evidence, unsupported characteristics, or unresolved evidence MUST NOT
  be presented as zero Findings.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-004`, `PB-AC-007`, `PB-AC-012`;
  `VS-AC-004`, `VS-AC-009`–`VS-AC-013`, `VS-AC-017`, `VS-AC-018`.
- **FR-014**: `UNSUPPORTED`, `INCOMPLETE`, and request-rejection results MUST report a stable,
  user-visible reason; incomplete outcomes MUST distinguish environment, analysis, and
  product-internal publication failures.  
  **Trace**: `CAP-004`, `CAP-007`; `PB-AC-007`, `PB-AC-012`; `VS-AC-005`–`VS-AC-013`,
  `VS-AC-018`.
- **FR-015**: The system MUST provide both offline JSON and HTML Remediation Reports for
  accepted scans, and each report MUST state the outcome, scope, artifact and profile
  identities, evidence or completion basis, limitations, and resolvable references
  appropriate to that outcome.  
  **Trace**: `CAP-005`, `CAP-006`, `CAP-007`; `PB-AC-002`, `PB-AC-008`;
  `VS-AC-002`, `VS-AC-003`.
- **FR-016**: A positive Remediation Report MUST describe the sensitive data and impact,
  show the Source–Sink proof and affected location, provide a non-authoritative readable
  view or evidence-based fallback, state actionable remediation and exact retest conditions,
  and disclose that static reachability does not prove runtime transmission.  
  **Trace**: `CAP-003`, `CAP-005`, `CAP-006`; `PB-AC-005`, `PB-AC-008`,
  `PB-AC-011`; `VS-AC-002`, `VS-AC-003`, `VS-AC-016`.
- **FR-017**: Failure of the preferred readable view MUST NOT change an already valid
  Finding; the report MUST disclose the degradation and provide an evidence-based fallback,
  or the scan MUST become `INCOMPLETE` if a trustworthy minimum report cannot be produced.  
  **Trace**: `CAP-004`, `CAP-005`; `PB-AC-009`; `VS-AC-014`.
- **FR-018**: A complete negative or allowlisted-endpoint report MUST state only that the
  fixed target rule was not found or was excluded by the supplied policy and MUST NOT claim
  that the APK is safe.  
  **Trace**: `CAP-002`, `CAP-004`, `CAP-006`; `PB-AC-004`; `VS-AC-004`,
  `VS-AC-017`.
- **FR-019**: Static APK processing and offline reports MUST make no external network
  request, MUST NOT install or execute the APK, and MUST NOT use real business credentials
  or side-effecting validation.  
  **Trace**: `CAP-007`; `PB-AC-010`; `VS-AC-015`.
- **FR-020**: A supported-fixture scan MUST complete within ten minutes, process only one APK
  at a time, and return `INCOMPLETE` rather than a zero-target result when the time limit or
  a required operating boundary prevents completion.  
  **Trace**: `CAP-007`; `PB-AC-007`, `PB-AC-010`; `VS-AC-012`, `VS-AC-015`.
- **FR-021**: Publication MUST preserve the submitted APK, authorization, allowlist, scan
  profile, and all pre-existing output content byte-for-byte; it MUST NOT overwrite, merge,
  delete, or present a partially validated report as complete.  
  **Trace**: `CAP-007`; `VS-AC-008`, `VS-AC-013`.
- **FR-022**: The report MUST enable a target Android developer without security-analysis
  expertise to identify the sensitive data, Source and Sink location, behavior to change,
  and retest pass condition within five minutes.  
  **Trace**: `CAP-003`, `CAP-005`, `CAP-006`; `PB-AC-011`; `VS-AC-016`.

### Constitution Alignment *(mandatory)*

- **Authorization and identity**: Authorization is a non-waivable pre-analysis gate and is
  current, scoped, and bound to the actual submitted APK identity. Rejection creates no scan
  or Finding.
- **Outcome integrity**: Request rejection and the four accepted-scan outcomes remain
  distinct. Complete-zero requires positive completion evidence; unsupported, incomplete,
  failed, and timed-out work never becomes zero Findings.
- **Decision authority**: Deterministic, versioned policy over validated evidence is the only
  Finding and outcome authority. Readable views, presentation, telemetry, and probabilistic
  output are non-authoritative.
- **Security boundary**: Processing is local, static, single-user, single-tenant, offline,
  resource-bounded, non-destructive, and externally verifiable. APKs are not installed or
  executed and real credentials are not used.
- **Contracts and publication**: User-visible identities and references are versioned,
  replayable, and resolvable. Published reports are complete, self-consistent, and
  non-overwriting; implementation-level schema and publication choices are deferred to Plan.
- **Accepted slice and exclusions**: All seven accepted capabilities are exercised by the
  one P1 journey. No dynamic analysis, LLM adjudication, Native or cross-language analysis,
  multi-tenant service, graph/search platform, or automated source change is introduced.

### Key Entities

- **Scan Request**: The developer's proposed local scan, consisting conceptually of the APK,
  authorization, allowed-domain policy, scan profile, and output location before acceptance.
- **Authorized APK**: The single submitted APK whose assessment and report retention are
  covered by a current, scoped authorization attestation.
- **Artifact Identity**: Replayable identity of the submitted APK, its DEX content, signer,
  and semantically relevant scan inputs, used to prevent cross-artifact evidence.
- **Authorization Attestation**: Auditable statement of owner or authority, operator, scope,
  purpose, validity period, and binding to the submitted Artifact Identity.
- **Allowed Domain Policy**: Operator-provided explicit set of network domains approved for
  the scan; an explicitly confirmed empty set is valid and differs from a missing policy.
- **Scan Outcome**: Either request rejection before a scan exists or exactly one terminal
  state for an accepted scan, with its exit code, Finding count, and applicable reason.
- **Finding**: Deterministic E3 conclusion that the fixed device-identifier-to-non-allowed-
  domain rule is satisfied by complete validated evidence.
- **Source–Sink Evidence**: Replayable ordered proof connecting the device identifier Source,
  propagation behavior, network Sink, and non-allowed endpoint under the supplied policy.
- **Evidence Anchor**: Exact location reference that resolves an evidence node to the
  submitted APK and DEX.
- **Remediation Report**: Offline JSON and HTML outcome views containing status, proof,
  affected behavior, remediation, retest conditions, limitations, and resolvable references.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of requests with missing, expired, out-of-scope, or artifact-mismatched
  authorization are rejected before scan creation and analysis, with no Finding.
- **SC-002**: The fixed positive APK produces exactly one target E3 Finding in each of three
  runs with identical semantic inputs.
- **SC-003**: The fixed negative APK produces
  `COMPLETE_NO_TARGET_FINDING` with exactly zero target Findings in each of three runs, and
  no report calls the APK safe.
- **SC-004**: Finding, path, evidence, and canonical Finding Core identities are identical
  across three runs with the same semantic inputs.
- **SC-005**: 100% of required Source, propagation, and Sink nodes in a complete positive
  result resolve to exact anchors in the submitted APK and DEX, with a complete endpoint
  binding.
- **SC-006**: 0 failed, timed-out, unsupported, or incomplete runs are presented as zero
  Findings or as evidence that the APK is safe.
- **SC-007**: 100% of rejected requests and accepted scans produce the specified observable
  exit code, scan-creation behavior, terminal state or rejection class, Finding count, and
  stable reason where required.
- **SC-008**: 3 of 3 target Android developers independently identify the sensitive data,
  Source and Sink location, required remediation, and retest pass condition within five
  minutes using the same offline positive report.
- **SC-009**: 100% of supported-fixture runs finish within the accepted ten-minute user wait
  limit.
- **SC-010**: Opening any offline HTML report produces zero external network requests and
  activates none of the APK-derived content.
- **SC-011**: A preferred readable-view failure changes zero bytes of canonical Finding Core
  identity and still yields a disclosed, evidence-based fallback whenever the scan remains
  complete.
- **SC-012**: 100% of rejection, failure, timeout, and publication-failure cases preserve
  the submitted inputs and all pre-existing output content byte-for-byte.
- **SC-013**: 100% of required references in each published JSON and HTML report resolve to
  the same scan's Artifact Identity, Finding or completion evidence, and remediation content.

## Assumptions

- **Local operating model**: Operation remains local, single-user, and single-tenant.
  Validation: execute the P1 journey with one local operator and confirm no remote or shared
  user behavior is required. Owner: product owner. Invalidation: an accepted need for remote,
  multi-user, or multi-tenant operation.
- **Explicit authorization only**: Every APK is owned by or explicitly authorized for the
  operator's assessment and report retention. Validation: authorization rejection scenarios
  and deployment review. Owner: product owner. Invalidation: a legal or organizational rule
  requiring a different authorization authority or scope.
- **One fixed rule**: This feature evaluates only device identifier data flowing to a network
  domain absent from the explicit allowlist. Validation: trace all requirements and outcomes
  to `CAP-002`. Owner: product owner. Invalidation: acceptance of another vulnerability
  family or configurable rule catalog.
- **Static-evidence meaning**: Static reachability is useful remediation evidence but does
  not prove runtime transmission. Validation: report-content review and developer
  comprehension scenario. Owner: product owner. Invalidation: acceptance of runtime
  execution or transmission proof as part of the feature.
- **Narrow supported profile**: The supported APK profile intentionally excludes uncertain
  or broad program characteristics and reports them as `UNSUPPORTED` or `INCOMPLETE`.
  Validation: supported and unsupported acceptance scenarios. Owner: product owner.
  Invalidation: accepted broader-profile evidence and a corresponding scope amendment.
- **Regression fixtures**: The fixed positive and negative APKs are representative,
  replayable regression inputs for this slice, not proof of broad APK accuracy. Validation:
  three-run positive and negative criteria plus later authorized representative-input
  evidence. Owner: QA owner. Invalidation: systematic mismatch on authorized APKs within the
  accepted profile.
- **Deferred implementation choices**: Nonblocking choices of language, internal boundaries,
  contract representation, execution mechanism, and local publication layout are deferred
  to Plan and cannot change this specification's observable behavior. Validation: Plan
  Constitution Check. Owner: technical lead. Invalidation: a choice cannot satisfy an
  accepted requirement without changing product scope.

## Explicit Non-Goals

- Dynamic APK execution or installation.
- Proof of runtime exfiltration or successful network transmission.
- LLM-generated, LLM-modified, or LLM-decided Findings or outcomes.
- Native, cross-language, or cross-framework analysis.
- Broad Multi-dex, obfuscation, reflection, or dynamic-loading support.
- Multiple vulnerability families or a general rule catalog.
- Web upload, remote service access, multi-tenancy, RBAC, or SaaS.
- Graph databases, graph exploration products, or search platforms.
- Automatic source-code changes, patches, commits, or remediation.
- Real business credentials, production endpoints, or side-effecting validation.
