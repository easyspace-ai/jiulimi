package checkpoint

import (
	"context"
	"sync"

	"github.com/cloudwego/eino/compose"
)

// memoryStore is a process-wide in-memory CheckPointStore (thread-safe).
type memoryStore struct {
	mu sync.RWMutex
	m  map[string][]byte
}

func newMemoryStore() *memoryStore {
	return &memoryStore{m: make(map[string][]byte)}
}

func (s *memoryStore) Get(ctx context.Context, checkPointID string) ([]byte, bool, error) {
	_ = ctx
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[checkPointID]
	if !ok {
		return nil, false, nil
	}
	out := make([]byte, len(v))
	copy(out, v)
	return out, true, nil
}

func (s *memoryStore) Set(ctx context.Context, checkPointID string, checkPoint []byte) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]byte, len(checkPoint))
	copy(cp, checkPoint)
	s.m[checkPointID] = cp
	return nil
}

func (s *memoryStore) resetKey(_ context.Context, checkPointID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, checkPointID)
	return nil
}

var _ compose.CheckPointStore = (*memoryStore)(nil)
