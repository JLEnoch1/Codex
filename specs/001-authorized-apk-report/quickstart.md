# Quickstart: Validation Paths

## Status and purpose

This guide defines stable validation interfaces for the planned implementation. The
commands are not evidence until implementation exists and they are executed against an
identified candidate build. All formal criteria remain `PLANNED`.

- Developer commands may run unit, contract, and fake-executor checks on a development host.
- Product acceptance commands require the controlled `ENV-REF-LINUX` environment, frozen
  fixtures, offline release artifacts, assigned acceptance owners, and a new evidence root.
- `outputs/EXP-001` is baseline input only. It does not pass a product criterion.
- Evidence paths below are relative to the run-specific evidence root selected by the
  acceptance runner; they are not product bundle layout requirements.

## Prerequisites

1. A candidate commit and reproducible offline release bundle exist.
2. The trusted binary, worker image, JDK, analysis/view tools, Android platform, rule,
   summaries, templates, isolation policy, and seccomp profile have immutable digests.
3. The positive, negative, rejection, fatal-exit-zero, renderer-failure, hostile-report,
   and publication fixtures are authorized where applicable and have frozen identities.
4. `ENV-REF-LINUX` has rootless execution, unified cgroup v2, an enforcing LSM, no scan-time
   dependency pulls, and an empty evidence root.
5. Contract schemas under `contracts/` validate and the evidence verifier has passed its own
   tamper fixtures.

If any prerequisite is absent, formal acceptance is `BLOCKED`; it is neither product failure
nor product success.

## 1. Preflight

```sh
make acceptance-preflight
```

Expected:

- candidate, environment, worker image, tool, profile, schema, fixture, and evidence-run
  identities are printed;
- effective cgroup, LSM, seccomp, capability, namespace, mount, network, and resource
  controls match the frozen profile;
- required artifacts are local by digest and no pull occurs;
- output and evidence roots are new/empty; product output preflight demonstrates both an
  absent path and an existing safely empty directory, while rejecting non-empty/symlinked
  targets without mutation;
- success exits `0`; an unavailable mandatory control fails closed.

Expected evidence includes `preflight/`, `environment.json`, immutable identity manifests,
and host-observed control facts.

## 2. Authorized positive result

Developer path:

```sh
make test-e2e TEST=authorized-positive
```

Formal path:

```sh
make acceptance TEST=E2E-001
```

Expected for each of three fresh runs:

- exit `0`, `COMPLETE_FINDINGS`, Finding count `1`, one E3 Finding;
- identical Finding, path, evidence, and canonical Core identities;
- all required anchors resolve to the submitted APK and DEX;
- JSON and HTML contain description, impact, proof, location, remediation, retest, and
  limitations;
- `runtime_confirmed=false`.

Expected evidence: `e2e/positive/`, `operational/rerun-stability.json`, and
`e2e/identity/anchor-resolution.json`.

## 3. Complete negative result

```sh
make test-e2e TEST=complete-negative
make acceptance TEST=E2E-002
```

Expected for each of three fresh runs:

- exit `0`, `COMPLETE_NO_TARGET_FINDING`, Finding count `0`;
- trustworthy explicit completion proof;
- report says only that the fixed target rule was not found and never calls the APK safe.

Expected evidence: `e2e/negative/`.

## 4. Request rejection

```sh
make test-e2e TEST=authorization-rejection
make acceptance TEST=E2E-003
```

Expected:

- exit `2`, stable authorization reason;
- no `scan_id`, core analysis process, or Finding;
- existing inputs and outputs remain byte-identical.

Repeat with an authorization bound to a different APK using the corresponding accepted
fixture. Expected evidence: `e2e/auth-reject/` and audit events.

## 5. Fatal exit zero is incomplete

```sh
make test-integration TEST=fatal-exit-zero
make acceptance TEST=E2E-008
```

Expected:

- the injected analysis process exit code is `0`, but fatal evidence prevents completion;
- CLI exits `4` as `INCOMPLETE / ANALYZER_FATAL_LOG`;
- Finding count is `null`; no explicit-empty result or Finding is published.

Expected evidence: `e2e/outcomes/fatal-exit-zero/`.

## 6. Renderer degradation preserves the Finding

```sh
make test-integration TEST=renderer-degradation
make acceptance TEST=E2E-012
```

Expected:

- terminal state remains `COMPLETE_FINDINGS`;
- Finding ID, canonical Core, path, evidence, and E3 are unchanged;
- report discloses `RENDER_READABLE_VIEW_FAILED` and provides a mapped Jimple or DEX
  fallback;
- lack of a trustworthy fallback instead becomes `INCOMPLETE`.

Expected evidence: `e2e/view-failure/`.

## 7. Open the offline report safely

```sh
make test-security TEST=offline-report
make acceptance TEST=SEC-007
```

Expected:

- hostile APK-derived strings render only as escaped text;
- no script, event handler, form, active URL, remote font/style/image, frame, object, or
  executable content is present;
- opening the HTML produces zero external requests, new pages, downloads, or dialogs;
- JSON and HTML facts remain consistent.

Expected evidence: `security/report-safety/`.

The browser harness is test-only and is not installed or invoked by the product runtime.

## 8. Verify a committed bundle

```sh
make acceptance-verify BUNDLE=/absolute/path/to/committed-bundle
```

Expected:

- `bundle-manifest/v1` exists as the commit marker;
- every indexed entry is a bounded relative regular file;
- all sizes, hashes, schemas, identities, and references validate;
- terminal-state/count/exit invariants hold;
- a missing, modified, traversing, symlinked, or uncommitted bundle fails verification and
  is never repaired in place.

Expected evidence: `operational/publication/` plus verifier output.

## Full command surface

Developer implementation feedback:

```sh
make test-unit
make test-contract
make test-integration
make test-e2e
```

Formal or environment-specific validation:

```sh
make acceptance-preflight
make test-security
make test-operational
make test-usability
make acceptance
make acceptance-verify
```

`make acceptance` must stop on any authorization failure, isolation escape, external packet,
credential/socket/mount exposure, false zero result, renderer influence on Finding Core,
non-destructive violation, broken evidence reference, or missing immutable identity. It must
not mark a `PLANNED`, `FAIL`, or `BLOCKED` criterion as `PASS`.
