// Command gateway serves the DeerFlow-style HTTP API for the web UI and clients.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"lginx/agents/father"
	"lginx/internal/app/gateway"
	"lginx/pkg/bus"
	"lginx/pkg/clawhub"
	"lginx/pkg/env"
	"lginx/pkg/harness/client"
	"lginx/pkg/harness/ingress"
	"lginx/pkg/harness/memory"
	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/subagent"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"
	"lginx/pkg/tools/agentbootstrap"
	"lginx/pkg/tools/scheduler"
	"lginx/pkg/tools/spawn"
	"lginx/pkg/tools/task"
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
	f := father.NewFatherAgent(models.DB, hub, dataDir)
	if err := f.EnsureDefaultFatherAgent(context.Background()); err != nil {
		log.Fatalf("father agent: %v", err)
	}
	if err := gateway.SeedPPTGenerationBundle(context.Background(), hub, f, root); err != nil {
		log.Printf("ppt skill seed: %v", err)
	}
	agentbootstrap.RunBootstrap = func(ctx context.Context, agentName, soul, description string) (string, error) {
		agt, err := f.SetupAgentBootstrap(ctx, agentName, soul, description)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Agent '%s' created (id=%s). Open it from the Agent list to chat or edit SOUL.md / config.yaml.", agt.Name, agt.ID), nil
	}

	provider := local.NewLocalProvider(dataDir, skillsDir)
	middleware.RegisterDefaultMiddlewares(provider)
	ex := subagent.NewExecutorFromEnv(&subagent.HarnessAgentRunner{BaseSpec: nil})
	subagent.SetGlobalExecutor(ex)
	task.RunSubtask = func(ctx context.Context, c task.SubtaskCall) (string, error) {
		label := strings.TrimSpace(c.Description)
		if label == "" {
			label = c.SubagentType
		}
		if label == "" {
			label = "subtask"
		}
		var parentThread string
		if st := middleware.StateFromContext(ctx); st != nil {
			parentThread = st.ThreadID
		}
		return ex.RunTaskSyncExtended(ctx, label, c.Prompt, c.SubagentType, c.MaxTurns, c.Description, parentThread)
	}

	ts := client.NewSQLThreadStore(models.DB)
	ms := client.NewSQLMessageStore(models.DB)
	resolver := gateway.FatherResolver(f)
	mem := memory.NewManager(dataDir, gateway.NoopMemoryLLM{})
	c := client.NewLocalClientWithAgentResolverAndMemory(ts, ms, nil, resolver, mem)
	c.SetManagedModelLookup(gateway.ManagedModelLookup())

	if strings.TrimSpace(os.Getenv("LGINX_BUS_LOOP")) == "1" {
		b := bus.NewMessageBus(128)
		loop := bus.NewLoop(bus.LoopConfig{
			Bus:     b,
			Handler: ingress.HandleInboundWithClient(c),
		})
		go func() {
			if err := loop.Run(context.Background()); err != nil && err != context.Canceled {
				log.Printf("lginx bus loop exited: %v", err)
			}
		}()
		sched, err := scheduler.InitGlobal(dataDir)
		if err != nil {
			log.Printf("scheduler init: %v", err)
		} else if sched != nil {
			sched.SetExecutor(ingress.NewCronToBusExecutor(b))
			sched.Start()
			log.Printf("lginx bus+cron: inbound loop on; cron publishes to LGINX_CRON_BUS_THREAD_ID")
		}
	}

	spawn.RunSpawn = func(ctx context.Context, tasks []string) (any, error) {
		st := middleware.StateFromContext(ctx)
		if st == nil || st.ThreadID == "" {
			return nil, fmt.Errorf("spawn requires active harness thread (missing state)")
		}
		return c.RunSpawnTasks(ctx, st.ThreadID, tasks)
	}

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
