package researchgraph

import "testing"

func TestStripCodeFence(t *testing.T) {
	raw := "```json\n{\"title\":\"a\",\"has_enough_context\":true}\n```"
	var p Plan
	if err := parsePlanFromModelContent(raw, &p); err != nil {
		t.Fatal(err)
	}
	if p.Title != "a" || !p.HasEnoughContext {
		t.Fatalf("%+v", p)
	}
}
