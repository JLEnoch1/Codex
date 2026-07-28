package supervisor

import (
	"context"
	"errors"
	"time"
)

// WorkerOperation is one isolated worker entrypoint.
type WorkerOperation string

const (
	Inspect    WorkerOperation = "INSPECT"
	Analyze    WorkerOperation = "ANALYZE"
	RenderView WorkerOperation = "RENDER_VIEW"
)

// WorkerRequest contains the minimum execution facts needed by an executor.
type WorkerRequest struct {
	Operation WorkerOperation
	Deadline  time.Duration
	Payload   []byte
}

// Executor is the process boundary. Tests provide deterministic fakes without
// starting a host process or container.
type Executor interface {
	Execute(context.Context, WorkerRequest, *ProcessRecorder) (ProcessResult, error)
}

// ExecutorFunc adapts a function into an Executor.
type ExecutorFunc func(context.Context, WorkerRequest, *ProcessRecorder) (ProcessResult, error)

// Execute implements Executor.
func (execute ExecutorFunc) Execute(
	ctx context.Context,
	request WorkerRequest,
	recorder *ProcessRecorder,
) (ProcessResult, error) {
	return execute(ctx, request, recorder)
}

// ExecuteWorker validates and copies caller input before invoking the supplied
// executor. No retry or fallback executor is selected.
func ExecuteWorker(
	ctx context.Context,
	executor Executor,
	request WorkerRequest,
) (ProcessResult, ProcessRecord, error) {
	if executor == nil {
		return ProcessResult{}, ProcessRecord{}, errors.New("worker executor is required")
	}
	if !validOperation(request.Operation) {
		return ProcessResult{}, ProcessRecord{}, errors.New("worker operation is invalid")
	}
	if request.Deadline <= 0 {
		return ProcessResult{}, ProcessRecord{}, errors.New("worker deadline is required")
	}
	request.Payload = append([]byte(nil), request.Payload...)
	recorder := NewProcessRecorder()
	result, err := executor.Execute(ctx, request, recorder)
	record := recorder.Snapshot()
	result.Classification = ClassifyProcessResult(result, record, err)
	return result, record, err
}

func validOperation(operation WorkerOperation) bool {
	return operation == Inspect || operation == Analyze || operation == RenderView
}
