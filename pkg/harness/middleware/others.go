package middleware

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"

	"lginx/pkg/harness/memory"
	"lginx/pkg/harness/sandbox"
	"lginx/pkg/harness/state"
	"lginx/pkg/tools/todo"
)

// ExtraKeyUserImageParts stores []schema.MessageInputPart in state.Extra for runtime user multimodal merge (ViewImage).
const ExtraKeyUserImageParts = "user_input_image_parts"

// ExtraKeyTurnUserFiles lists image filenames from the latest user message (Message.Files) for ViewImage merge.
const ExtraKeyTurnUserFiles = "lginx_turn_user_files"

func loadTodoItemsFromWorkspace(workspace string) ([]state.TodoItem, error) {
	if strings.TrimSpace(workspace) == "" {
		return nil, nil
	}
	p := filepath.Join(workspace, "todos.json")
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	type simple struct {
		Content string `json:"content"`
		Done    bool   `json:"done"`
		Status  string `json:"status"`
		Title   string `json:"title"`
	}
	var simpleList []simple
	if err := json.Unmarshal(data, &simpleList); err == nil && len(simpleList) > 0 {
		items := make([]state.TodoItem, 0, len(simpleList))
		for i, t := range simpleList {
			content := strings.TrimSpace(t.Content)
			if content == "" {
				content = strings.TrimSpace(t.Title)
			}
			st := strings.ToLower(strings.TrimSpace(t.Status))
			if st == "" && t.Done {
				st = "completed"
			}
			if st == "" {
				st = "pending"
			}
			items = append(items, state.TodoItem{
				ID:      fmt.Sprintf("t%d", i+1),
				Content: content,
				Done:    t.Done || st == "completed",
				Status:  st,
			})
		}
		return items, nil
	}
	var list todo.TodoList
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	items := make([]state.TodoItem, 0, len(list.Todos))
	for _, t := range list.Todos {
		items = append(items, state.TodoItem{
			ID:      t.ID,
			Content: t.Title,
			Done:    t.Status == "completed",
			Status:  t.Status,
		})
	}
	return items, nil
}

func normalizeConversationTitle(t string) string {
	t = strings.TrimSpace(t)
	t = strings.Trim(t, "\"'`「」")
	for strings.Contains(t, "  ") {
		t = strings.ReplaceAll(t, "  ", " ")
	}
	runes := []rune(t)
	if len(runes) > 72 {
		t = string(runes[:71]) + "…"
	}
	return t
}

func imageMIMEFromExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "image/png"
	}
}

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
	if s == nil || len(s.TurnHistory) == 0 {
		return nil
	}
	s.TurnHistory = RepairDanglingToolCalls(s.TurnHistory)
	return nil
}

func (m *DanglingToolCallMiddleware) After(ctx context.Context, s *state.State) error {
	return nil
}

// ============================================
// SummarizationMiddleware
// ============================================

// SummarizationMiddleware reduces context when messages or estimated chars exceed limits (Deer-style).
// Modes: "" / "0" off; "truncate" / "1" drop old with note; "llm" summarize older prefix via LLM.
// Env: LGINX_SUMMARIZE, LGINX_SUMMARIZE_MAX_MESSAGES (default 80), LGINX_SUMMARIZE_KEEP_TAIL (default 24),
// LGINX_SUMMARIZE_MAX_CHARS (optional; e.g. 100000 triggers compress when estimate exceeds).
type SummarizationMiddleware struct {
	mode     string
	maxMsgs  int
	keepTail int
	maxChars int
}

// NewSummarizationMiddlewareFromEnv registers Deer-style summarization from LGINX_SUMMARIZE*.
func NewSummarizationMiddlewareFromEnv() *SummarizationMiddleware {
	raw := strings.TrimSpace(strings.ToLower(os.Getenv("LGINX_SUMMARIZE")))
	switch raw {
	case "", "0", "false", "no", "off":
		return &SummarizationMiddleware{mode: ""}
	case "1", "true", "yes", "truncate":
		raw = "truncate"
	case "llm":
		// ok
	default:
		if raw != "" {
			raw = "truncate"
		}
	}
	maxMsgs := 80
	if v := strings.TrimSpace(os.Getenv("LGINX_SUMMARIZE_MAX_MESSAGES")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxMsgs = n
		}
	}
	keepTail := 24
	if v := strings.TrimSpace(os.Getenv("LGINX_SUMMARIZE_KEEP_TAIL")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			keepTail = n
		}
	}
	maxChars := 0
	if v := strings.TrimSpace(os.Getenv("LGINX_SUMMARIZE_MAX_CHARS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxChars = n
		}
	}
	return &SummarizationMiddleware{mode: raw, maxMsgs: maxMsgs, keepTail: keepTail, maxChars: maxChars}
}

func (m *SummarizationMiddleware) Name() string     { return "summarization" }
func (m *SummarizationMiddleware) Priority() int { return 50 }

func (m *SummarizationMiddleware) Before(ctx context.Context, s *state.State) error {
	if m.mode == "" || len(s.TurnHistory) == 0 {
		return nil
	}
	est := MessagesCharEstimate(s.TurnHistory)
	overMsgs := len(s.TurnHistory) > m.maxMsgs
	overChars := m.maxChars > 0 && est > m.maxChars
	if !overMsgs && !overChars {
		return nil
	}
	if len(s.TurnHistory) <= m.keepTail {
		return nil
	}
	headLen := len(s.TurnHistory) - m.keepTail
	head := append([]adk.Message(nil), s.TurnHistory[:headLen]...)
	tail := append([]adk.Message(nil), s.TurnHistory[headLen:]...)

	if m.mode == "llm" {
		summary, err := SummarizeHistoryLLM(ctx, head)
		if err == nil && strings.TrimSpace(summary) != "" {
			note := schema.SystemMessage("Earlier conversation (summarized):\n" + summary)
			s.TurnHistory = append([]adk.Message{note}, tail...)
			return nil
		}
		// fall through to truncate
	}
	note := fmt.Sprintf("Earlier turns omitted for length (%d messages compressed). Key detail may be missing.", headLen)
	s.TurnHistory = append([]adk.Message{schema.SystemMessage(note)}, tail...)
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
	_ = ctx
	if !m.enabled {
		return nil
	}
	if !IsPlanMode(s) {
		return nil
	}
	ws := strings.TrimSpace(s.ThreadData.WorkspacePath)
	if ws != "" && len(s.Todos) == 0 {
		if items, err := loadTodoItemsFromWorkspace(ws); err == nil && len(items) > 0 {
			s.Todos = items
		}
	}
	if len(s.Todos) == 0 {
		return nil
	}
	var lines []string
	for _, it := range s.Todos {
		mark := " "
		if it.Done || strings.EqualFold(it.Status, "completed") {
			mark = "x"
		}
		st := strings.TrimSpace(it.Status)
		if st != "" {
			lines = append(lines, fmt.Sprintf("- [%s] (%s) %s", mark, st, strings.TrimSpace(it.Content)))
		} else {
			lines = append(lines, fmt.Sprintf("- [%s] %s", mark, strings.TrimSpace(it.Content)))
		}
	}
	prefix := schema.SystemMessage("Current todo list (plan mode):\n" + strings.Join(lines, "\n"))
	s.TurnHistory = append([]adk.Message{prefix}, s.TurnHistory...)
	return nil
}

func (m *TodoListMiddleware) After(ctx context.Context, s *state.State) error {
	_ = ctx
	if !m.enabled {
		return nil
	}
	if !IsPlanMode(s) {
		return nil
	}
	if strings.TrimSpace(s.ThreadData.WorkspacePath) == "" {
		return nil
	}
	items, err := loadTodoItemsFromWorkspace(s.ThreadData.WorkspacePath)
	if err != nil || len(items) == 0 {
		return nil
	}
	s.Todos = items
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
	if os.Getenv("LGINX_TITLE_LLM") == "1" {
		if t, err := titleFromLLM(ctx, s.TitleSource); err == nil && strings.TrimSpace(t) != "" {
			s.Title = normalizeConversationTitle(t)
			return nil
		}
	}
	s.Title = normalizeConversationTitle(ConversationTitleFromUserMessage(s.TitleSource))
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
	_ = ctx
	if !m.enabled {
		return nil
	}
	if strings.TrimSpace(os.Getenv("LGINX_MEMORY_INJECT")) == "0" {
		return nil
	}
	raw, _ := s.Extra["lginx_memory_manager"].(*memory.Manager)
	if raw == nil {
		return nil
	}
	q := strings.TrimSpace(s.TitleSource)
	if q == "" {
		return nil
	}
	hits := raw.Search(q, 8)
	if len(hits) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("Relevant stored memory facts (use when helpful; do not invent beyond this list):\n")
	for _, e := range hits {
		line := strings.TrimSpace(e.Summary)
		if line == "" {
			line = strings.TrimSpace(e.Detail)
		}
		if line == "" {
			continue
		}
		b.WriteString("- ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	if b.Len() == 0 {
		return nil
	}
	sys := schema.SystemMessage(b.String())
	s.TurnHistory = append([]adk.Message{sys}, s.TurnHistory...)
	return nil
}

func (m *MemoryMiddleware) After(ctx context.Context, s *state.State) error {
	if !m.enabled || s.ClarificationHalt {
		return nil
	}
	raw, _ := s.Extra["lginx_memory_manager"].(*memory.Manager)
	if raw == nil {
		return nil
	}
	user := strings.TrimSpace(s.TitleSource)
	asst := strings.TrimSpace(s.LastAssistantReply)
	if user == "" && asst == "" {
		return nil
	}
	raw.ExtractAndStore(ctx, []memory.Message{
		{Role: "user", Content: user},
		{Role: "assistant", Content: asst},
	}, s.ThreadID)
	raw.FlushDebounceNow(ctx)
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
	_ = ctx
	if s.ThreadData.UploadsPath == "" {
		return nil
	}
	if s.ViewedImages == nil {
		s.ViewedImages = make(map[string]string)
	}
	if s.Extra == nil {
		s.Extra = make(map[string]interface{})
	}
	fileNames := append([]string(nil), s.UploadedFiles...)
	if raw, ok := s.Extra[ExtraKeyTurnUserFiles].([]string); ok && len(raw) > 0 {
		seen := make(map[string]struct{}, len(fileNames)+len(raw))
		var merged []string
		for _, n := range fileNames {
			if n == "" {
				continue
			}
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = struct{}{}
			merged = append(merged, n)
		}
		for _, n := range raw {
			if n == "" {
				continue
			}
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = struct{}{}
			merged = append(merged, n)
		}
		fileNames = merged
	}
	var imageParts []schema.MessageInputPart
	for _, name := range fileNames {
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		default:
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.ThreadData.UploadsPath, name))
		if err != nil || len(b) > 4<<20 {
			continue
		}
		b64 := base64.StdEncoding.EncodeToString(b)
		s.ViewedImages[name] = b64
		mime := imageMIMEFromExt(ext)
		b64Copy := b64
		imageParts = append(imageParts, schema.MessageInputPart{
			Type: schema.ChatMessagePartTypeImageURL,
			Image: &schema.MessageInputImage{
				MessagePartCommon: schema.MessagePartCommon{
					Base64Data: &b64Copy,
					MIMEType:   mime,
				},
			},
		})
	}
	if len(imageParts) > 0 {
		s.Extra[ExtraKeyUserImageParts] = imageParts
	} else {
		delete(s.Extra, ExtraKeyUserImageParts)
	}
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
	_ = ctx
	if s.Extra == nil {
		return nil
	}
	n, ok := s.Extra["task_call_count"].(int)
	if ok && n > MaxConcurrentSubagents {
		s.Extra["subagent_limit_exceeded"] = true
	}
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
	// ClarificationHalt is set from runtime.ExecuteTurn when a clarification tool_result is observed.
	// Reserved for downstream (persistence, UI); graph execution already completed one Run().
	_ = ctx
	_ = s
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
	Register(NewSummarizationMiddlewareFromEnv())
	Register(NewTodoListMiddleware(true))
	Register(NewTitleMiddleware())
	Register(NewMemoryMiddleware(true))
	Register(NewViewImageMiddleware())
	Register(NewSubagentLimitMiddleware())
	Register(NewClarificationMiddleware())
}
