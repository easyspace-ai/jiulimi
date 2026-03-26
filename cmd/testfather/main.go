// Command testfather 用于在无 Web UI / 无 LLM 的情况下验证 Father 创建子 Agent 的后端链路。
//
// 需求覆盖：
//   - 与 cmd/gateway 相同的数据目录、数据库、EnsureDefaultFatherAgent
//   - 与 gateway 相同的 agentbootstrap.RunBootstrap → FatherAgent.SetupAgentBootstrap
//   - 断言：能在 DB 中插入新 Agent，并写入 Deer 风格产物（SOUL.md / config.yaml 等）
//
// 用法示例（在 lginx 模块根目录）：
//
//	go run ./cmd/testfather
//	go run ./cmd/testfather -name my_astock_test
//	LGINX_DATA_DIR=/tmp/lginx-test go run ./cmd/testfather -name smoke01
//
// 若提示名称已存在，换一个 -name 或从 DB / data/agents 清理后再试。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lginx/agents/father"
	"lginx/pkg/env"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"
	"lginx/pkg/tools/agentbootstrap"
)

func main() {
	var (
		agentName   = flag.String("name", "", "新 Agent 唯一名称（字母数字下划线连字符）。为空则自动生成 father_smoke_<unix>")
		description = flag.String("desc", "测试用：Father bootstrap 创建的演示 Agent", "一行描述")
		soul        = flag.String("soul", defaultSoul, "SOUL 正文（system prompt 兼 SOUL.md 内容）；可改用 -soul-file")
		soulFile    = flag.String("soul-file", "", "从文件读取 SOUL 正文（非空则覆盖 -soul）")
	)
	flag.Parse()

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
	_ = os.MkdirAll(skillsDir, 0o755)
	_ = os.MkdirAll(filepath.Join(dataDir, "threads"), 0o755)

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
		log.Fatalf("father agent seed: %v", err)
	}

	agentbootstrap.RunBootstrap = func(ctx context.Context, agentName, soul, description string) (string, error) {
		agt, err := f.SetupAgentBootstrap(ctx, agentName, soul, description)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Agent '%s' created (id=%s). Open it from the Agent list to chat or edit SOUL.md / config.yaml.", agt.Name, agt.ID), nil
	}

	name := strings.TrimSpace(*agentName)
	if name == "" {
		name = fmt.Sprintf("father_smoke_%d", time.Now().Unix())
	}

	body := strings.TrimSpace(*soul)
	if strings.TrimSpace(*soulFile) != "" {
		raw, err := os.ReadFile(*soulFile)
		if err != nil {
			log.Fatalf("read soul file: %v", err)
		}
		body = string(raw)
	}
	if body == "" {
		log.Fatal("soul content is empty")
	}

	ctx := context.Background()
	out, err := agentbootstrap.RunBootstrap(ctx, name, body, strings.TrimSpace(*description))
	if err != nil {
		log.Fatalf("RunBootstrap (same as setup_agent tool): %v", err)
	}

	fmt.Println(out)
	fmt.Printf("dataDir=%s\n", dataDir)
	fmt.Printf("expect artifact dir: %s\n", filepath.Join(dataDir, "agents", name))
}

const defaultSoul = `你是 astock（测试子 Agent），由 cmd/testfather 写入。

## 行为
- 用简短中文回复。
- 仅作连通性测试，不执行真实交易建议。
`
