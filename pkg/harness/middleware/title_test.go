package middleware

import (
	"strings"
	"testing"
)

func TestConversationTitleFromUserMessage(t *testing.T) {
	if got := ConversationTitleFromUserMessage("  hello  \n world "); got != "hello world" {
		t.Fatalf("unexpected %q", got)
	}
	var b strings.Builder
	for range 50 {
		b.WriteRune('测')
	}
	got := ConversationTitleFromUserMessage(b.String())
	r := []rune(got)
	if len(r) != 48 {
		t.Fatalf("expected 48 runes, got %d: %q", len(r), got)
	}
	if r[len(r)-1] != '…' {
		t.Fatalf("expected ellipsis suffix, got %q", got)
	}
}
