package client

import "testing"

func TestIsPlaceholderThreadTitle(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"新会话", true},
		{"会话 5", true},
		{"会话5", true},
		{"Session 2", true},
		{"Chat 1", true},
		{"项目对话", true},
		{"介绍一下洛阳", false},
		{"关于洛阳的介绍", false},
	}
	for _, tt := range tests {
		got := isPlaceholderThreadTitle(tt.in)
		if got != tt.want {
			t.Errorf("%q: got %v want %v", tt.in, got, tt.want)
		}
	}
}
