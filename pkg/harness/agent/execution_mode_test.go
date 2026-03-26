package agent

import "testing"

func TestResolveExecutionMode(t *testing.T) {
	spec := &AgentSpec{ExecutionMode: ExecutionHarness}
	thread := map[string]string{"execution_mode": ExecutionResearch}
	msg := map[string]string{"execution_mode": "graph"}
	// message metadata wins over thread
	if ResolveExecutionMode(spec, thread, msg) != ExecutionResearch {
		t.Fatal("msg meta should win")
	}
	if ResolveExecutionMode(spec, thread, nil) != ExecutionResearch {
		t.Fatal("thread meta")
	}
	if ResolveExecutionMode(&AgentSpec{ExecutionMode: ExecutionResearch}, nil, nil) != ExecutionResearch {
		t.Fatal("spec")
	}
	if ResolveExecutionMode(nil, nil, nil) != ExecutionHarness {
		t.Fatal("default harness")
	}
}
