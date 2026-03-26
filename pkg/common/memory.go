package common

import (
	"context"

	"github.com/cloudwego/eino/compose"
)

// NewInMemoryStore creates an in-process CheckPoint store for Eino Runners.
// State does not survive process restarts; use a compose.CheckPointStore backed by disk/DB
// when aligning with Deer-style cross-turn graph persistence.
func NewInMemoryStore() compose.CheckPointStore {
	return &inMemoryStore{
		mem: map[string][]byte{},
	}
}

type inMemoryStore struct {
	mem map[string][]byte
}

func (i *inMemoryStore) Set(ctx context.Context, key string, value []byte) error {
	i.mem[key] = value
	return nil
}

func (i *inMemoryStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, ok := i.mem[key]
	return v, ok, nil
}
