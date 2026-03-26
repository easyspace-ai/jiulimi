package gateway

import (
	"context"
	"os"
	"strings"

	"lginx/pkg/providers"

	"github.com/cloudwego/eino/schema"
)

func suggestionsFromLLM(ctx context.Context, recentLines []string) ([]string, error) {
	if strings.TrimSpace(os.Getenv("LGINX_SUGGESTIONS_LLM")) != "1" {
		return nil, nil
	}
	cm, err := providers.NewChatModelFromEnv(ctx)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("Based on the recent conversation, output exactly 3 short follow-up user prompts.\n")
	b.WriteString("Rules: one prompt per line; no numbering or bullets; each line under 120 characters; language match the last user turn.\n\n")
	for _, line := range recentLines {
		line = strings.TrimSpace(line)
		if line != "" {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("You suggest concise chat continuations. Output format: exactly 3 plain text lines, nothing else."),
		schema.UserMessage(b.String()),
	})
	if err != nil {
		return nil, err
	}
	raw := strings.TrimSpace(resp.Content)
	if raw == "" {
		return nil, nil
	}
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, 3)
	for _, ln := range lines {
		ln = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "- "))
		ln = strings.TrimSpace(strings.TrimPrefix(ln, "* "))
		if ln == "" {
			continue
		}
		out = append(out, ln)
		if len(out) >= 3 {
			break
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}
