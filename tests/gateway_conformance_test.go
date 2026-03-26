package tests

import (
	"context"
	"os"
	"strings"
	"testing"

	"lginx/pkg/harness/client"
)

func hasLLMCredentials() bool {
	return strings.TrimSpace(os.Getenv("LGINX_VOLC_ARK_API_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("FEIKONG_OPENAI_API_KEY")) != ""
}

// TestGatewayConformance tests that the client implements DeerFlow-compatible API
func TestGatewayConformance(t *testing.T) {
	ctx := context.Background()

	// Create in-memory stores
	threadStore := client.NewInMemoryThreadStore()
	messageStore := client.NewInMemoryMessageStore()

	// Create local client
	c := client.NewLocalClient(threadStore, messageStore)

	// Test 1: Create thread
	t.Run("CreateThread", func(t *testing.T) {
		req := &client.CreateThreadRequest{
			Metadata: map[string]string{
				"test": "true",
			},
		}

		thread, err := c.CreateThread(ctx, req)
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}

		if thread.ID == "" {
			t.Error("Expected thread ID to be non-empty")
		}

		if thread.CreatedAt == 0 {
			t.Error("Expected CreatedAt to be non-zero")
		}

		if thread.Metadata["test"] != "true" {
			t.Error("Expected metadata to be preserved")
		}
	})

	// Test 2: Get thread
	t.Run("GetThread", func(t *testing.T) {
		// First create a thread
		createReq := &client.CreateThreadRequest{}
		thread, err := c.CreateThread(ctx, createReq)
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}

		// Then get it
		fetched, err := c.GetThread(ctx, thread.ID)
		if err != nil {
			t.Fatalf("GetThread failed: %v", err)
		}

		if fetched.ID != thread.ID {
			t.Errorf("Expected thread ID %s, got %s", thread.ID, fetched.ID)
		}
	})

	// Test 3: List threads
	t.Run("ListThreads", func(t *testing.T) {
		// Create a few threads
		for i := 0; i < 3; i++ {
			_, err := c.CreateThread(ctx, &client.CreateThreadRequest{})
			if err != nil {
				t.Fatalf("CreateThread failed: %v", err)
			}
		}

		// List them
		req := &client.ListThreadsRequest{Limit: 2}
		resp, err := c.ListThreads(ctx, req)
		if err != nil {
			t.Fatalf("ListThreads failed: %v", err)
		}

		if len(resp.Data) == 0 {
			t.Error("Expected at least one thread")
		}

		if resp.FirstID == "" && len(resp.Data) > 0 {
			t.Error("Expected FirstID to be set")
		}

		if resp.LastID == "" && len(resp.Data) > 0 {
			t.Error("Expected LastID to be set")
		}
	})

	// Test 4: Send message (requires real model credentials)
	t.Run("SendMessage", func(t *testing.T) {
		if !hasLLMCredentials() {
			t.Skip("set LGINX_VOLC_ARK_API_KEY or FEIKONG_OPENAI_API_KEY for LLM integration test")
		}
		// First create a thread
		thread, err := c.CreateThread(ctx, &client.CreateThreadRequest{})
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}

		// Send a message
		req := &client.SendMessageRequest{
			Content: "Hello, world!",
		}

		msg, err := c.SendMessage(ctx, thread.ID, req)
		if err != nil {
			t.Fatalf("SendMessage failed: %v", err)
		}

		if msg.ID == "" {
			t.Error("Expected message ID to be non-empty")
		}

		if msg.ThreadID != thread.ID {
			t.Errorf("Expected thread ID %s, got %s", thread.ID, msg.ThreadID)
		}

		if msg.Role != "assistant" {
			t.Errorf("Expected role 'assistant', got %s", msg.Role)
		}

		if msg.Content == "" {
			t.Error("Expected non-empty assistant content")
		}
	})

	t.Run("StreamMessage", func(t *testing.T) {
		if !hasLLMCredentials() {
			t.Skip("set LGINX_VOLC_ARK_API_KEY or FEIKONG_OPENAI_API_KEY for LLM integration test")
		}
		thread, err := c.CreateThread(ctx, &client.CreateThreadRequest{})
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}
		ch, err := c.StreamMessage(ctx, thread.ID, &client.SendMessageRequest{Content: "ping"})
		if err != nil {
			t.Fatalf("StreamMessage failed: %v", err)
		}
		var gotStart, gotDelta, gotEnd bool
		for ev := range ch {
			switch ev.Type {
			case "message_start":
				gotStart = true
			case "content_delta":
				gotDelta = true
			case "message_end":
				gotEnd = true
			case "error":
				t.Fatalf("stream error: %s", ev.Error)
			}
		}
		if !gotStart || !gotDelta || !gotEnd {
			t.Fatalf("expected message_start, content_delta, message_end; got start=%v delta=%v end=%v", gotStart, gotDelta, gotEnd)
		}
		list, err := c.ListMessages(ctx, thread.ID, &client.ListMessagesRequest{Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(list.Data) < 2 {
			t.Fatalf("expected user+assistant in store, got %d", len(list.Data))
		}
	})

	// Test 5: List messages (uses SendMessage; needs LLM)
	t.Run("ListMessages", func(t *testing.T) {
		if !hasLLMCredentials() {
			t.Skip("set LGINX_VOLC_ARK_API_KEY or FEIKONG_OPENAI_API_KEY for LLM integration test")
		}
		thread, err := c.CreateThread(ctx, &client.CreateThreadRequest{})
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}

		for i := 0; i < 3; i++ {
			_, err := c.SendMessage(ctx, thread.ID, &client.SendMessageRequest{
				Content: "Message " + string(rune('0'+i)),
			})
			if err != nil {
				t.Fatalf("SendMessage failed: %v", err)
			}
		}

		// List them
		req := &client.ListMessagesRequest{Limit: 2}
		resp, err := c.ListMessages(ctx, thread.ID, req)
		if err != nil {
			t.Fatalf("ListMessages failed: %v", err)
		}

		if len(resp.Data) == 0 {
			t.Error("Expected at least one message")
		}
	})

	// Test 6: Delete thread
	t.Run("DeleteThread", func(t *testing.T) {
		// First create a thread
		thread, err := c.CreateThread(ctx, &client.CreateThreadRequest{})
		if err != nil {
			t.Fatalf("CreateThread failed: %v", err)
		}

		// Delete it
		err = c.DeleteThread(ctx, thread.ID)
		if err != nil {
			t.Fatalf("DeleteThread failed: %v", err)
		}

		// Verify it's gone
		_, err = c.GetThread(ctx, thread.ID)
		if err == nil {
			t.Error("Expected GetThread to fail after deletion")
		}
	})
}
