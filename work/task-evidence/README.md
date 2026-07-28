# Development task evidence

This directory contains development-only evidence for the task that produced it. It is not
part of a scan result and MUST NOT be written into, copied into, or treated as authoritative
content under an operator-selected `outputs/` directory.

Each completed task uses one directory named `T###` and records:

- the exact verification command and exit result;
- the immutable build or toolchain identity used for verification;
- hashes or paths for the implementation artifacts under test;
- the expected assertion marker when a deliberately red test is the required result.

Evidence records use monotonically increasing event sequence numbers within one verification
run. They must redact credentials, authorization tokens, environment secrets, raw APK bytes,
and other submitted binary content. Paths and hashes may identify an APK, but the APK content
itself must never be copied into task evidence.

Task evidence supports development review only. Product truth is committed exclusively by the
validated scan bundle and its manifest-last publication protocol.
