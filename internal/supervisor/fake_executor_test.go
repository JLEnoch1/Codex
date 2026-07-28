package supervisor

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestFakeExecutorLifecycle(t *testing.T) {
	exitZero := 0
	sigKill := 9
	cases := []struct {
		name           string
		steps          []LifecycleStage
		result         ProcessResult
		executeErr     error
		classification CompletionClassification
	}{
		{
			name:           "exact success",
			steps:          []LifecycleStage{StageStarted, StageWaited, StageCleaned},
			result:         ProcessResult{ExitCode: &exitZero},
			classification: ProcessComplete,
		},
		{
			name:           "timeout despite exit zero",
			steps:          []LifecycleStage{StageStarted, StageTermSent, StageKillSent, StageWaited, StageCleaned},
			result:         ProcessResult{ExitCode: &exitZero, TimedOut: true, ForcedCleanup: true},
			classification: ProcessIncomplete,
		},
		{
			name:           "signal",
			steps:          []LifecycleStage{StageStarted, StageKillSent, StageWaited, StageCleaned},
			result:         ProcessResult{Signal: &sigKill},
			classification: ProcessIncomplete,
		},
		{
			name:           "OOM",
			steps:          []LifecycleStage{StageStarted, StageWaited, StageCleaned},
			result:         ProcessResult{ExitCode: &exitZero, OOMKilled: true},
			classification: ProcessIncomplete,
		},
		{
			name:           "cleanup failure",
			steps:          []LifecycleStage{StageStarted, StageWaited},
			result:         ProcessResult{ExitCode: &exitZero, ForcedCleanup: true},
			classification: ProcessIncomplete,
		},
		{
			name:           "executor error",
			steps:          []LifecycleStage{StageStarted, StageWaited, StageCleaned},
			result:         ProcessResult{ExitCode: &exitZero},
			executeErr:     errors.New("fake startup failure"),
			classification: ProcessIncomplete,
		},
	}

	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			var captured WorkerRequest
			fake := ExecutorFunc(func(
				_ context.Context,
				request WorkerRequest,
				recorder *ProcessRecorder,
			) (ProcessResult, error) {
				captured = request
				for _, stage := range item.steps {
					if err := recorder.Record(stage); err != nil {
						t.Fatalf("fake lifecycle setup: %v", err)
					}
				}
				return item.result, item.executeErr
			})
			payload := []byte("worker-request")
			got, record, err := ExecuteWorker(context.Background(), fake, WorkerRequest{
				Operation: Analyze,
				Deadline:  30 * time.Second,
				Payload:   payload,
			})
			payload[0] = 'X'
			if !errors.Is(err, item.executeErr) {
				t.Fatalf("execution error = %v, want %v", err, item.executeErr)
			}
			if got.Classification != item.classification {
				t.Fatalf("classification = %s, want %s", got.Classification, item.classification)
			}
			if string(captured.Payload) != "worker-request" {
				t.Fatal("executor observed caller mutation instead of copied request")
			}
			wantStages := append([]LifecycleStage{StageCreated}, item.steps...)
			gotStages := make([]LifecycleStage, len(record.Events))
			for index, event := range record.Events {
				if event.Sequence != uint64(index) {
					t.Fatalf("event %d has sequence %d", index, event.Sequence)
				}
				gotStages[index] = event.Stage
			}
			if !reflect.DeepEqual(gotStages, wantStages) {
				t.Fatalf("lifecycle = %v, want %v", gotStages, wantStages)
			}
		})
	}
}
