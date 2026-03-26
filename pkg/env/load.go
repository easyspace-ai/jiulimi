// Package env loads optional .env files into the process environment (os.Getenv).
package env

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// Well-known variable names (use in .env and code).
const (
	VolcArkAPIKey    = "LGINX_VOLC_ARK_API_KEY"
	VolcArkBaseURL   = "LGINX_VOLC_ARK_BASE_URL"
	VolcArkModel     = "LGINX_VOLC_ARK_MODEL"
	FirecrawlAPIKey  = "FIRECRAWL_API_KEY"
	FirecrawlBaseURL = "FIRECRAWL_BASE_URL"
	TavilyAPIKey     = "TAVILY_API_KEY"
)

// Load reads the first existing candidate path and merges into the environment.
// Missing files are not an error. LGINX_ENV_FILE overrides search order.
func Load() error {
	var candidates []string
	if p := strings.TrimSpace(os.Getenv("LGINX_ENV_FILE")); p != "" {
		candidates = append(candidates, p)
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	candidates = append(candidates,
		filepath.Join(wd, ".env"),
		filepath.Join(wd, "lginx", ".env"),
	)
	// Running from repo root: lginx/cmd/gateway → ../../lginx/.env not needed; gateway runs from lginx/
	for _, p := range candidates {
		if p == "" {
			continue
		}
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			continue
		}
		if err := godotenv.Load(p); err != nil {
			return fmt.Errorf("env: %s: %w", p, err)
		}
		log.Printf("lginx: loaded .env from %s", p)
		return nil
	}
	return nil
}
