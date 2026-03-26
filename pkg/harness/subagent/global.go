package subagent

import "sync"

var (
	globalMu sync.RWMutex
	globalEx *Executor
)

// SetGlobalExecutor sets the process-wide subagent executor used by the task tool.
func SetGlobalExecutor(e *Executor) {
	globalMu.Lock()
	globalEx = e
	globalMu.Unlock()
}

// GlobalExecutor returns the executor set by SetGlobalExecutor, or nil.
func GlobalExecutor() *Executor {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalEx
}
