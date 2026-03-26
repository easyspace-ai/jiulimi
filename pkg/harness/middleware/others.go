package middleware

import (
	"context"
	"strings"

	"lginx/pkg/harness/sandbox"
	"lginx/pkg/harness/state"
)

// ============================================
// DanglingToolCallMiddleware
// ============================================

// DanglingToolCallMiddleware handles dangling tool calls from interruptions
type DanglingToolCallMiddleware struct {
}

func NewDanglingToolCallMiddleware() *DanglingToolCallMiddleware {
	return &DanglingToolCallMiddleware{}
}

func (m *DanglingToolCallMiddleware) Name() string     { return "dangling_tool_call" }
func (m *DanglingToolCallMiddleware) Priority() int { return 40 }

func (m *DanglingToolCallMiddleware) Before(ctx context.Context, s *state.State) error {
	logMiddlewareNoop(m.Name(), "Before")
	return nil
}

func (m *DanglingToolCallMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}

// ============================================
// SummarizationMiddleware
// ============================================

// SummarizationMiddleware reduces context when approaching token limits
type SummarizationMiddleware struct {
	enabled bool
}

func NewSummarizationMiddleware(enabled bool) *SummarizationMiddleware {
	return &SummarizationMiddleware{enabled: enabled}
}

func (m *SummarizationMiddleware) Name() string     { return "summarization" }
func (m *SummarizationMiddleware) Priority() int { return 50 }

func (m *SummarizationMiddleware) Before(ctx context.Context, s *state.State) error {
	if !m.enabled {
		return nil
	}
	logMiddlewareNoop(m.Name(), "Before")
	return nil
}

func (m *SummarizationMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}

// ============================================
// TodoListMiddleware
// ============================================

// TodoListMiddleware tracks tasks in plan mode
type TodoListMiddleware struct {
	enabled bool
}

func NewTodoListMiddleware(enabled bool) *TodoListMiddleware {
	return &TodoListMiddleware{enabled: enabled}
}

func (m *TodoListMiddleware) Name() string     { return "todo_list" }
func (m *TodoListMiddleware) Priority() int { return 60 }

func (m *TodoListMiddleware) Before(ctx context.Context, s *state.State) error {
	if !m.enabled {
		return nil
	}
	logMiddlewareNoop(m.Name(), "Before")
	return nil
}

func (m *TodoListMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}

// ============================================
// TitleMiddleware
// ============================================

// TitleMiddleware auto-generates conversation titles
type TitleMiddleware struct {
}

func NewTitleMiddleware() *TitleMiddleware {
	return &TitleMiddleware{}
}

func (m *TitleMiddleware) Name() string     { return "title" }
func (m *TitleMiddleware) Priority() int { return 70 }

func (m *TitleMiddleware) Before(ctx context.Context, s *state.State) error {
	return nil
}

// ConversationTitleFromUserMessage trims and truncates the first user turn for thread metadata.
func ConversationTitleFromUserMessage(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}
	content = strings.ReplaceAll(content, "\r", "")
	content = strings.ReplaceAll(content, "\n", " ")
	for strings.Contains(content, "  ") {
		content = strings.ReplaceAll(content, "  ", " ")
	}
	runes := []rune(content)
	const maxRunes = 48
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes-1]) + "…"
}

func (m *TitleMiddleware) After(ctx context.Context, s *state.State) error {
	if s.Title != "" || !s.IsFirstTurn {
		return nil
	}
	s.Title = ConversationTitleFromUserMessage(s.TitleSource)
	return nil
}

// ============================================
// MemoryMiddleware
// ============================================

// MemoryMiddleware queues conversations for memory extraction
type MemoryMiddleware struct {
	enabled bool
}

func NewMemoryMiddleware(enabled bool) *MemoryMiddleware {
	return &MemoryMiddleware{enabled: enabled}
}

func (m *MemoryMiddleware) Name() string     { return "memory" }
func (m *MemoryMiddleware) Priority() int { return 80 }

func (m *MemoryMiddleware) Before(ctx context.Context, s *state.State) error {
	if !m.enabled {
		return nil
	}
	logMiddlewareNoop(m.Name(), "Before")
	return nil
}

func (m *MemoryMiddleware) After(ctx context.Context, s *state.State) error {
	if !m.enabled {
		return nil
	}
	logMiddlewareNoop(m.Name(), "After")
	return nil
}

// ============================================
// ViewImageMiddleware
// ============================================

// ViewImageMiddleware injects image data for vision-capable models
type ViewImageMiddleware struct {
}

func NewViewImageMiddleware() *ViewImageMiddleware {
	return &ViewImageMiddleware{}
}

func (m *ViewImageMiddleware) Name() string     { return "view_image" }
func (m *ViewImageMiddleware) Priority() int { return 90 }

func (m *ViewImageMiddleware) Before(ctx context.Context, s *state.State) error {
	logMiddlewareNoop(m.Name(), "Before")
	return nil
}

func (m *ViewImageMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}

// ============================================
// SubagentLimitMiddleware
// ============================================

// SubagentLimitMiddleware enforces concurrent subagent limits
const MaxConcurrentSubagents = 3

type SubagentLimitMiddleware struct {
}

func NewSubagentLimitMiddleware() *SubagentLimitMiddleware {
	return &SubagentLimitMiddleware{}
}

func (m *SubagentLimitMiddleware) Name() string     { return "subagent_limit" }
func (m *SubagentLimitMiddleware) Priority() int { return 95 }

func (m *SubagentLimitMiddleware) Before(ctx context.Context, s *state.State) error {
	return nil
}

func (m *SubagentLimitMiddleware) After(ctx context.Context, s *state.State) error {
	logMiddlewareNoop(m.Name(), "After")
	return nil
}

// ============================================
// ClarificationMiddleware
// ============================================

// ClarificationMiddleware intercepts clarification requests
// MUST BE LAST IN THE CHAIN!
type ClarificationMiddleware struct {
}

func NewClarificationMiddleware() *ClarificationMiddleware {
	return &ClarificationMiddleware{}
}

func (m *ClarificationMiddleware) Name() string     { return "clarification" }
func (m *ClarificationMiddleware) Priority() int { return 999 } // Must be last!

func (m *ClarificationMiddleware) Before(ctx context.Context, s *state.State) error {
	return nil
}

func (m *ClarificationMiddleware) After(ctx context.Context, s *state.State) error {
	logMiddlewareNoop(m.Name(), "After")
	return nil
}

// ============================================
// Helper: Register All Middlewares
// ============================================

// RegisterDefaultMiddlewares registers all default middlewares
func RegisterDefaultMiddlewares(sandboxProvider sandbox.Provider) {
	Register(NewThreadDataMiddleware("data"))
	Register(NewUploadsMiddleware())
	Register(NewSandboxMiddleware(sandboxProvider))
	Register(NewDanglingToolCallMiddleware())
	Register(NewSummarizationMiddleware(false))
	Register(NewTodoListMiddleware(false))
	Register(NewTitleMiddleware())
	Register(NewMemoryMiddleware(false))
	Register(NewViewImageMiddleware())
	Register(NewSubagentLimitMiddleware())
	Register(NewClarificationMiddleware())
}
