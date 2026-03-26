package providers

import (
	"context"
	"os"
	"strconv"
	"strings"

	claudemodel "github.com/cloudwego/eino-ext/components/model/claude"
	geminimodel "github.com/cloudwego/eino-ext/components/model/gemini"
	"github.com/cloudwego/eino/components/model"
	"google.golang.org/genai"
)

func newClaudeChatModel(ctx context.Context, cfg *Config) (model.ToolCallingChatModel, error) {
	maxTok := 8192
	if v := strings.TrimSpace(os.Getenv("LGINX_CLAUDE_MAX_TOKENS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxTok = n
		}
	}
	c := &claudemodel.Config{
		APIKey:    cfg.APIKey,
		Model:     cfg.Model,
		MaxTokens: maxTok,
	}
	if strings.TrimSpace(cfg.BaseURL) != "" {
		b := cfg.BaseURL
		c.BaseURL = &b
	}
	if cfg.ThinkingEnabled {
		c.Thinking = &claudemodel.Thinking{
			Enable:       true,
			BudgetTokens: claudeThinkingBudget(cfg),
		}
	}
	return claudemodel.NewChatModel(ctx, c)
}

func claudeThinkingBudget(cfg *Config) int {
	if v := strings.TrimSpace(os.Getenv("LGINX_CLAUDE_THINKING_BUDGET")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	switch strings.ToLower(strings.TrimSpace(cfg.ReasoningEffort)) {
	case "minimal", "low":
		return 4096
	case "medium":
		return 10000
	case "high":
		return 16000
	default:
		return 10000
	}
}

func newGeminiChatModel(ctx context.Context, cfg *Config) (model.ToolCallingChatModel, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}
	gcfg := &geminimodel.Config{
		Client: client,
		Model:  cfg.Model,
	}
	if cfg.ThinkingEnabled {
		tc := &genai.ThinkingConfig{IncludeThoughts: true}
		if v := strings.TrimSpace(os.Getenv("LGINX_GEMINI_THINKING_BUDGET")); v != "" {
			if n, err := strconv.ParseInt(v, 10, 32); err == nil && n >= 0 {
				nb := int32(n)
				tc.ThinkingBudget = &nb
			}
		}
		gcfg.ThinkingConfig = tc
	}
	return geminimodel.NewChatModel(ctx, gcfg)
}
