---
name: speckit-durable-implement
description: Execute a Spec Kit tasks.md range as one durable, resumable implementation run with dependency-aware task selection, persisted claims, duplicate prevention, milestone checkpoints, context reconstruction, configuration-drift detection, and evidence-backed completion. Use when the user asks Codex to implement many fine-grained Spec Kit tasks continuously, resume a long implementation, avoid manually dispatching T### tasks, or run /speckit-implement under /goal.
---

# Durable Spec Kit Implementation

Treat conversation history as disposable context. Treat `tasks.md`, the run-state file, source
files, verification results, and task evidence as authoritative.

This skill wraps the project-local `speckit-implement` skill. It does not replace its product,
safety, checklist, architecture, TDD, verification, or post-hook rules.

## Preconditions

1. Run inside an active `/goal` when the user wants autonomous work across turns. A skill
   defines the execution protocol; only `/goal` supplies the long-running continuation.
2. Do not create a goal merely because this skill was mentioned. Create one only when the user
   explicitly requested `/goal`, a durable goal, or continuous long-running execution.
3. Read `.agents/skills/speckit-implement/SKILL.md` completely before implementation.
4. Run its prerequisite and checklist gates. An incomplete checklist remains a user approval
   boundary.
5. Require an explicit inclusive task boundary such as `T001`–`T092`. If omitted, use the
   current feature's first and last task only when the user explicitly requested all tasks.
6. Do not use a scheduled automation or cron job as the implementation loop.

## Initialize or Resume

Resolve the feature with the standard Spec Kit prerequisite command:

```sh
.specify/scripts/bash/check-prerequisites.sh --json --require-tasks --include-tasks
```

Initialize the durable run from the repository root:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py init \
  --feature-dir <absolute-feature-dir> \
  --from-task T001 \
  --through-task T092 \
  --model <current-model-or-unspecified> \
  --reasoning-effort <current-effort-or-unspecified> \
  --permission-profile <current-profile-or-unspecified>
```

`init` is idempotent for the same active run. It refuses incompatible boundaries or feature
identity. Never overwrite an existing active state to make initialization succeed.

On every continuation or after context compaction, run:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py status
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py reconcile
```

Stop on specification, plan, task-definition, boundary, or known configuration drift. Checkbox
changes made through the state script do not count as task-definition drift.

## Context Envelope

Load the whole accepted plan and task graph once at run initialization. For each subsequent
task, load only:

- the active task line and direct dependency completion summaries;
- the referenced FR, scenario, contract, component, QA, and design-risk fragments;
- files the task will read or modify;
- the applicable checkpoint summary;
- the task's Verify command and existing Evidence directory.

Do not put complete raw test logs, large diffs, or the full accumulated conversation back into
the model context. Store raw material in the task Evidence directory and keep only a compact
result summary plus its path.

Before yielding, anticipated compaction, or a milestone transition, persist the active state
and checkpoint. Never rely on a conversation summary to decide which task runs next.

## Task State Machine

Use exactly this lifecycle:

```text
READY → CLAIMED → IMPLEMENTED → VERIFIED → COMPLETED
                    └──────────────→ FAILED/BLOCKED
```

Select the next eligible task:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py next
```

Claim it before editing:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py claim --task T###
```

Only one task may be claimed at a time. `[P]` means file/dependency independence; it does not
authorize multiple agents or concurrent claims unless the user separately requested parallel
execution and a coordinator with atomic multi-claim support exists. Sequential execution is
the safe default.

Implement the task under the base `speckit-implement` rules. Run its exact Verify command and
write non-secret evidence to the declared Evidence path. Complete it only after exit code `0`:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py complete \
  --task T### \
  --verify-exit-code 0 \
  --verify-command '<exact command>' \
  --evidence '<existing non-empty evidence path>'
```

`complete` atomically changes the matching checkbox to `[X]` and clears the claim. Never edit a
task checkbox separately from evidence-backed completion.

For a failed task:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py fail \
  --task T### \
  --fingerprint '<stable failure-class fingerprint>' \
  --reason '<concise non-secret reason>'
```

The same failure fingerprint twice blocks the run. A different diagnosis may continue only if
it remains inside the task, specification, plan, constitution, and user authority. Resume a
blocked run only after the user resolves or explicitly authorizes the blocker:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py resume \
  --note '<user decision or changed external condition>'
```

## Reconciliation and Duplicate Prevention

Before claiming any task, reconcile four facts:

1. checkbox state in `tasks.md`;
2. claimed task in `work/implementation-run.json`;
3. relevant source/artifact state;
4. Verify result and Evidence existence.

Apply these outcomes:

- `[X]` plus valid evidence: do not reimplement.
- `[X]` without credible evidence: stop and report an integrity gap.
- active claim plus `[ ]`: resume that task from its current artifact state.
- active claim plus `[X]`: run `reconcile`; do not claim it again.
- `[ ]` with partial artifacts: reconcile and continue from the first unmet assertion.
- changed accepted requirement, contract, security boundary, or task definition: stop for
  replanning; do not silently adapt.

## Milestone Checkpoints and Reporting

Persist after every task but report to the user only at:

- phase or milestone completion;
- a checklist/approval boundary;
- a task Stop condition;
- repeated failure or external blocker;
- accepted-artifact/configuration drift;
- the final task boundary.

Task completion is not a user-interaction boundary.

At a milestone, run its checkpoint command and write a concise file under
`work/checkpoints/`. It must record completed range, validation commands/results, unresolved
risks, active configuration fingerprint, and next eligible task. Then register it:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py checkpoint \
  --name '<phase-or-milestone>' \
  --summary-file '<existing checkpoint file>'
```

Do not paste the checkpoint file into the conversation unless the user asks.

## Stop and Finish

Pause immediately when:

- the base skill requires user approval;
- a task's `Stop` condition is met;
- new authority, credentials, product decisions, or scope are required;
- accepted artifacts or known runtime configuration drift;
- the same failure fingerprint occurs twice;
- evidence integrity cannot be reconciled.

Do not mark the durable objective complete merely because context, time, or token budget is
low. Persist state and allow the goal to continue.

After the requested range is verified and checked off:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py finish
```

Then perform the base skill's completion validation and mandatory post-execution hooks. Report
the completed range, milestone results, remaining tasks outside the boundary, evidence paths,
configuration fingerprint, and any external release blockers.

## State Tool

Use `scripts/task_state.py`; do not recreate JSON mutation logic in prompts or ad hoc shell.
Run its built-in self-test after changing the script:

```sh
python3 .agents/skills/speckit-durable-implement/scripts/task_state.py self-test
```
