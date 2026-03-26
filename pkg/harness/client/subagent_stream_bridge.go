package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"lginx/pkg/harness/sse"
	"lginx/pkg/harness/subagent"
)

func subagentEventToStreamEvent(ev subagent.Event) (sseType string, data json.RawMessage, ok bool) {
	switch ev.Type {
	case subagent.EventTaskStarted:
		sseType = sse.TaskStarted
	case subagent.EventTaskRunning:
		sseType = sse.TaskRunning
	case subagent.EventTaskCompleted:
		sseType = sse.TaskCompleted
	case subagent.EventTaskFailed:
		sseType = sse.TaskFailed
	case subagent.EventTaskTimedOut:
		sseType = sse.TaskTimedOut
	default:
		return "", nil, false
	}
	m := map[string]any{
		"task_id": ev.TaskID,
		"kind":    string(ev.Type),
	}
	if !ev.Timestamp.IsZero() {
		m["timestamp"] = ev.Timestamp.Unix()
	}
	if ev.Data != nil {
		for k, v := range ev.Data {
			m[k] = v
		}
	}
	if ev.Error != "" {
		m["error"] = ev.Error
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", nil, false
	}
	return sseType, raw, true
}

func subagentPayloadMatchesThread(data json.RawMessage, threadID string) bool {
	if threadID == "" || len(data) == 0 {
		return false
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return false
	}
	tid, _ := m["thread_id"].(string)
	return tid == threadID
}

// runSubagentBridge forwards executor events for this thread until cleanup runs.
// onEvent returns false to stop the forwarder early. cleanup waits for the goroutine.
func runSubagentBridge(ctx context.Context, threadID string, onEvent func(sseType string, payload json.RawMessage) bool) (cleanup func()) {
	ex := subagent.GlobalExecutor()
	if ex == nil || threadID == "" {
		return func() {}
	}
	listenerID := fmt.Sprintf("bridge:%s:%d", threadID, time.Now().UnixNano())
	subCh := make(chan subagent.Event, 64)
	ex.SubscribeEvents(listenerID, subCh)
	subStop := make(chan struct{})
	var subWG sync.WaitGroup
	subWG.Add(1)
	go func() {
		defer subWG.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-subStop:
				return
			case ev, ok := <-subCh:
				if !ok {
					return
				}
				typ, payload, ok2 := subagentEventToStreamEvent(ev)
				if !ok2 || typ == "" {
					continue
				}
				if !subagentPayloadMatchesThread(payload, threadID) {
					continue
				}
				if !onEvent(typ, payload) {
					return
				}
			}
		}
	}()
	return func() {
		close(subStop)
		subWG.Wait()
		ex.UnsubscribeEvents(listenerID)
	}
}

// subagentEventPlainAppend appends Markdown lines (aligned with frontend formatSubagentTaskLine) for non-stream replies.
func subagentEventPlainAppend(sb *strings.Builder, sseType string, payload json.RawMessage) {
	var m map[string]any
	if err := json.Unmarshal(payload, &m); err != nil {
		return
	}
	tid, _ := m["task_id"].(string)
	if tid == "" {
		return
	}
	desc := strings.TrimSpace(strFromAny(m["description"]))
	if desc == "" {
		desc = strings.TrimSpace(strFromAny(m["agent_name"]))
	}
	if desc == "" {
		desc = "subagent"
	}
	subTypeExtra := ""
	if st := strings.TrimSpace(strFromAny(m["subagent_type"])); st != "" {
		subTypeExtra = " (" + st + ")"
	}
	switch sseType {
	case sse.TaskStarted:
		sb.WriteString("\n\n*[subagent start] ")
		sb.WriteString(desc)
		sb.WriteString(subTypeExtra)
		sb.WriteString(" — `")
		sb.WriteString(tid)
		sb.WriteString("`*\n")
	case sse.TaskRunning:
		// omit — noisy for plain-text history
	case sse.TaskCompleted:
		sb.WriteString("\n\n*[subagent done] ")
		sb.WriteString(desc)
		sb.WriteString(" — `")
		sb.WriteString(tid)
		sb.WriteString("`*")
		r := strings.TrimSpace(strFromAny(m["result"]))
		if len(r) > 400 {
			r = r[:400] + "…"
		}
		if r != "" {
			sb.WriteString("\n\n")
			sb.WriteString(r)
		}
		sb.WriteString("\n")
	case sse.TaskFailed, sse.TaskTimedOut:
		sb.WriteString("\n\n*[subagent ")
		if sseType == sse.TaskFailed {
			sb.WriteString("failed")
		} else {
			sb.WriteString("timed_out")
		}
		sb.WriteString("] ")
		sb.WriteString(desc)
		sb.WriteString(" — ")
		errMsg := strings.TrimSpace(strFromAny(m["error"]))
		if errMsg == "" {
			errMsg = "failed"
		}
		sb.WriteString(errMsg)
		sb.WriteString("*\n")
	}
}

func strFromAny(v any) string {
	if v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}
