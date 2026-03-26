package state

// State is threaded through harness middleware before each agent turn.
//
// Field contract (which middleware owns each field):
//   - ThreadData: ThreadDataMiddleware — per-thread workspace/uploads/outputs paths (tools should prefer WorkspacePath).
//   - Sandbox: SandboxMiddleware — provider acquisition metadata; full handle via middleware.GetSandboxFromContext(ctx).
//   - UploadedFiles: UploadsMiddleware — scanned uploads for this thread.
//   - Title: TitleMiddleware — generated conversation title (first turn).
//   - TitleSource / IsFirstTurn: set by runtime.ExecuteTurn for TitleMiddleware.
//   - Todos: TodoListMiddleware — plan-mode tasks (when implemented).
//   - Artifacts, ViewedImages: reserved for downstream middlewares.
//   - Extra: extension map for app-specific data without forking State.
type State struct {
	ThreadID    string
	ThreadData  ThreadData
	Sandbox     SandboxInfo
	Artifacts   []string
	Title       string
	// TitleSource is the current user message used to derive Title on the first turn.
	TitleSource string
	// IsFirstTurn is true when history was empty before this user message.
	IsFirstTurn bool
	Todos       []TodoItem
	UploadedFiles []string
	ViewedImages map[string]string

	// Extension point for custom state
	Extra map[string]interface{}
}

// ThreadData contains per-thread directory paths
type ThreadData struct {
	WorkspacePath string
	UploadsPath   string
	OutputsPath   string
}

// SandboxInfo contains sandbox environment information
type SandboxInfo struct {
	SandboxID string
	Provider  string
}

// TodoItem represents a task in plan mode
type TodoItem struct {
	ID      string
	Content string
	Done    bool
}

// NewState creates a new empty state
func NewState(threadID string) *State {
	return &State{
		ThreadID:     threadID,
		Extra:        make(map[string]interface{}),
		ViewedImages: make(map[string]string),
	}
}
