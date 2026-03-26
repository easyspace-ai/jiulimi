package agentstore

import (
	"testing"

	"lginx/pkg/models"
)

func TestHarnessDefaultsRoundTrip(t *testing.T) {
	tr := true
	fa := false
	n := 3
	mode := "pro"
	effort := "medium"
	m := &models.Agent{
		HarnessDefaults: models.ToJSONB(models.HarnessDefaults{
			ThinkingEnabled:        &tr,
			IsPlanMode:             &tr,
			SubagentEnabled:        &fa,
			MaxConcurrentSubagents: &n,
			ReasoningEffort:        &effort,
			DeerMode:               &mode,
		}),
	}
	spec := AgentFromModel(m)
	if spec == nil || spec.ThinkingEnabled == nil || !*spec.ThinkingEnabled {
		t.Fatal("ThinkingEnabled")
	}
	if spec.DeerMode == nil || *spec.DeerMode != "pro" {
		t.Fatal("DeerMode")
	}
}
