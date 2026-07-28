#!/usr/bin/env python3
"""Durable single-claim state for project-local Spec Kit task execution."""

from __future__ import annotations

import argparse
import contextlib
import datetime as dt
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import sys
import tempfile
from typing import Any, Iterator


TASK_RE = re.compile(r"^- \[([ xX])\] (T\d{3})(?:\s|$)")
DEPENDS_RE = re.compile(r"; Depends:\s*([^;]+);")
TASK_ID_RE = re.compile(r"T\d{3}")
EXIT_DRIFT = 3
EXIT_BLOCKED = 4


class StateError(RuntimeError):
    """A deterministic state or task-queue error."""


def utc_now() -> str:
    return dt.datetime.now(dt.timezone.utc).isoformat(timespec="seconds")


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def file_sha256(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def task_number(task_id: str) -> int:
    if not re.fullmatch(r"T\d{3}", task_id):
        raise StateError(f"invalid task id: {task_id}")
    return int(task_id[1:])


def normalized_task_definition(data: str) -> str:
    return re.sub(
        r"^- \[[ xX]\] (T\d{3})(?=\s|$)",
        r"- [ ] \1",
        data,
        flags=re.MULTILINE,
    )


def task_definition_sha256(tasks_path: Path) -> str:
    normalized = normalized_task_definition(tasks_path.read_text(encoding="utf-8"))
    return sha256_bytes(normalized.encode("utf-8"))


def parse_tasks(tasks_path: Path) -> dict[str, dict[str, Any]]:
    tasks: dict[str, dict[str, Any]] = {}
    for line_number, line in enumerate(
        tasks_path.read_text(encoding="utf-8").splitlines(), start=1
    ):
        match = TASK_RE.match(line)
        if not match:
            continue
        task_id = match.group(2)
        if task_id in tasks:
            raise StateError(f"duplicate task id {task_id} at line {line_number}")
        dependency_match = DEPENDS_RE.search(line)
        if not dependency_match:
            raise StateError(f"task {task_id} has no parseable Depends field")
        dependency_text = dependency_match.group(1).strip()
        dependencies = [] if dependency_text == "none" else TASK_ID_RE.findall(dependency_text)
        tasks[task_id] = {
            "completed": match.group(1).lower() == "x",
            "dependencies": dependencies,
            "line_number": line_number,
            "line": line,
        }
    if not tasks:
        raise StateError(f"no Spec Kit tasks found in {tasks_path}")
    return tasks


def resolve_inside(root: Path, value: str | Path, must_exist: bool = True) -> Path:
    candidate = Path(value)
    if not candidate.is_absolute():
        candidate = root / candidate
    resolved = candidate.resolve(strict=must_exist)
    try:
        resolved.relative_to(root)
    except ValueError as exc:
        raise StateError(f"path escapes repository root: {resolved}") from exc
    return resolved


def atomic_write(path: Path, data: bytes) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    mode = path.stat().st_mode & 0o777 if path.exists() else 0o600
    descriptor, temp_name = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    temp_path = Path(temp_name)
    try:
        os.fchmod(descriptor, mode)
        with os.fdopen(descriptor, "wb") as handle:
            handle.write(data)
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(temp_path, path)
        directory_fd = os.open(path.parent, os.O_RDONLY)
        try:
            os.fsync(directory_fd)
        finally:
            os.close(directory_fd)
    finally:
        if temp_path.exists():
            temp_path.unlink()


def write_json(path: Path, value: dict[str, Any]) -> None:
    atomic_write(
        path,
        (json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n").encode(
            "utf-8"
        ),
    )


def find_repo_root(start: Path) -> Path:
    current = start.resolve()
    for candidate in (current, *current.parents):
        if (candidate / ".specify").is_dir() and (candidate / ".agents").is_dir():
            return candidate
    raise StateError("cannot find repository root containing .specify and .agents")


def state_path(root: Path) -> Path:
    return root / "work" / "implementation-run.json"


@contextlib.contextmanager
def state_lock(root: Path) -> Iterator[None]:
    lock_path = root / "work" / ".implementation-run.lock"
    lock_path.parent.mkdir(parents=True, exist_ok=True)
    with lock_path.open("a+", encoding="utf-8") as handle:
        fcntl.flock(handle.fileno(), fcntl.LOCK_EX)
        yield


def load_state(root: Path) -> dict[str, Any]:
    path = state_path(root)
    if not path.exists():
        raise StateError("no durable run exists; run init first")
    return json.loads(path.read_text(encoding="utf-8"))


def save_state(root: Path, state: dict[str, Any]) -> None:
    state["updated_at"] = utc_now()
    write_json(state_path(root), state)


def current_artifact_hashes(root: Path, feature_dir: Path) -> dict[str, str]:
    tasks_path = feature_dir / "tasks.md"
    spec_path = feature_dir / "spec.md"
    plan_path = feature_dir / "plan.md"
    for required in (tasks_path, spec_path, plan_path):
        if not required.is_file():
            raise StateError(f"required artifact missing: {required}")
    return {
        "tasks_definition_sha256": task_definition_sha256(tasks_path),
        "spec_sha256": file_sha256(spec_path),
        "plan_sha256": file_sha256(plan_path),
    }


def drift_report(root: Path, state: dict[str, Any]) -> list[str]:
    feature_dir = resolve_inside(root, state["feature_dir"])
    current = current_artifact_hashes(root, feature_dir)
    expected = state["artifact_hashes"]
    return [
        key
        for key, value in current.items()
        if expected.get(key) != value
    ]


def validate_no_drift(root: Path, state: dict[str, Any]) -> None:
    drift = drift_report(root, state)
    if drift:
        raise StateError("accepted artifact drift: " + ", ".join(drift))


def tasks_for_state(root: Path, state: dict[str, Any]) -> tuple[Path, dict[str, dict[str, Any]]]:
    feature_dir = resolve_inside(root, state["feature_dir"])
    tasks_path = feature_dir / "tasks.md"
    return tasks_path, parse_tasks(tasks_path)


def in_range(task_id: str, state: dict[str, Any]) -> bool:
    number = task_number(task_id)
    return task_number(state["from_task"]) <= number <= task_number(state["through_task"])


def eligible_tasks(
    tasks: dict[str, dict[str, Any]], state: dict[str, Any]
) -> list[str]:
    result = []
    for task_id, task in tasks.items():
        if not in_range(task_id, state) or task["completed"]:
            continue
        if all(tasks.get(dep, {}).get("completed", False) for dep in task["dependencies"]):
            result.append(task_id)
    return sorted(result, key=task_number)


def completion_snapshot(
    tasks: dict[str, dict[str, Any]], state: dict[str, Any]
) -> dict[str, Any]:
    selected = [
        task_id
        for task_id in sorted(tasks, key=task_number)
        if in_range(task_id, state)
    ]
    completed = [task_id for task_id in selected if tasks[task_id]["completed"]]
    incomplete = [task_id for task_id in selected if not tasks[task_id]["completed"]]
    return {
        "total": len(selected),
        "completed_count": len(completed),
        "incomplete_count": len(incomplete),
        "completed_through": completed[-1] if completed else None,
        "first_incomplete": incomplete[0] if incomplete else None,
    }


def output(value: dict[str, Any]) -> None:
    print(json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True))


def command_init(args: argparse.Namespace, root: Path) -> None:
    feature_dir = resolve_inside(root, args.feature_dir)
    tasks_path = feature_dir / "tasks.md"
    tasks = parse_tasks(tasks_path)
    if args.from_task not in tasks or args.through_task not in tasks:
        raise StateError("requested task boundary is absent from tasks.md")
    if task_number(args.from_task) > task_number(args.through_task):
        raise StateError("from-task must not be after through-task")
    config = {
        "model": args.model,
        "reasoning_effort": args.reasoning_effort,
        "permission_profile": args.permission_profile,
    }
    config_fingerprint = sha256_bytes(
        json.dumps(config, sort_keys=True, separators=(",", ":")).encode("utf-8")
    )
    path = state_path(root)
    with state_lock(root):
        if path.exists():
            existing = load_state(root)
            identity = (
                existing.get("feature_dir") == str(feature_dir.relative_to(root))
                and existing.get("from_task") == args.from_task
                and existing.get("through_task") == args.through_task
                and existing.get("configuration", {}).get("fingerprint")
                == config_fingerprint
            )
            if identity and existing.get("status") in {"active", "blocked"}:
                validate_no_drift(root, existing)
                output({"result": "existing", "state": existing})
                return
            raise StateError(
                "an incompatible durable run already exists; finish or explicitly archive it"
            )
        state = {
            "schema_version": 1,
            "status": "active",
            "feature_dir": str(feature_dir.relative_to(root)),
            "from_task": args.from_task,
            "through_task": args.through_task,
            "active_task": None,
            "active_since": None,
            "artifact_hashes": current_artifact_hashes(root, feature_dir),
            "configuration": {**config, "fingerprint": config_fingerprint},
            "failure_counts": {},
            "history": [],
            "last_checkpoint": None,
            "created_at": utc_now(),
            "updated_at": utc_now(),
        }
        save_state(root, state)
        output({"result": "initialized", "state": state})


def command_status(_: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        drift = drift_report(root, state)
        _, tasks = tasks_for_state(root, state)
        result = {
            "state": state,
            "progress": completion_snapshot(tasks, state),
            "drift": drift,
            "eligible": eligible_tasks(tasks, state)[:10] if not drift else [],
        }
        output(result)
        if drift:
            raise SystemExit(EXIT_DRIFT)


def command_reconcile(_: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        validate_no_drift(root, state)
        _, tasks = tasks_for_state(root, state)
        active = state.get("active_task")
        if active and tasks[active]["completed"]:
            state["history"].append(
                {
                    "event": "reconciled_completed_checkbox",
                    "task": active,
                    "at": utc_now(),
                }
            )
            state["active_task"] = None
            state["active_since"] = None
            save_state(root, state)
            output({"result": "cleared_completed_claim", "task": active})
            return
        output(
            {
                "result": "claim_retained" if active else "clean",
                "active_task": active,
                "progress": completion_snapshot(tasks, state),
            }
        )


def require_active_run(state: dict[str, Any]) -> None:
    if state["status"] == "blocked":
        raise StateError("run is blocked; resolve it and run resume")
    if state["status"] != "active":
        raise StateError(f"run is not active: {state['status']}")


def command_next(_: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        require_active_run(state)
        validate_no_drift(root, state)
        _, tasks = tasks_for_state(root, state)
        if state.get("active_task"):
            output({"result": "resume_active", "task": state["active_task"]})
            return
        eligible = eligible_tasks(tasks, state)
        if eligible:
            task_id = eligible[0]
            output(
                {
                    "result": "ready",
                    "task": task_id,
                    "line": tasks[task_id]["line"],
                    "dependencies": tasks[task_id]["dependencies"],
                }
            )
            return
        progress = completion_snapshot(tasks, state)
        output(
            {
                "result": "range_complete"
                if progress["incomplete_count"] == 0
                else "dependency_blocked",
                "progress": progress,
            }
        )


def command_claim(args: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        require_active_run(state)
        validate_no_drift(root, state)
        _, tasks = tasks_for_state(root, state)
        if args.task not in tasks or not in_range(args.task, state):
            raise StateError(f"task is outside the durable run: {args.task}")
        if tasks[args.task]["completed"]:
            raise StateError(f"task is already completed: {args.task}")
        if state.get("active_task"):
            raise StateError(f"task already claimed: {state['active_task']}")
        unmet = [
            dependency
            for dependency in tasks[args.task]["dependencies"]
            if not tasks.get(dependency, {}).get("completed", False)
        ]
        if unmet:
            raise StateError(f"unmet dependencies for {args.task}: {', '.join(unmet)}")
        state["active_task"] = args.task
        state["active_since"] = utc_now()
        state["history"].append(
            {"event": "claimed", "task": args.task, "at": state["active_since"]}
        )
        save_state(root, state)
        output({"result": "claimed", "task": args.task})


def mark_task_complete(tasks_path: Path, task_id: str) -> None:
    lines = tasks_path.read_text(encoding="utf-8").splitlines(keepends=True)
    matches = 0
    for index, line in enumerate(lines):
        match = TASK_RE.match(line)
        if match and match.group(2) == task_id:
            matches += 1
            if match.group(1).lower() == "x":
                raise StateError(f"task checkbox is already completed: {task_id}")
            lines[index] = line.replace(f"- [ ] {task_id}", f"- [X] {task_id}", 1)
    if matches != 1:
        raise StateError(f"expected one checkbox for {task_id}, found {matches}")
    atomic_write(tasks_path, "".join(lines).encode("utf-8"))


def evidence_is_nonempty(path: Path) -> bool:
    if path.is_file():
        return path.stat().st_size > 0
    return any(candidate.is_file() and candidate.stat().st_size > 0 for candidate in path.rglob("*"))


def command_complete(args: argparse.Namespace, root: Path) -> None:
    if args.verify_exit_code != 0:
        raise StateError("a task can complete only with verify-exit-code 0")
    evidence = resolve_inside(root, args.evidence)
    if not evidence_is_nonempty(evidence):
        raise StateError(f"evidence path is empty: {evidence}")
    with state_lock(root):
        state = load_state(root)
        require_active_run(state)
        validate_no_drift(root, state)
        if state.get("active_task") != args.task:
            raise StateError(
                f"completion task does not match active claim: {state.get('active_task')}"
            )
        tasks_path, tasks = tasks_for_state(root, state)
        if tasks[args.task]["completed"]:
            raise StateError(f"task is already completed: {args.task}")
        mark_task_complete(tasks_path, args.task)
        state["history"].append(
            {
                "event": "completed",
                "task": args.task,
                "at": utc_now(),
                "verify_command": args.verify_command,
                "evidence": str(evidence.relative_to(root)),
            }
        )
        state["active_task"] = None
        state["active_since"] = None
        save_state(root, state)
        output({"result": "completed", "task": args.task})


def command_fail(args: argparse.Namespace, root: Path) -> None:
    if not args.fingerprint.strip() or not args.reason.strip():
        raise StateError("failure fingerprint and reason must be non-empty")
    with state_lock(root):
        state = load_state(root)
        require_active_run(state)
        validate_no_drift(root, state)
        if state.get("active_task") != args.task:
            raise StateError(
                f"failure task does not match active claim: {state.get('active_task')}"
            )
        failure_key = f"{args.task}:{args.fingerprint}"
        count = int(state["failure_counts"].get(failure_key, 0)) + 1
        state["failure_counts"][failure_key] = count
        state["history"].append(
            {
                "event": "failed",
                "task": args.task,
                "at": utc_now(),
                "fingerprint": args.fingerprint,
                "reason": args.reason,
                "count": count,
            }
        )
        state["active_task"] = None
        state["active_since"] = None
        if count >= 2:
            state["status"] = "blocked"
            state["blocker"] = {
                "task": args.task,
                "fingerprint": args.fingerprint,
                "reason": args.reason,
                "count": count,
            }
        save_state(root, state)
        output(
            {
                "result": "blocked" if count >= 2 else "retryable_failure",
                "task": args.task,
                "count": count,
            }
        )
        if count >= 2:
            raise SystemExit(EXIT_BLOCKED)


def command_resume(args: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        validate_no_drift(root, state)
        if state["status"] != "blocked":
            raise StateError("only a blocked run can be resumed")
        state["history"].append(
            {"event": "resumed", "at": utc_now(), "note": args.note}
        )
        state["status"] = "active"
        state["blocker"] = None
        save_state(root, state)
        output({"result": "resumed"})


def command_checkpoint(args: argparse.Namespace, root: Path) -> None:
    summary = resolve_inside(root, args.summary_file)
    if not summary.is_file() or summary.stat().st_size == 0:
        raise StateError("checkpoint summary must be a non-empty file")
    with state_lock(root):
        state = load_state(root)
        validate_no_drift(root, state)
        _, tasks = tasks_for_state(root, state)
        checkpoint = {
            "name": args.name,
            "summary_file": str(summary.relative_to(root)),
            "at": utc_now(),
            "progress": completion_snapshot(tasks, state),
        }
        state["last_checkpoint"] = checkpoint
        state["history"].append({"event": "checkpoint", **checkpoint})
        save_state(root, state)
        output({"result": "checkpointed", "checkpoint": checkpoint})


def command_finish(_: argparse.Namespace, root: Path) -> None:
    with state_lock(root):
        state = load_state(root)
        require_active_run(state)
        validate_no_drift(root, state)
        if state.get("active_task"):
            raise StateError(f"cannot finish with active task {state['active_task']}")
        _, tasks = tasks_for_state(root, state)
        progress = completion_snapshot(tasks, state)
        if progress["incomplete_count"]:
            raise StateError(
                f"cannot finish with {progress['incomplete_count']} incomplete tasks"
            )
        state["status"] = "complete"
        state["completed_at"] = utc_now()
        state["history"].append({"event": "finished", "at": state["completed_at"]})
        save_state(root, state)
        output({"result": "complete", "progress": progress})


def command_self_test(_: argparse.Namespace, __: Path) -> None:
    with tempfile.TemporaryDirectory(prefix="speckit-state-test-") as temp:
        root = Path(temp).resolve()
        (root / ".specify").mkdir()
        (root / ".agents").mkdir()
        feature = root / "specs" / "001-test"
        feature.mkdir(parents=True)
        (feature / "spec.md").write_text("# Spec\n", encoding="utf-8")
        (feature / "plan.md").write_text("# Plan\n", encoding="utf-8")
        tasks_text = (
            "- [ ] T001 First task (Trace: FR-001; Depends: none; "
            "Verify: `true`; Evidence: `work/task-evidence/T001/`; Stop: blocked)\n"
            "- [ ] T002 Second task (Trace: FR-001; Depends: T001; "
            "Verify: `true`; Evidence: `work/task-evidence/T002/`; Stop: blocked)\n"
        )
        (feature / "tasks.md").write_text(tasks_text, encoding="utf-8")
        init_args = argparse.Namespace(
            feature_dir=str(feature),
            from_task="T001",
            through_task="T002",
            model="test-model",
            reasoning_effort="test",
            permission_profile="test",
        )
        with open(os.devnull, "w", encoding="utf-8") as sink:
            with contextlib.redirect_stdout(sink):
                command_init(init_args, root)
                command_claim(argparse.Namespace(task="T001"), root)
                evidence = root / "work" / "task-evidence" / "T001"
                evidence.mkdir(parents=True)
                (evidence / "result.txt").write_text("pass\n", encoding="utf-8")
                command_complete(
                    argparse.Namespace(
                        task="T001",
                        verify_exit_code=0,
                        verify_command="true",
                        evidence=str(evidence),
                    ),
                    root,
                )
                command_claim(argparse.Namespace(task="T002"), root)
                command_fail(
                    argparse.Namespace(
                        task="T002",
                        fingerprint="same-cause",
                        reason="first controlled failure",
                    ),
                    root,
                )
                command_claim(argparse.Namespace(task="T002"), root)
                try:
                    command_fail(
                        argparse.Namespace(
                            task="T002",
                            fingerprint="same-cause",
                            reason="second controlled failure",
                        ),
                        root,
                    )
                except SystemExit as exc:
                    assert exc.code == EXIT_BLOCKED
                command_resume(
                    argparse.Namespace(note="controlled self-test recovery"), root
                )
                command_claim(argparse.Namespace(task="T002"), root)
                evidence_two = root / "work" / "task-evidence" / "T002"
                evidence_two.mkdir(parents=True)
                (evidence_two / "result.txt").write_text("pass\n", encoding="utf-8")
                command_complete(
                    argparse.Namespace(
                        task="T002",
                        verify_exit_code=0,
                        verify_command="true",
                        evidence=str(evidence_two),
                    ),
                    root,
                )
                checkpoint = root / "work" / "checkpoints" / "phase.md"
                checkpoint.parent.mkdir(parents=True)
                checkpoint.write_text("# Phase complete\n", encoding="utf-8")
                command_checkpoint(
                    argparse.Namespace(
                        name="self-test-phase", summary_file=str(checkpoint)
                    ),
                    root,
                )
                command_finish(argparse.Namespace(), root)
        state = load_state(root)
        tasks = parse_tasks(feature / "tasks.md")
        assert tasks["T001"]["completed"]
        assert tasks["T002"]["completed"]
        assert state["active_task"] is None
        assert state["status"] == "complete"
        assert state["last_checkpoint"]["name"] == "self-test-phase"
        assert eligible_tasks(tasks, state) == []
    output({"result": "self-test-pass"})


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Persist and validate a single-claim Spec Kit implementation run."
    )
    parser.add_argument(
        "--repo-root",
        help="Repository root; defaults to discovery from the current directory.",
    )
    commands = parser.add_subparsers(dest="command", required=True)

    init = commands.add_parser("init")
    init.add_argument("--feature-dir", required=True)
    init.add_argument("--from-task", required=True)
    init.add_argument("--through-task", required=True)
    init.add_argument("--model", default="unspecified-current-session")
    init.add_argument("--reasoning-effort", default="unspecified-current-session")
    init.add_argument("--permission-profile", default="unspecified-current-session")
    init.set_defaults(handler=command_init)

    for name, handler in (
        ("status", command_status),
        ("reconcile", command_reconcile),
        ("next", command_next),
        ("finish", command_finish),
        ("self-test", command_self_test),
    ):
        command = commands.add_parser(name)
        command.set_defaults(handler=handler)

    claim = commands.add_parser("claim")
    claim.add_argument("--task", required=True)
    claim.set_defaults(handler=command_claim)

    complete = commands.add_parser("complete")
    complete.add_argument("--task", required=True)
    complete.add_argument("--verify-exit-code", required=True, type=int)
    complete.add_argument("--verify-command", required=True)
    complete.add_argument("--evidence", required=True)
    complete.set_defaults(handler=command_complete)

    fail = commands.add_parser("fail")
    fail.add_argument("--task", required=True)
    fail.add_argument("--fingerprint", required=True)
    fail.add_argument("--reason", required=True)
    fail.set_defaults(handler=command_fail)

    resume = commands.add_parser("resume")
    resume.add_argument("--note", required=True)
    resume.set_defaults(handler=command_resume)

    checkpoint = commands.add_parser("checkpoint")
    checkpoint.add_argument("--name", required=True)
    checkpoint.add_argument("--summary-file", required=True)
    checkpoint.set_defaults(handler=command_checkpoint)
    return parser


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    try:
        root = (
            Path(args.repo_root).resolve()
            if args.repo_root
            else find_repo_root(Path.cwd())
        )
        args.handler(args, root)
        return 0
    except StateError as exc:
        print(json.dumps({"error": str(exc)}, ensure_ascii=False), file=sys.stderr)
        return 2


if __name__ == "__main__":
    raise SystemExit(main())
