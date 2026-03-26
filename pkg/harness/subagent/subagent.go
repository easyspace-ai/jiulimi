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
	ID        string
	Status    TaskStatus
	AgentName string
	Prompt    string
	Result    string
	Error     string
	CreatedAt time.Time
	StartedAt *time.Time
	EndedAt   *time.Time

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
}

// AgentRunner is the interface for running agents
type AgentRunner interface {
	RunAgent(ctx context.Context, agentName string, prompt string) (string, error)
}

// NewExecutor creates a new subagent Executor
func NewExecutor(agentRunner AgentRunner) *Executor {
	return &Executor{
		schedulerPool:  make(chan struct{}, MaxConcurrentSubagents),
		executionPool:  make(chan struct{}, MaxConcurrentSubagents),
		tasks:          make(map[string]*Task),
		eventListeners: make(map[string]chan<- Event),
		agentRunner:    agentRunner,
	}
}

// SubmitTask submits a new subagent task
func (e *Executor) SubmitTask(ctx context.Context, agentName string, prompt string) (string, error) {
	taskID := generateTaskID()

	task := &Task{
		ID:        taskID,
		Status:    TaskStatusPending,
		AgentName: agentName,
		Prompt:    prompt,
		CreatedAt: time.Now(),
	}

	// Store task
	e.tasksMutex.Lock()
	e.tasks[taskID] = task
	e.tasksMutex.Unlock()

	// Start task in background
	go e.executeTask(task)

	return taskID, nil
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

func (e *Executor) executeTask(task *Task) {
	// Acquire scheduler slot
	e.schedulerPool <- struct{}{}
	defer func() { <-e.schedulerPool }()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), TaskTimeout)
	defer cancel()

	// Update status to running
	now := time.Now()
	e.updateTaskStatus(task, TaskStatusRunning, &now, nil)
	e.broadcastEvent(Event{
		Type:      EventTaskStarted,
		TaskID:    task.ID,
		Timestamp: time.Now(),
		Data: map[string]any{
			"agent_name": task.AgentName,
		},
	})

	// Acquire execution slot
	e.executionPool <- struct{}{}
	defer func() { <-e.executionPool }()

	// Create done channel for result
	done := make(chan struct{})
	var result string
	var execErr error

	go func() {
		defer close(done)
		if e.agentRunner != nil {
			result, execErr = e.agentRunner.RunAgent(ctx, task.AgentName, task.Prompt)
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
			})
		} else {
			task.Result = result
			e.updateTaskStatus(task, TaskStatusCompleted, nil, &endTime)
			e.broadcastEvent(Event{
				Type:      EventTaskCompleted,
				TaskID:    task.ID,
				Timestamp: time.Now(),
				Data: map[string]any{
					"result": result,
				},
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
