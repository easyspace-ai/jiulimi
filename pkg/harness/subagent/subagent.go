package subagent

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// ============================================
// Constants
// ============================================

const (
	MaxConcurrentSubagents = 3
	TaskTimeout            = 15 * time.Minute
)

// ============================================
// Event Types
// ============================================

// EventType represents the type of subagent event
type EventType string

const (
	EventTaskStarted    EventType = "task_started"
	EventTaskRunning    EventType = "task_running"
	EventTaskCompleted  EventType = "task_completed"
	EventTaskFailed     EventType = "task_failed"
	EventTaskTimedOut   EventType = "task_timed_out"
)

// Event represents a subagent execution event
type Event struct {
	Type      EventType
	TaskID    string
	Timestamp time.Time
	Data      map[string]any
	Error     string
}

// ============================================
// Task State
// ============================================

// TaskStatus represents the status of a subagent task
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusTimedOut  TaskStatus = "timed_out"
)

// Task represents a subagent task
type Task struct {
	ID             string
	Status         TaskStatus
	AgentName      string
	Prompt         string
	SubagentType   string
	MaxTurns       int
	Result         string
	Error          string
	CreatedAt      time.Time
	StartedAt      *time.Time
	EndedAt        *time.Time
	Description    string // Deer-style short label for logs / SSE
	// ParentThreadID is the harness thread that spawned this task (for SSE routing).
	ParentThreadID string

	// Event channel for SSE
	events chan<- Event
}

// ============================================
// Executor
// ============================================

// Executor manages subagent execution
type Executor struct {
	// Thread pools
	schedulerPool chan struct{}
	executionPool chan struct{}

	// Task management
	tasks      map[string]*Task
	tasksMutex sync.RWMutex

	// Event broadcasting
	eventListeners map[string]chan<- Event
	listenersMutex sync.RWMutex

	// Agent runner interface
	agentRunner AgentRunner
	taskTimeout time.Duration
}

// AgentRunner is the interface for running agents
type AgentRunner interface {
	RunAgent(ctx context.Context, agentName string, prompt string) (string, error)
}

// NewExecutor creates a new subagent Executor with default concurrency and timeout.
func NewExecutor(agentRunner AgentRunner) *Executor {
	return NewExecutorWithLimits(agentRunner, MaxConcurrentSubagents, TaskTimeout)
}

// NewExecutorWithLimits creates an executor with explicit concurrency cap and per-task timeout.
func NewExecutorWithLimits(agentRunner AgentRunner, maxConcurrent int, taskTimeout time.Duration) *Executor {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	if taskTimeout < time.Second {
		taskTimeout = TaskTimeout
	}
	return &Executor{
		schedulerPool:  make(chan struct{}, maxConcurrent),
		executionPool:  make(chan struct{}, maxConcurrent),
		tasks:          make(map[string]*Task),
		eventListeners: make(map[string]chan<- Event),
		agentRunner:    agentRunner,
		taskTimeout:    taskTimeout,
	}
}

// SubmitTask submits a new subagent task. parentCtx bounds the task via WithTimeout.
func (e *Executor) SubmitTask(parentCtx context.Context, agentName string, prompt string) (string, error) {
	return e.SubmitTaskExtended(parentCtx, agentName, prompt, "", 0, "", "")
}

// SubmitTaskExtended includes Deer-style subagent_type and max_turns.
// parentThreadID scopes SSE broadcasts to the parent chat thread (may be empty).
func (e *Executor) SubmitTaskExtended(parentCtx context.Context, agentName, prompt, subagentType string, maxTurns int, description, parentThreadID string) (string, error) {
	taskID := generateTaskID()

	task := &Task{
		ID:             taskID,
		Status:         TaskStatusPending,
		AgentName:      agentName,
		Prompt:         prompt,
		SubagentType:   subagentType,
		MaxTurns:       maxTurns,
		Description:    description,
		ParentThreadID: parentThreadID,
		CreatedAt:      time.Now(),
	}

	// Store task
	e.tasksMutex.Lock()
	e.tasks[taskID] = task
	e.tasksMutex.Unlock()

	if parentCtx == nil {
		parentCtx = context.Background()
	}
	go e.executeTask(parentCtx, task)

	return taskID, nil
}

// RunTaskSync waits until the task finishes and returns the result or an error.
func (e *Executor) RunTaskSync(ctx context.Context, agentName string, prompt string) (string, error) {
	return e.RunTaskSyncExtended(ctx, agentName, prompt, "", 0, "", "")
}

// RunTaskSyncExtended passes subagent profile to the harness runner via context.
func (e *Executor) RunTaskSyncExtended(ctx context.Context, agentName, prompt, subagentType string, maxTurns int, description, parentThreadID string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	taskID, err := e.SubmitTaskExtended(ctx, agentName, prompt, subagentType, maxTurns, description, parentThreadID)
	if err != nil {
		return "", err
	}
	tick := time.NewTicker(40 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-tick.C:
			t, ok := e.GetTask(taskID)
			if !ok {
				continue
			}
			switch t.Status {
			case TaskStatusCompleted:
				return t.Result, nil
			case TaskStatusFailed:
				if t.Error != "" {
					return "", fmt.Errorf("%s", t.Error)
				}
				return "", fmt.Errorf("task failed")
			case TaskStatusTimedOut:
				return "", fmt.Errorf("task timed out")
			}
		}
	}
}

// GetTask gets a task by ID
func (e *Executor) GetTask(taskID string) (*Task, bool) {
	e.tasksMutex.RLock()
	defer e.tasksMutex.RUnlock()
	task, ok := e.tasks[taskID]
	return task, ok
}

// ListTasks lists all tasks
func (e *Executor) ListTasks() []*Task {
	e.tasksMutex.RLock()
	defer e.tasksMutex.RUnlock()

	tasks := make([]*Task, 0, len(e.tasks))
	for _, task := range e.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// SubscribeEvents subscribes to task events
func (e *Executor) SubscribeEvents(listenerID string, events chan<- Event) {
	e.listenersMutex.Lock()
	defer e.listenersMutex.Unlock()
	e.eventListeners[listenerID] = events
}

// UnsubscribeEvents unsubscribes from task events
func (e *Executor) UnsubscribeEvents(listenerID string) {
	e.listenersMutex.Lock()
	defer e.listenersMutex.Unlock()
	delete(e.eventListeners, listenerID)
}

// ============================================
// Internal Methods
// ============================================

func (e *Executor) executeTask(parentCtx context.Context, task *Task) {
	// Acquire scheduler slot
	e.schedulerPool <- struct{}{}
	defer func() { <-e.schedulerPool }()

	timeout := e.taskTimeout
	if timeout <= 0 {
		timeout = TaskTimeout
	}
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	// Update status to running
	now := time.Now()
	e.updateTaskStatus(task, TaskStatusRunning, &now, nil)
	e.broadcastEvent(Event{
		Type:      EventTaskStarted,
		TaskID:    task.ID,
		Timestamp: time.Now(),
		Data: taskStreamData(task, map[string]any{
			"agent_name":    task.AgentName,
			"description":   task.Description,
			"subagent_type": task.SubagentType,
		}),
	})

	// Acquire execution slot
	e.executionPool <- struct{}{}
	defer func() { <-e.executionPool }()

	e.broadcastEvent(Event{
		Type:      EventTaskRunning,
		TaskID:    task.ID,
		Timestamp: time.Now(),
		Data: taskStreamData(task, map[string]any{
			"agent_name": task.AgentName,
		}),
	})

	// Create done channel for result
	done := make(chan struct{})
	var result string
	var execErr error

	go func() {
		defer close(done)
		if e.agentRunner != nil {
			runCtx := ctx
			if task.SubagentType != "" || task.MaxTurns > 0 {
				runCtx = WithRunOptions(ctx, &RunOptions{SubagentType: task.SubagentType, MaxTurns: task.MaxTurns})
			}
			result, execErr = e.agentRunner.RunAgent(runCtx, task.AgentName, task.Prompt)
		} else {
			execErr = fmt.Errorf("no agent runner configured")
		}
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		endTime := time.Now()
		if execErr != nil {
			task.Error = execErr.Error()
			e.updateTaskStatus(task, TaskStatusFailed, nil, &endTime)
			e.broadcastEvent(Event{
				Type:      EventTaskFailed,
				TaskID:    task.ID,
				Timestamp: time.Now(),
				Error:     execErr.Error(),
				Data:      taskStreamData(task, map[string]any{"error": execErr.Error()}),
			})
		} else {
			task.Result = result
			e.updateTaskStatus(task, TaskStatusCompleted, nil, &endTime)
			e.broadcastEvent(Event{
				Type:      EventTaskCompleted,
				TaskID:    task.ID,
				Timestamp: time.Now(),
				Data: taskStreamData(task, map[string]any{
					"result": result,
				}),
			})
		}

	case <-ctx.Done():
		endTime := time.Now()
		task.Error = "task timed out"
		e.updateTaskStatus(task, TaskStatusTimedOut, nil, &endTime)
		e.broadcastEvent(Event{
			Type:      EventTaskTimedOut,
			TaskID:    task.ID,
			Timestamp: time.Now(),
			Error:     "task timed out after 15 minutes",
			Data: taskStreamData(task, map[string]any{
				"error": "task timed out after 15 minutes",
			}),
		})
	}
}

func (e *Executor) updateTaskStatus(task *Task, status TaskStatus, startedAt, endedAt *time.Time) {
	e.tasksMutex.Lock()
	defer e.tasksMutex.Unlock()

	task.Status = status
	if startedAt != nil {
		task.StartedAt = startedAt
	}
	if endedAt != nil {
		task.EndedAt = endedAt
	}
}

func (e *Executor) broadcastEvent(event Event) {
	e.listenersMutex.RLock()
	defer e.listenersMutex.RUnlock()

	for _, listener := range e.eventListeners {
		select {
		case listener <- event:
		default:
			// Don't block if listener is not ready
		}
	}
}

func generateTaskID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}

// taskStreamData builds a payload for SSE (task_id, optional thread_id, timestamp, plus extras).
func taskStreamData(task *Task, extra map[string]any) map[string]any {
	out := map[string]any{
		"task_id":   task.ID,
		"timestamp": time.Now().Unix(),
	}
	if task != nil && task.ParentThreadID != "" {
		out["thread_id"] = task.ParentThreadID
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// ============================================
// JSON Serialization
// ============================================

// MarshalJSON implements json.Marshaler for Task
func (t *Task) MarshalJSON() ([]byte, error) {
	type Alias Task
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(t),
	})
}
