package researchgraph

import (
	"encoding/json"
	"strings"
)

// parsePlanFromModelContent strips ```json fences and decodes a Plan.
func parsePlanFromModelContent(content string, plan *Plan) error {
	s := strings.TrimSpace(content)
	s = stripCodeFence(s)
	return json.Unmarshal([]byte(s), plan)
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) < 2 {
		return s
	}
	// drop first ``` or ```json line
	start := 1
	end := len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "```" {
			end = i
			break
		}
	}
	if end <= start {
		return strings.Join(lines[start:], "\n")
	}
	return strings.Join(lines[start:end], "\n")
}
