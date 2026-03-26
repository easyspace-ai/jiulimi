package middleware

import (
	"context"
	"fmt"
	"strings"

	"lginx/pkg/providers"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

// SummarizeHistoryLLM condenses older turns into a short bullet summary for context compression.
func SummarizeHistoryLLM(ctx context.Context, msgs []adk.Message) (string, error) {
	if len(msgs) == 0 {
		return "", nil
	}
	var b strings.Builder
	for _, m := range msgs {
		if m == nil {
			continue
		}
		role := string(m.Role)
		line := strings.TrimSpace(m.Content)
		if line == "" && len(m.UserInputMultiContent) > 0 {
			line = "[multimodal user input]"
		}
		if line == "" && m.Role == schema.Tool {
			line = strings.TrimSpace(m.Content)
			if len(line) > 400 {
				line = line[:400] + "…"
			}
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(line) > 600 {
			line = line[:600] + "…"
		}
		fmt.Fprintf(&b, "%s: %s\n", role, line)
	}
	transcript := b.String()
	const maxTranscript = 30000
	if len(transcript) > maxTranscript {
		transcript = transcript[:maxTranscript] + "\n… [truncated for summarization]"
	}
	cm, err := providers.NewChatModelFromEnv(ctx)
	if err != nil {
		return "", err
	}
	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage(`You compress chat history into a factual summary for the model context.
Output 5–12 bullet lines in the same language as the conversation. Preserve names, numbers, decisions, and open questions.
No preamble; start with "- ".`),
		schema.UserMessage(transcript),
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Content), nil
}

// MessagesCharEstimate rough token-ish budget (~4 chars per token).
func MessagesCharEstimate(msgs []adk.Message) int {
	n := 0
	for _, m := range msgs {
		if m == nil {
			continue
		}
		n += len(m.Content)
		for _, tc := range m.ToolCalls {
			n += len(tc.Function.Name) + len(tc.Function.Arguments)
		}
		for _, p := range m.UserInputMultiContent {
			n += len(p.Text) + 400 // image placeholder cost
		}
	}
	return n
}
