package middleware

import "testing"

func TestIsClarificationTool(t *testing.T) {
	for _, name := range []string{"clarify", "request_clarification", "CLARIFY "} {
		if !IsClarificationTool(name) {
			t.Fatalf("expected clarification: %q", name)
		}
	}
	if IsClarificationTool("") || IsClarificationTool("file_read") {
		t.Fatal("non-clarification names must be false")
	}
}
