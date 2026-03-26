package agent

import (
	"context"
	"fmt"

	"lginx/pkg/providers"
	"lginx/pkg/tools"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
)

const defaultMaxIterations = 60

// Builder builds an Eino Agent from AgentSpec
type Builder struct {
	toolRegistry *ToolRegistry
}

// ToolRegistry is a registry for getting tools by name
type ToolRegistry struct{}

// NewToolRegistry creates a new ToolRegistry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{}
}

// GetToolsByName resolves tool bundles registered in pkg/tools (e.g. "file", "git").
func (r *ToolRegistry) GetToolsByName(ctx context.Context, name string) ([]tool.BaseTool, error) {
	return tools.GetToolsByName(name)
}

// NewBuilder creates a new Agent Builder
func NewBuilder() *Builder {
	return &Builder{
		toolRegistry: NewToolRegistry(),
	}
}

// chatModelFromSpec returns a chat model from AgentSpec.Model or environment defaults.
func chatModelFromSpec(ctx context.Context, spec *AgentSpec) (model.ToolCallingChatModel, error) {
	mc := spec.Model
	if mc.Provider == "" && mc.ModelName == "" && mc.APIKey == "" && mc.BaseURL == "" {
		return providers.NewChatModelFromEnv(ctx)
	}
	return providers.NewChatModel(ctx, &providers.Config{
		Provider: providers.Type(mc.Provider),
		APIKey:   mc.APIKey,
		BaseURL:  mc.BaseURL,
		Model:    mc.ModelName,
	})
}

// Build builds an AgentInstance from AgentSpec with Eino ChatModelAgent runtime.
func (b *Builder) Build(ctx context.Context, spec *AgentSpec) (*AgentInstance, error) {
	instance := NewAgentInstance(spec)

	if err := instance.LoadSkills(ctx); err != nil {
		return nil, fmt.Errorf("failed to load skills: %w", err)
	}

	toolList, err := b.LoadTools(ctx, spec)
	if err != nil {
		return nil, err
	}
	instance.Tools = toolList

	chatModel, err := chatModelFromSpec(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("chat model: %w", err)
	}

	cfg := &adk.ChatModelAgentConfig{
		Name:          spec.Name,
		Description:   spec.Description,
		Instruction:   instance.BuildSystemPrompt(),
		Model:         chatModel,
		MaxIterations: defaultMaxIterations,
	}
	if len(toolList) > 0 {
		cfg.ToolsConfig = adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: toolList,
			},
		}
	}

	ag, err := adk.NewChatModelAgent(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("new chat model agent: %w", err)
	}
	instance.Runtime = ag
	return instance, nil
}

// LoadTools loads tools for the agent
func (b *Builder) LoadTools(ctx context.Context, spec *AgentSpec) ([]tool.BaseTool, error) {
	var allTools []tool.BaseTool

	for _, toolName := range spec.ToolNames {
		toolSet, err := b.toolRegistry.GetToolsByName(ctx, toolName)
		if err != nil {
			return nil, fmt.Errorf("failed to get tool %s: %w", toolName, err)
		}
		allTools = append(allTools, toolSet...)
	}

	return allTools, nil
}
