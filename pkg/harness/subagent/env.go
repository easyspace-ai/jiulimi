package subagent

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// LimitsFromEnv reads optional LGINX_SUBAGENT_MAX and LGINX_SUBAGENT_TIMEOUT_MINUTES.
func LimitsFromEnv() (maxConcurrent int, timeout time.Duration) {
	maxConcurrent = MaxConcurrentSubagents
	timeout = TaskTimeout
	if v := strings.TrimSpace(os.Getenv("LGINX_SUBAGENT_MAX")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxConcurrent = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("LGINX_SUBAGENT_TIMEOUT_MINUTES")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			timeout = time.Duration(n) * time.Minute
		}
	}
	return maxConcurrent, timeout
}

// NewExecutorFromEnv builds an executor with pool sizes and timeout from environment.
func NewExecutorFromEnv(runner AgentRunner) *Executor {
	maxC, timeout := LimitsFromEnv()
	return NewExecutorWithLimits(runner, maxC, timeout)
}
