package agent

import (
	"testing"

	"lginx/pkg/harness/state"
)

func TestResolveRuntimeTurnConfigDeerModeUltra(t *testing.T) {
	st := state.NewState("t1")
	st.Extra["deer_mode"] = "ultra"
	spec := &AgentSpec{ToolNames: []string{"file"}}
	c := ResolveRuntimeTurnConfig(spec, st)
	if !c.ThinkingEnabled || !c.IsPlanMode || !c.SubagentEnabled {
		t.Fatalf("ultra: %+v", c)
	}
}

func TestResolveRuntimeTurnConfigFlashOverridesSpec(t *testing.T) {
	tr := true
	spec := &AgentSpec{ToolNames: []string{"task"}, ThinkingEnabled: &tr}
	st := state.NewState("t2")
	st.Extra["deer_mode"] = "flash"
	c := ResolveRuntimeTurnConfig(spec, st)
	if c.ThinkingEnabled || c.IsPlanMode || c.SubagentEnabled {
		t.Fatalf("flash: %+v", c)
	}
}

func TestEffectiveToolNamesNoSubagent(t *testing.T) {
	spec := &AgentSpec{ToolNames: []string{"file", "task", "plantodos"}}
	rc := RuntimeTurnConfig{SubagentEnabled: false, IsPlanMode: false}
	got := effectiveToolNames(spec, rc)
	if len(got) != 1 || got[0] != "file" {
		t.Fatalf("got %v", got)
	}
}

func TestResolveRuntimeTurnConfigSpecDeerMode(t *testing.T) {
	dm := DeerModeUltra
	spec := &AgentSpec{ToolNames: []string{"file"}, DeerMode: &dm}
	st := state.NewState("t1")
	c := ResolveRuntimeTurnConfig(spec, st)
	if !c.ThinkingEnabled || !c.IsPlanMode || !c.SubagentEnabled {
		t.Fatalf("spec deer_mode ultra: %+v", c)
	}
}
