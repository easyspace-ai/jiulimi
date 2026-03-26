package agent

import (
	"context"
	"fmt"

	"lginx/pkg/harness/state"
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
	return tools.GetToolsByName(ctx, name)
}

// NewBuilder creates a new Agent Builder
func NewBuilder() *Builder {
	return &Builder{
		toolRegistry: NewToolRegistry(),
	}
}

// chatModelFromSpec returns a chat model from AgentSpec.Model or environment defaults.
func chatModelFromSpec(ctx context.Context, spec *AgentSpec, rc RuntimeTurnConfig) (model.ToolCallingChatModel, error) {
	mc := spec.Model
	if mc.Provider == "" && mc.ModelName == "" && mc.APIKey == "" && mc.BaseURL == "" {
		cfg := providers.ChatConfigFromEnv()
		cfg.ThinkingEnabled = rc.ThinkingEnabled
		cfg.ReasoningEffort = rc.ReasoningEffort
		return providers.NewChatModel(ctx, cfg)
	}
	return providers.NewChatModel(ctx, &providers.Config{
		Provider:        providers.Type(mc.Provider),
		APIKey:          mc.APIKey,
		BaseURL:         mc.BaseURL,
		Model:           mc.ModelName,
		ThinkingEnabled: rc.ThinkingEnabled,
		ReasoningEffort: rc.ReasoningEffort,
	})
}

// Build builds an AgentInstance from AgentSpec with Eino ChatModelAgent runtime.
// st may be nil (defaults: runtime flags from spec only).
func (b *Builder) Build(ctx context.Context, spec *AgentSpec, st *state.State) (*AgentInstance, error) {
	instance := NewAgentInstance(spec)
	rc := RuntimeFromState(spec, st)

	if err := instance.LoadSkills(ctx); err != nil {
		return nil, fmt.Errorf("failed to load skills: %w", err)
	}

	toolList, err := b.LoadTools(ctx, spec, st)
	if err != nil {
		return nil, err
	}
	instance.Tools = toolList

	chatModel, err := chatModelFromSpec(ctx, spec, rc)
	if err != nil {
		return nil, fmt.Errorf("chat model: %w", err)
	}

	maxIter := defaultMaxIterations
	if st != nil && st.Extra != nil {
		if n, ok := st.Extra[ExtraKeyMaxIterations].(int); ok && n > 0 {
			maxIter = n
		}
	}

	cfg := &adk.ChatModelAgentConfig{
		Name:          spec.Name,
		Description:   spec.Description,
		Instruction:   instance.BuildSystemPrompt(),
		Model:         chatModel,
		MaxIterations: maxIter,
	}
	if rc.SubagentEnabled {
		cfg.Handlers = append(cfg.Handlers, NewSubagentTaskTruncateMiddleware())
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

// LoadTools loads tools for the agent (respects RuntimeTurnConfig on st).
func (b *Builder) LoadTools(ctx context.Context, spec *AgentSpec, st *state.State) ([]tool.BaseTool, error) {
	rc := RuntimeFromState(spec, st)
	var allTools []tool.BaseTool

	for _, toolName := range effectiveToolNames(spec, rc) {
		toolSet, err := b.toolRegistry.GetToolsByName(ctx, toolName)
		if err != nil {
			return nil, fmt.Errorf("failed to get tool %s: %w", toolName, err)
		}
		allTools = append(allTools, toolSet...)
	}

	return allTools, nil
}

func effectiveToolNames(spec *AgentSpec, rc RuntimeTurnConfig) []string {
	if spec == nil {
		return nil
	}
	var out []string
	for _, n := range spec.ToolNames {
		switch n {
		case "task", "spawn":
			if !rc.SubagentEnabled {
				continue
			}
		case "plantodos":
			if !rc.IsPlanMode {
				continue
			}
		}
		out = append(out, n)
	}
	return out
}
