package middleware

import (
	"context"
	"os"
	"strconv"
	"strings"

	"lginx/pkg/providers"

	"github.com/cloudwego/eino/schema"
)

func titleFromLLM(ctx context.Context, userLine string) (string, error) {
	m, err := providers.NewChatModelFromEnv(ctx)
	if err != nil {
		return "", err
	}
	resp, err := m.Generate(ctx, []*schema.Message{
		schema.SystemMessage("Reply with a short chat thread title only (max 8 words). No quotes."),
		schema.UserMessage(userLine),
	})
	if err != nil {
		return "", err
	}
	t := strings.TrimSpace(resp.Content)
	maxR := 64
	if v := strings.TrimSpace(os.Getenv("LGINX_TITLE_MAX_RUNES")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 8 {
			maxR = n
		}
	}
	if r := []rune(t); len(r) > maxR {
		t = string(r[:maxR-1]) + "…"
	}
	return t, nil
}
