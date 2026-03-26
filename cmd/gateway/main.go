// Command gateway serves the DeerFlow-style HTTP API for the web UI and clients.
package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"lginx/agents/father"
	"lginx/internal/app/gateway"
	"lginx/pkg/clawhub"
	"lginx/pkg/env"
	"lginx/pkg/harness/client"
	"lginx/pkg/harness/memory"
	"lginx/pkg/harness/middleware"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"
	local "lginx/pkg/harness/sandbox/local"
)

func main() {
	if err := env.Load(); err != nil {
		log.Fatalf("env: %v", err)
	}

	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	if r := os.Getenv("LGINX_ROOT"); r != "" {
		root = r
	}
	dataDir := filepath.Join(root, "data")
	if d := os.Getenv("LGINX_DATA_DIR"); d != "" {
		dataDir = d
	}
	skillsDir := filepath.Join(dataDir, "skills")
	_ = os.MkdirAll(skillsDir, 0755)
	_ = os.MkdirAll(filepath.Join(dataDir, "threads"), 0755)

	dbDriver := os.Getenv("LGINX_DB_DRIVER")
	if dbDriver == "" {
		dbDriver = "sqlite"
	}
	dbDSN := os.Getenv("LGINX_DB_DSN")
	if dbDSN == "" {
		dbDSN = filepath.Join(dataDir, "lginx.db")
	}
	if err := models.InitDB(dbDSN, dbDriver); err != nil {
		log.Fatalf("database: %v", err)
	}

	hub := skillhub.NewSkillHub(models.DB, dataDir)
	f := father.NewFatherAgent(models.DB, hub)

	provider := local.NewLocalProvider(dataDir, skillsDir)
	middleware.RegisterDefaultMiddlewares(provider)

	ts := client.NewInMemoryThreadStore()
	ms := client.NewInMemoryMessageStore()
	resolver := gateway.FatherResolver(f)
	c := client.NewLocalClientWithAgentAndResolver(ts, ms, nil, resolver)

	mem := memory.NewManager(dataDir, gateway.NoopMemoryLLM{})

	addr := ":8080"
	if v := os.Getenv("LGINX_GATEWAY_ADDR"); v != "" {
		addr = v
	}

	srv := gateway.NewServer(c, f, hub, clawhub.NewClient(), dataDir, skillsDir, mem)
	h := withCORS(srv)

	log.Printf("lginx gateway %s (CORS enabled for local dev)", addr)
	log.Fatal(http.ListenAndServe(addr, h))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
