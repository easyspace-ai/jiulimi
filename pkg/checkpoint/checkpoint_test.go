package checkpoint

import (
	"context"
	"testing"
)

func TestHarnessKeyReset(t *testing.T) {
	t.Setenv("LGINX_CHECKPOINT_BACKEND", "memory")
	ReinitDefaultFromEnv()

	ctx := context.Background()
	key := HarnessKey("t1")
	s := DefaultStore()
	if err := s.Set(ctx, key, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := ResetHarnessCheckpoint(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	_, ok, err := s.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected checkpoint cleared")
	}
}

func TestForgetThreadClearsHarnessAndResearch(t *testing.T) {
	t.Setenv("LGINX_CHECKPOINT_BACKEND", "memory")
	ReinitDefaultFromEnv()

	ctx := context.Background()
	s := DefaultStore()
	hK := HarnessKey("thr")
	rK := ResearchKey("thr")
	_ = s.Set(ctx, hK, []byte("h"))
	_ = s.Set(ctx, rK, []byte("r"))
	if err := ForgetThread(ctx, "thr"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.Get(ctx, hK); ok {
		t.Fatal("harness key should be gone")
	}
	if _, ok, _ := s.Get(ctx, rK); ok {
		t.Fatal("research key should be gone")
	}
}
