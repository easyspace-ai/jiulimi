package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cloudwego/eino/compose"
)

// Key prefixes isolate ADK harness checkpoints from future compose research graphs.
const (
	HarnessPrefix  = "harness:"
	ResearchPrefix = "research:"
)

// HarnessKey returns the stable checkpoint id for one harness (ADK) thread per user turn.
// Call ResetHarnessCheckpoint before each new turn so a fresh run does not reuse stale graph state.
func HarnessKey(threadID string) string {
	return HarnessPrefix + threadID
}

// ResearchKey returns the checkpoint id for the research compose graph (one thread).
func ResearchKey(threadID string) string {
	return ResearchPrefix + threadID
}

var (
	defaultMu     sync.RWMutex
	defaultStore  compose.CheckPointStore = newMemoryStore()
	defaultSQLite *SQLiteStore
)

// DefaultStore returns the process-wide CheckPointStore used by harness and (later) research runtime.
// Configure with LGINX_CHECKPOINT_BACKEND=memory|sqlite (default sqlite when LGINX_CHECKPOINT_SQLITE_PATH set, else memory).
func DefaultStore() compose.CheckPointStore {
	defaultMu.RLock()
	s := defaultStore
	defaultMu.RUnlock()
	return s
}

func init() {
	// Lazy init could race; init() reads env once.
	ReinitDefaultFromEnv()
}

// ReinitDefaultFromEnv reloads the default store from environment (mainly for tests).
// LGINX_CHECKPOINT_BACKEND: "memory" forces in-memory; "sqlite" uses file; empty: sqlite if path set, else memory.
// LGINX_CHECKPOINT_SQLITE_PATH: file path (default data/eino_checkpoints.db under LGINX_DATA_DIR or cwd data/).
func ReinitDefaultFromEnv() {
	backend := strings.ToLower(strings.TrimSpace(os.Getenv("LGINX_CHECKPOINT_BACKEND")))
	path := strings.TrimSpace(os.Getenv("LGINX_CHECKPOINT_SQLITE_PATH"))
	if path == "" {
		if d := os.Getenv("LGINX_DATA_DIR"); d != "" {
			path = filepath.Join(d, "eino_checkpoints.db")
		} else {
			path = filepath.Join("data", "eino_checkpoints.db")
		}
	}

	defaultMu.Lock()
	defer defaultMu.Unlock()
	if defaultSQLite != nil {
		_ = defaultSQLite.Close()
		defaultSQLite = nil
	}

	switch backend {
	case "memory":
		defaultStore = newMemoryStore()
		return
	case "sqlite":
		st, err := OpenSQLite(path)
		if err != nil {
			defaultStore = newMemoryStore()
			return
		}
		defaultSQLite = st
		defaultStore = st
		return
	default:
		// Auto: prefer sqlite if we can open (persistence on by default for Deer-style parity).
		st, err := OpenSQLite(path)
		if err != nil {
			defaultStore = newMemoryStore()
			return
		}
		defaultSQLite = st
		defaultStore = st
	}
}

// ResetHarnessCheckpoint removes any persisted ADK checkpoint for this thread before a new user turn.
// Required because ExecuteTurn replays full message history each turn; an old checkpoint would disagree.
// ResetResearchCheckpoint clears a persisted research-graph checkpoint for a thread (e.g. new session).
func ResetResearchCheckpoint(ctx context.Context, threadID string) error {
	key := ResearchKey(threadID)
	defaultMu.RLock()
	s := defaultStore
	defaultMu.RUnlock()
	if r, ok := s.(*memoryStore); ok {
		return r.resetKey(ctx, key)
	}
	if r, ok := s.(*SQLiteStore); ok {
		return r.resetKey(ctx, key)
	}
	return nil
}

func ResetHarnessCheckpoint(ctx context.Context, threadID string) error {
	key := HarnessKey(threadID)
	defaultMu.RLock()
	s := defaultStore
	defaultMu.RUnlock()
	if r, ok := s.(*memoryStore); ok {
		return r.resetKey(ctx, key)
	}
	if r, ok := s.(*SQLiteStore); ok {
		return r.resetKey(ctx, key)
	}
	return nil
}

// ForgetThread removes persisted harness and research checkpoints for a thread (e.g. on DELETE /threads).
func ForgetThread(ctx context.Context, threadID string) error {
	if threadID == "" {
		return nil
	}
	var firstErr error
	if err := ResetHarnessCheckpoint(ctx, threadID); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := ResetResearchCheckpoint(ctx, threadID); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
