# Phase 0 Research: Authorized APK Source–Sink Report

## Research method and status

Decisions below use accepted project artifacts plus primary upstream documentation and
source pinned to the selected releases. Exact artifact digests not available until the
offline build is produced are mandatory build outputs, not assumed values. Every item has
an invalidation condition and consequences for contracts and tests. There are no unresolved
clarifications.

## R-001 — Trusted Go toolchain

**Decision**: Pin Go `1.26.5` for `linux/amd64`. Record the official archive SHA-256 from
`go.dev/dl` in the build lockfile when acquiring it; do not accept an unverified archive.

**Rationale**: It is the newest supported Go 1.26 patch as of 2026-07-27 and contains the
current security fixes. Go supports the current and preceding major lines.

**Alternatives considered**: Go 1.25 remains supported but is older; an unreleased Go 1.27
or floating `latest` is not reproducible.

**Evidence**: [Go release history](https://go.dev/doc/devel/release) and
[Go 1.26 release notes](https://go.dev/doc/go1.26).

**Invalidation condition**: A newer 1.26 security patch is released, 1.26 becomes
unsupported, an applicable Go advisory is published, or compatibility evidence justifies a
new major.

**Consequences**: `build/lockfiles/` records version, archive hash, compiler identity, and
module sums. Toolchain changes alter the trusted binary digest and require full regression.

## R-002 — Minimum Go modules and dependency policy

**Decision**: Use the standard library except for two direct runtime modules:

| Module | Purpose | Pin and checksum | License | Assessment |
|---|---|---|---|---|
| `github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer` | RFC 8785 canonical JSON | repository pseudo-version `v0.0.0-20241213102144-19d51d7fe467`; module sum `h1:uX1JmpONuD549D73r6cgnxyUu18Zb7yHAy5AYU0Pm4Q=`; `go.mod` sum `h1:uzvlm1mxhHkdfqitSA92i7Se+S9ksOn3a3qmv/kyOCw=` | Apache-2.0 | Small and referenced by RFC 8785, but pre-v1 and lightly maintained; strict parsing and conformance tests are mandatory. |
| `github.com/santhosh-tekuri/jsonschema/v6` | JSON Schema 2020-12 validation | `v6.0.2`; module sum `h1:KRzFb2m7YtdldCEkzs6KqmJw4nqEVZGK7IN2kJkjTuQ=`; `go.mod` sum `h1:JXeL+ps8p7/KNMjDQk3TCwPpBy0wYklyWTfbkIzdIFU=` | Apache-2.0 | Explicit Draft 2020 support; maintenance activity is limited, so official-suite and security gates are mandatory. |

All transitives, including `regexp2` and `x/text`, are pinned by generated `go.sum` and the
offline module cache, appear in SBOM/NOTICE, and undergo offline `govulncheck` with a pinned
Go vulnerability database snapshot.

**Rationale**: Go's standard library does not implement RFC 8785 number serialization or
JSON Schema. Two focused modules are smaller than a framework.

**Alternatives considered**: `encoding/json` alone fails the canonicalization requirement;
hand-written schemas risk incompatible validation; dependency injection, Web, ORM, plugin,
and internal RPC frameworks add no accepted value and are rejected.

**Evidence**: [RFC 8785](https://datatracker.ietf.org/doc/html/rfc8785),
[JCS package](https://pkg.go.dev/github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer),
[JCS license](https://github.com/cyberphone/json-canonicalization/blob/master/LICENSE),
[jsonschema v6.0.2](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6@v6.0.2),
[jsonschema license](https://github.com/santhosh-tekuri/jsonschema/blob/v6.0.2/LICENSE), and
[Go vulnerability database](https://go.dev/doc/security/vuln/database).

**Invalidation condition**: Advisory, conformance failure, unsupported Go version, material
unfixed defect, license-policy failure, or a smaller maintained audited replacement.

**Consequences**: Strict bounded JSON lexing rejects duplicate keys, invalid Unicode, and
non-finite numbers before schema validation/canonicalization. Schema loading is embedded or
local only; network resolution is forbidden.

## R-003 — Deterministic JSON and stable identities

**Decision**: Parse each bounded UTF-8 JSON input with a strict token reader that rejects
duplicate keys, trailing data, invalid Unicode, and out-of-range/non-finite numbers. Validate
against the pinned local Draft 2020-12 schema, remove contract-defined run-specific fields,
canonicalize with RFC 8785, and hash canonical bytes with SHA-256.

**Rationale**: This makes stable identities independent of map iteration, whitespace,
telemetry, and presentation.

**Alternatives considered**: Marshaling Go maps, preserving input bytes, or sorting only
top-level keys does not implement the accepted canonical contract.

**Evidence**: [RFC 8785](https://datatracker.ietf.org/doc/html/rfc8785) and
[JSON Schema 2020-12](https://json-schema.org/draft/2020-12).

**Invalidation condition**: Any official conformance vector fails, numeric round-trip changes,
or two semantic equivalents produce different identities.

**Consequences**: `internal/contracts` owns the strict pipeline; `CMP-005` owns only the
semantic field selection and decision identities. Contract and three-run tests are required.

## R-004 — Process group timeout and cleanup

**Decision**: Use Go standard-library `os/exec` with `CommandContext`, a new child process
group (`Setpgid`), cancellation that signals the negative process-group ID, bounded SIGTERM
grace, SIGKILL escalation, nonzero `WaitDelay`, mandatory `Wait`, and cgroup cleanup as a
containment backstop. Cancellation or forced cleanup always classifies the worker operation
as incomplete regardless of apparent exit `0`.

**Rationale**: Killing only the leader can leave descendants or inherited pipes alive.

**Alternatives considered**: Shell `timeout`, leader-only kill, or automatic restart weakens
classification and cleanup. `x/sys/unix` is deferred unless the standard library proves
insufficient.

**Evidence**: [`os/exec`](https://pkg.go.dev/os/exec),
[Go exec source](https://go.dev/src/os/exec/exec.go),
[`SysProcAttr`](https://pkg.go.dev/syscall), and
[Linux process-group signaling](https://man7.org/linux/man-pages/man1/kill.1.html).

**Invalidation condition**: Descendant-escape or PID-reuse tests fail, or the pinned runtime
provides a demonstrably safer lifecycle interface.

**Consequences**: Fake-executor tests cover fork, ignored TERM, held pipes, timeout, and
cleanup; Linux integration proves no surviving process or mount.

## R-005 — Atomic non-overwriting local publication

**Decision**: Accept either an absent output path or an existing safely empty directory on a
supported local filesystem, matching `FR-001`. Open relative to a trusted parent and reject
symlinks/traversal. For an absent path, create the output directory exclusively with mode
`0700`; for an existing path, verify it is an empty real directory. Claim either form by
creating a product-owned lock file with exclusive/no-follow semantics before allocating a
scan. Create scan-specific staging below the claimed output root, create bounded files with
exclusive/no-follow semantics, sync every file, validate schemas/references/hashes, promote
each final relative file without replacement, remove successful temporary claim artifacts,
sync the directory, then create and sync `bundle-manifest/v1` last as the sole commit marker.

**Rationale**: A last-written manifest is the atomic logical transition from uncommitted to
committed. Exclusive directory claiming and no-replace file promotion preserve the accepted
absent-or-empty input behavior without allowing concurrent ownership or overwrite.

**Alternatives considered**: Requiring an absent path silently narrows `FR-001`. Replacing
the existing empty directory with a renamed staging directory is not portable and races with
directory ownership. Plain replacing rename, cross-filesystem copying, in-place repair, a
database transaction, or two authoritative stores violate accepted invariants.

**Evidence**: [`openat(2)`](https://man7.org/linux/man-pages/man2/openat.2.html),
[`renameat2(2)`](https://man7.org/linux/man-pages/man2/renameat2.2.html),
[POSIX rename](https://pubs.opengroup.org/onlinepubs/9799919799/functions/rename.html), and
[POSIX fsync](https://pubs.opengroup.org/onlinepubs/009695399/functions/fsync.html).

**Invalidation condition**: The filesystem lacks proven exclusive/no-follow creation,
no-replace file promotion, or directory-sync semantics; is remote/overlay with unknown
durability; or crash/concurrency tests expose a valid-looking partial bundle or allow two
owners to claim one output root.

**Consequences**: Preflight tests both absent-path and existing-empty-directory behavior.
Non-empty directories are rejected without mutation. Interrupted claim/staging remains
uncommitted and is reported; it is never repaired, merged, resumed, or accepted. A rerun
uses a different new or empty output location.

## R-006 — Reference isolation platform and effective-control proof

**Decision**: Use controlled single-tenant Linux `x86_64`, unified cgroup v2, a locally
available digest-pinned rootless Podman-compatible OCI runtime, and SELinux or AppArmor in
enforcing mode. Every inspection, analysis, and view operation is a new single-use worker
with network none, all capabilities dropped, no-new-privileges, read-only root, checked-in
seccomp, private namespaces, no devices/credentials/sockets/home/repository, narrow read-only
inputs, one scoped output, and hard CPU/memory/PID/file/wall limits.

Host preflight must prove the effective state, not merely arguments:

- runtime inspection and image digest;
- `/proc/<pid>/status` capability, `NoNewPrivs`, and seccomp fields;
- active/enforcing LSM and confined process label;
- cgroup membership plus exact finite `cpu.max`, `memory.max`, and `pids.max`;
- private namespace identities;
- process `mountinfo` showing read-only root and only allowed mounts;
- failed network/DNS/socket/file/device/privilege probes plus zero host-observed external
  packets;
- post-run absence of worker process, mount, or network namespace.

Any missing or ineffective control fails closed; no weaker fallback exists.

**Rationale**: Worker tools and parsers are compromise-assumed, and host-observed evidence is
independent of their claims.

**Alternatives considered**: Privileged workers, host network, Docker socket, disabled LSM,
unconfined seccomp, host-only ad hoc sandbox, or transparent fallback are rejected.

**Evidence**: [Podman run](https://docs.podman.io/en/stable/markdown/podman-run.1.html),
[`proc_pid_status(5)`](https://man7.org/linux/man-pages/man5/proc_pid_status.5.html),
[Linux LSM](https://docs.kernel.org/next/admin-guide/LSM/index.html),
[cgroup v2](https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html),
[namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html), and
[`mountinfo`](https://man7.org/linux/man-pages/man5/proc_pid_mountinfo.5.html).

**Invalidation condition**: Any mandatory probe fails, an external packet occurs, rootless
delegation cannot enforce limits, the LSM is not enforcing, or runtime/kernel semantics
change.

**Consequences**: `EXP-SD-001` and `EXP-SD-008` remain mandatory product-release experiments
owned by platform/security. A failed assertion reopens isolation design and stops release.

## R-007 — Seccomp generation and regression

**Decision**: Check in a tightly allowlisted, default-deny OCI seccomp profile tied to the
exact worker/JDK/tool image. Trace only in a controlled experiment to propose additions;
manually review them and run normal fixtures plus forbidden-syscall probes. Hash canonical
profile bytes into the scan profile, manifests, and SBOM. Never auto-expand or disable the
profile after failure.

**Rationale**: A versioned profile makes syscall scope reviewable and regression-testable.

**Alternatives considered**: Runtime default, `unconfined`, permissive default action, or
learning in production cannot prove the boundary.

**Evidence**: [Linux seccomp filter](https://docs.kernel.org/userspace-api/seccomp_filter.html)
and [no-new-privileges](https://docs.kernel.org/userspace-api/no_new_privs.html).

**Invalidation condition**: Kernel, architecture, runtime, JDK, or tool change; a legitimate
fixture is blocked; or a forbidden probe succeeds.

**Consequences**: Reopen trace/review and rerun isolation regression; never bypass the gate.

## R-008 — JDK and analysis/view tool compatibility

**Decision**: Use digest-pinned Eclipse Temurin/OpenJDK `17.0.20` for Linux x86_64 as the
common worker runtime. Use FlowDroid `2.15.1` (whose release build uses Soot `4.7.1`) for
fixed analysis and JADX `1.5.5` for view-only work.

**Rationale**: FlowDroid 2.15.1 compiles for Java 17; JADX requires Java 11 or newer, making
JDK 17 the narrow common supported runtime. Exact worker compatibility remains execution
evidence, not a document-only fact.

**Alternatives considered**: A floating system JDK or separate unpinned JDKs would change
semantics and supply-chain identity.

**Evidence**: [FlowDroid pinned POM](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/pom.xml),
[JADX Java build settings](https://github.com/skylot/jadx/blob/1d5d6b01006daafed5e17095930417f86eddb498/buildSrc/src/main/kotlin/jadx-java.gradle.kts),
and [OpenJDK 17 updates](https://wiki.openjdk.org/display/JDKUpdates/JDK%2B17u).

**Invalidation condition**: `EXP-JDK` observes linkage/module/startup failure, nondeterministic
output, or a relevant security/license change.

**Consequences**: Build and run positive, negative, malformed, and renderer fixtures under
the exact image; failure reopens only runtime pinning, not outcome semantics.

## R-009 — Android platform, summaries, and rule identity

**Decision**: Pin Android SDK Platform 35 Revision 1 as a single hashed
`platforms/android-35/android.jar` for the targetSdk 35 profile. Materialize the accepted
StubDroid `summariesManual` set and the fixed Source/Sink rule bundle as explicit immutable
inputs. Sort each bundle manifest by relative path, record per-file hashes and a canonical
aggregate hash, and repeat these identities in worker request/result and scan profile.

**Rationale**: Passing one exact platform file avoids host SDK selection drift. Implicit
summaries hidden in a fat JAR cannot establish replayable profile identity.

**Alternatives considered**: An SDK directory with automatic platform choice, Android 36.1
baseline treated as product fact, or implicit default summaries.

**Evidence**: [Android 15/API 35 platform](https://developer.android.com/tools/releases/platforms#15),
[Android 15 SDK setup](https://developer.android.com/about/versions/15/setup-sdk),
[FlowDroid platform selection](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/soot-infoflow-android/src/soot/jimple/infoflow/android/SetupApplication.java#L1222-L1254),
and [FlowDroid summary loading](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/soot-infoflow-cmd/src/soot/jimple/infoflow/cmd/MainClass.java#L405-L535).

**Invalidation condition**: `EXP-SD-002` changes semantic paths/anchors, required platform
classes are unresolved, bundle bytes differ, or target profile changes.

**Consequences**: Platform and summaries are stable Finding identity inputs. Any change
requires profile change and regression.

## R-010 — Trustworthy FlowDroid completion classification

**Decision**: Use an API-backed adapter inside the analysis worker. It emits
`analysis-result/v1` only after the API call returns without exception, required phases and
path reconstruction finish, exact termination state is success, and expected paths/anchors
validate. A successful empty result emits explicit API-derived completion proof. Exact
success with validated empty evidence may lead to `explicit-empty-result/v1`; exit code,
logs, XML presence, or XML absence never do so alone.

Treat caught/uncaught exceptions, fatal prefixes, stack traces, OOM, timeout, signal,
malformed/missing output, non-exact-success termination, and incomplete path/anchor as
failure. Fatal patterns are defense-in-depth telemetry, not sole authority.

**Rationale**: FlowDroid's stock CLI catches some failures without forcing a nonzero exit and
serializes results only when non-empty. Stock CLI behavior therefore cannot prove a complete
zero result.

**Alternatives considered**: Exit-code-only, log-only, or XML-presence classification would
violate FR-013 and the constitution.

**Evidence**: [FlowDroid MainClass error paths](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/soot-infoflow-cmd/src/soot/jimple/infoflow/cmd/MainClass.java#L255-L374),
[result serialization behavior](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/soot-infoflow-android/src/soot/jimple/infoflow/android/SetupApplication.java#L1710-L1727),
and [termination serialization](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/soot-infoflow/src/soot/jimple/infoflow/results/xml/InfoflowResultsSerializer.java#L108-L125).

**Invalidation condition**: `EXP-SD-005` misclassifies any success, legitimate empty, fatal
exit zero, missing artifact, signal, timeout, or OOM case.

**Consequences**: Adapter design reopens; no implementation proceeds by weakening completion
proof.

## R-011 — Artifact inspection and malformed APK containment

**Decision**: Before authorization, the trusted host only streams the APK digest and performs
no archive parsing. Structural ZIP/DEX/signer inspection runs as a distinct `INSPECT`
operation in a compromise-assumed worker with stricter input/output/time bounds. Its output
must validate as `artifact-manifest/v1`; malformed content is an input rejection, while
unavailable isolation is an environment precheck rejection.

**Rationale**: Authorization binding needs actual identity, but parser attack surface must not
enter the trusted host.

**Alternatives considered**: Host-side APK libraries or reusing analysis mode before
authorization broadens trust and violates the gate.

**Evidence**: Accepted System Design §§2–6 and the host-proof controls in R-006.

**Invalidation condition**: `EXP-SD-004` malformed ZIP/DEX, bomb, traversal, or fuzz input
causes host escape, unbounded resource use, or incorrect request/scan classification.

**Consequences**: Inspection parser/image/profile choice reopens. Source–Sink analysis remains
forbidden before authorization.

## R-012 — Readable view and fallback

**Decision**: Run JADX 1.5.5 as a separate `RENDER_VIEW` operation with fixed locale/timezone,
bounded threads and output, explicit output directory, and no plugin/update discovery. Try
normal Java-like rendering; if unavailable, use JADX fallback mode, then an anchor-backed
Jimple or DEX view from validated analysis artifacts. The contract always marks the view
non-authoritative.

**Rationale**: A readable view helps remediation but cannot become evidence or decision
authority.

**Alternatives considered**: JADX line numbers, inferred names, or view success as an E3
precondition are forbidden.

**Evidence**: [JADX CLI options](https://github.com/skylot/jadx/blob/1d5d6b01006daafed5e17095930417f86eddb498/README.md#L90-L170).

**Invalidation condition**: `EXP-SD-006` fails 3/3 usability or `EXP-VIEW` changes Finding
Core, mis-maps anchors, or cannot produce a trustworthy fallback.

**Consequences**: Redesign the view/report; do not modify the Finding kernel.

## R-013 — Inert report template and browser validation

**Decision**: Generate `report.json` and `report.html` from fixed digest-pinned templates
using context-aware escaping. HTML has inline minimal CSS only and no scripts, handlers,
forms, active URLs, fonts, external CSS/images, frames, objects, manifests, refresh, or base
tag. Include meta CSP:

```text
default-src 'none'; script-src 'none'; connect-src 'none'; img-src 'none';
font-src 'none'; media-src 'none'; object-src 'none'; frame-src 'none';
child-src 'none'; worker-src 'none'; manifest-src 'none'; form-action 'none';
base-uri 'none'
```

Use Playwright `1.60.0` with its matching pinned Chrome-for-Testing browser bundle only in
tests. The generated package lock, package-integrity value, browser revision, archive digest,
and Apache-2.0 license are frozen in `build/lockfiles/` before use. Open the local report in
a fresh context, block service workers, observe and abort every secondary request, and fail
on requests, navigation, new pages, downloads, dialogs, active elements, or URL-bearing
attributes.

**Rationale**: CSP plus structural and behavioral testing provides defense in depth for
hostile APK-derived strings and offline operation.

**Alternatives considered**: JavaScript report applications, remote assets, clickable
endpoints, or browser harness in product runtime.

**Evidence**: [CSP Level 3](https://www.w3.org/TR/CSP/),
[Playwright BrowserContext](https://playwright.dev/docs/api/class-browsercontext), and
[Playwright network](https://playwright.dev/docs/network), plus the
[Playwright 1.60.0 release](https://github.com/microsoft/playwright/releases/tag/v1.60.0).

**Invalidation condition**: Template/CSP/browser changes, any secondary request or active
content, escaping regression, or changed file-origin behavior.

**Consequences**: `EXP-SD-010` and `SEC-007` rerun; Playwright remains test-only.

## R-014 — Offline image, SBOM, and redistribution obligations

**Decision**: Build from locked inputs in a controlled networked build stage, pin the base
image and every artifact by digest, produce a Linux/amd64 OCI image layout, import it to the
offline host, and run only by verified local digest with no pull. Generate SPDX JSON SBOM,
license inventory, and NOTICE bundle with Syft `1.49.0` (Apache-2.0), pinning the upstream
checksums manifest whose SHA-256 is
`1870142953acd02a9de2f5ff019087cee4a6dc03e4a7c15b67de7b1dc48e0865` and verifying its
signature before accepting the Linux/amd64 artifact hash listed inside it. Syft is build-only
and does not enter the trusted binary or worker runtime.

FlowDroid is LGPL-2.1: ship its license and required source/relinking/modification materials
for the actual distribution. JADX is Apache-2.0: ship its LICENSE and unmodified NOTICE.
Audit Soot, all transitive JARs, JDK, Android platform, summaries, and image packages
individually; do not infer their terms from the top-level tool.

**Rationale**: Content-addressed offline artifacts establish supply-chain identity while a
complete notice/source review avoids accidental redistribution violations.

**Alternatives considered**: Runtime downloads, mutable tags, incomplete top-level-only
license attribution, or treating an SBOM as legal approval. SPDX tooling libraries embedded
in the product were rejected because SBOM creation is a release-build concern.

**Evidence**: [OCI image specification](https://specs.opencontainers.org/image-spec/),
[SPDX specifications](https://spdx.dev/use/specifications/),
[Syft 1.49.0 release](https://github.com/anchore/syft/releases/tag/v1.49.0),
[FlowDroid license](https://github.com/secure-software-engineering/FlowDroid/blob/4d8702611abf64b12a6c7c5e662c201add748bd9/LICENSE),
[JADX license](https://github.com/skylot/jadx/blob/1d5d6b01006daafed5e17095930417f86eddb498/LICENSE), and
[JADX NOTICE](https://github.com/skylot/jadx/blob/1d5d6b01006daafed5e17095930417f86eddb498/NOTICE).

**Invalidation condition**: Any input change, advisory, license-policy failure,
non-reproducible digest, missing blob/SBOM/NOTICE/source material, or unapproved package.

**Consequences**: `REV-SD-001`/license review blocks redistribution until 100% of shipped
artifacts have approved provenance and obligations.

## Bounded experiments and reviews

| Owner | Experiment/review | Fixture | Pass condition | Failure reopens |
|---|---|---|---|---|
| Platform + product security | `EXP-SD-001` isolation/escape/resource | Reference worker and malicious probes | All mandatory controls effective; zero escape/packet; cleanup complete | R-006 and isolation design |
| Analysis owner | `EXP-SD-002` platform | targetSdk 35 positive/negative | Required classes resolve; expected stable semantics/anchors | R-009 platform strategy |
| QA + product | `EXP-SD-003` representative APK | At least one authorized in-profile APK | Correct outcome, anchors, resource target | Engine/profile decision |
| Security | `EXP-SD-004` inspection | Malformed ZIP/DEX/bomb/traversal/fuzz | Bounded correct rejection; no host access/escape | R-011 |
| Analysis owner + QA | `EXP-SD-005` fatal matrix | Paths, empty, fatal-0, missing, signal, timeout, OOM | 100% expected classification | R-010 adapter |
| UX owner | `EXP-SD-006` view usability | Three target developers | 3/3 four answers within five minutes | R-012/report |
| Host owner + security | `EXP-SD-007` adversarial JSON | Depth/size/count/duplicate/path corpus | Bounded deterministic rejection | R-002/R-003/contracts |
| Platform | `EXP-SD-008` cgroup preflight | Reference Linux | Exact limits demonstrably enforced | R-006 |
| Product + analysis | `EXP-SD-009` support classifier | Clear/obfuscated/Multi-dex/dynamic/ambiguous | Every uncertain input is unsupported | Profile classifier |
| Report owner + security | `EXP-SD-010` hostile report | HTML/URL/script/CSS corpus | Escaped text, CSP holds, zero activity/network | R-013 |
| Legal/release | `REV-SD-001` redistribution | Final image/SBOM/NOTICE/source bundle | 100% artifact licenses/obligations approved | R-014 packaging |
| Deployment owner | `REV-SD-002` retention | Deployment policy | Local controls selected; no new product deletion scope | Publication/feature scope |

These experiments are planned evidence. None is marked passed by this research document.
