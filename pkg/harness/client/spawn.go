package client

import (
	"context"
	"fmt"
	"sync"
	"unicode/utf8"

	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/runtime"
	"lginx/pkg/harness/state"
)

// SpawnTaskResult matches Memoh spawn tool output shape.
type SpawnTaskResult struct {
	Task     string `json:"task"`
	ThreadID string `json:"thread_id,omitempty"`
	Text     string `json:"text"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

func truncateSpawnTitle(s string, maxRunes int) string {
	s = trimOneLine(s)
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	r := []rune(s)
	if len(r) > maxRunes {
		return string(r[:maxRunes-3]) + "..."
	}
	return s
}

func trimOneLine(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			return s[:i]
		}
	}
	return s
}

// StripDelegationTools removes spawn/task so subagent turns cannot recurse (Memoh-style).
func StripDelegationTools(spec *agent.AgentSpec) *agent.AgentSpec {
	if spec == nil {
		return nil
	}
	cp := *spec
	var names []string
	for _, n := range cp.ToolNames {
		if n != "task" && n != "spawn" {
			names = append(names, n)
		}
	}
	cp.ToolNames = names
	return &cp
}

// RunSpawnTasks creates one child thread per task (metadata: agent_id, parent_thread_id, thread_type=subagent),
// persists messages on each child thread, and runs a single harness turn per child in parallel.
func (c *LocalClient) RunSpawnTasks(ctx context.Context, parentThreadID string, tasks []string) (map[string]any, error) {
	if c.threadStore == nil || c.messageStore == nil {
		return nil, fmt.Errorf("thread/message store not configured")
	}
	parent, err := c.threadStore.Get(ctx, parentThreadID)
	if err != nil {
		return nil, fmt.Errorf("parent thread: %w", err)
	}
	agentID := ""
	agentDisp := ""
	if parent.Metadata != nil {
		agentID = parent.Metadata["agent_id"]
		agentDisp = parent.Metadata["agent_display_name"]
	}

	results := make([]SpawnTaskResult, len(tasks))
	var wg sync.WaitGroup
	for i, q := range tasks {
		wg.Add(1)
		go func(idx int, taskPrompt string) {
			defer wg.Done()
			res := SpawnTaskResult{Task: taskPrompt}
			if taskPrompt == "" {
				res.Error = "empty task"
				results[idx] = res
				return
			}
			meta := map[string]string{
				"parent_thread_id": parentThreadID,
				"thread_type":      "subagent",
				"title":            truncateSpawnTitle(taskPrompt, 100),
			}
			if agentID != "" {
				meta["agent_id"] = agentID
			}
			if agentDisp != "" {
				meta["agent_display_name"] = agentDisp
			}
			child, cerr := c.CreateThread(ctx, &CreateThreadRequest{Metadata: meta})
			if cerr != nil {
				res.Error = cerr.Error()
				results[idx] = res
				return
			}
			res.ThreadID = child.ID

			uMsg := &Message{
				ID:        generateID(),
				ThreadID:  child.ID,
				Role:      "user",
				Content:   taskPrompt,
				CreatedAt: nowUnix(),
			}
			if err := c.messageStore.Create(ctx, uMsg); err != nil {
				res.Error = err.Error()
				results[idx] = res
				return
			}

			st := state.NewState(child.ID)
			if c.memory != nil {
				if st.Extra == nil {
					st.Extra = make(map[string]interface{})
				}
				st.Extra["lginx_memory_manager"] = c.memory
			}
			mergeMetaIntoState(st, child, nil)
			spec := c.resolveAgentSpec(ctx, child)
			spec = StripDelegationTools(spec)
			reply, runErr := runtime.ExecuteTurn(ctx, st, spec, nil, taskPrompt, nil)
			if runErr != nil {
				res.Error = runErr.Error()
				results[idx] = res
				return
			}
			_ = c.persistGeneratedThreadTitle(ctx, child.ID, st.Title)
			asst := &Message{
				ID:        generateID(),
				ThreadID:  child.ID,
				Role:      "assistant",
				Content:   reply,
				CreatedAt: nowUnix(),
			}
			if err := c.messageStore.Create(ctx, asst); err != nil {
				res.Error = err.Error()
				results[idx] = res
				return
			}
			res.Text = reply
			res.Success = true
			results[idx] = res
		}(i, q)
	}
	wg.Wait()
	return map[string]any{"results": results}, nil
}
