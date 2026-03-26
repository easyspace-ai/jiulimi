package openai

import (
	"context"
	"strings"

	openaiModel "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// ChatConfig is OpenAI-compatible model construction input (avoids import cycles with pkg/providers).
type ChatConfig struct {
	APIKey            string
	BaseURL           string
	Model             string
	ThinkingEnabled   bool
	ReasoningEffort   string // minimal/low/medium/high — mapped when ThinkingEnabled
}

// NewChat builds a chat model with optional reasoning (extended thinking) for supported models.
func NewChat(ctx context.Context, c *ChatConfig) (model.ToolCallingChatModel, error) {
	if c == nil {
		c = &ChatConfig{}
	}
	cfg := &openaiModel.ChatModelConfig{
		APIKey:  c.APIKey,
		BaseURL: c.BaseURL,
		Model:   c.Model,
	}
	if c.ThinkingEnabled {
		cfg.ReasoningEffort = mapReasoningEffort(c.ReasoningEffort)
	}
	return openaiModel.NewChatModel(ctx, cfg)
}

func mapReasoningEffort(s string) openaiModel.ReasoningEffortLevel {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "minimal", "low":
		return openaiModel.ReasoningEffortLevelLow
	case "high":
		return openaiModel.ReasoningEffortLevelHigh
	case "medium", "":
		return openaiModel.ReasoningEffortLevelMedium
	default:
		return openaiModel.ReasoningEffortLevelMedium
	}
}
