package middleware

import (
	"log"
	"os"
)

// logMiddlewareNoop logs at most once per request when LGINX_MW_DEBUG=1, so silent TODOs are visible during development.
func logMiddlewareNoop(name, phase string) {
	if os.Getenv("LGINX_MW_DEBUG") != "1" {
		return
	}
	log.Printf("[harness:middleware] %s %s: noop (not implemented)", name, phase)
}
