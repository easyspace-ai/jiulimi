package openai

import (
	"context"

	"github.com/cloudwego/eino/components/model"
)

// New 创建 OpenAI 及兼容 API 的聊天模型（不启用 extended reasoning）。
func New(ctx context.Context, apiKey, baseURL, modelName string) (model.ToolCallingChatModel, error) {
	return NewChat(ctx, &ChatConfig{APIKey: apiKey, BaseURL: baseURL, Model: modelName})
}
