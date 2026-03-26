package subagent

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestHarnessAgentRunner_RunAgent(t *testing.T) {
	if strings.TrimSpace(os.Getenv("LGINX_VOLC_ARK_API_KEY")) == "" &&
		strings.TrimSpace(os.Getenv("FEIKONG_OPENAI_API_KEY")) == "" {
		t.Skip("set LGINX_VOLC_ARK_API_KEY or FEIKONG_OPENAI_API_KEY for integration test")
	}

	r := &HarnessAgentRunner{}
	out, err := r.RunAgent(context.Background(), "test-agent", "Reply with a single word: OK.")
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		t.Fatal("empty output")
	}
}
