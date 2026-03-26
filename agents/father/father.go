package father

import (
	"context"
	"fmt"
	"os"
	"strings"

	"lginx/pkg/agentstore"
	"lginx/pkg/harness/agent"
	"lginx/pkg/models"
	"lginx/pkg/skillhub"

	"gorm.io/gorm"
)

// metadataToTags converts metadata map to tags array
func metadataToTags(meta map[string]string) []string {
	var tags []string
	for k, v := range meta {
		tags = append(tags, k+":"+v)
	}
	return tags
}

// ============================================
// Father Agent - Creates other Agents
// ============================================

// FatherAgent is the agent that creates other agents
type FatherAgent struct {
	db       *gorm.DB
	skillhub *skillhub.SkillHub
	builder  *agent.Builder
	dataDir  string
}

// NewFatherAgent creates a new FatherAgent; dataDir is used for Deer-style SOUL.md / config.yaml bundles.
func NewFatherAgent(db *gorm.DB, hub *skillhub.SkillHub, dataDir string) *FatherAgent {
	return &FatherAgent{
		db:       db,
		skillhub: hub,
		builder:  agent.NewBuilder(),
		dataDir:  dataDir,
	}
}

// Name returns the agent name
func (a *FatherAgent) Name() string {
	return "father"
}

// Description returns the agent description
func (a *FatherAgent) Description() string {
	return "Father Agent - 创建和管理其他 Agent 的 Agent"
}

// ============================================
// Agent Creation
// ============================================

// CreateAgentRequest is the request to create an agent
type CreateAgentRequest struct {
	Name             string                  `json:"name"`
	Description      string                  `json:"description"`
	SystemPrompt     string                  `json:"system_prompt,omitempty"`
	Model            ModelConfig             `json:"model,omitempty"`
	SkillIDs         []string                `json:"skill_ids,omitempty"`
	ToolNames        []string                `json:"tool_names,omitempty"`
	Metadata         map[string]string       `json:"metadata,omitempty"`
	HarnessDefaults  *models.HarnessDefaults `json:"harness_defaults,omitempty"`
}

// ModelConfig is the model configuration for an agent
type ModelConfig struct {
	Provider  string `json:"provider,omitempty"`
	APIKey    string `json:"api_key,omitempty"`
	BaseURL   string `json:"base_url,omitempty"`
	ModelName string `json:"model_name,omitempty"`
}

// CreateAgent creates a new agent
func (a *FatherAgent) CreateAgent(ctx context.Context, req *CreateAgentRequest) (*models.Agent, error) {
	// Validate request
	if req.Name == "" {
		return nil, fmt.Errorf("agent name is required")
	}
	if strings.EqualFold(strings.TrimSpace(req.Name), DefaultFatherName) {
		return nil, fmt.Errorf("reserved agent name: %s", DefaultFatherName)
	}

	// Create agent model
	agentModel := &models.Agent{
		Name:         req.Name,
		Description:  req.Description,
		SystemPrompt: req.SystemPrompt,
		ModelConfig: models.ToJSONB(map[string]interface{}{
			"provider":   req.Model.Provider,
			"api_key":    req.Model.APIKey,
			"base_url":   req.Model.BaseURL,
			"model_name": req.Model.ModelName,
		}),
		ToolNames: models.ToJSONB(req.ToolNames),
		Tags:      models.ToJSONB(metadataToTags(req.Metadata)),
	}
	if req.HarnessDefaults != nil {
		agentModel.HarnessDefaults = models.ToJSONB(req.HarnessDefaults)
	}

	// Create in database
	if err := a.db.WithContext(ctx).Create(agentModel).Error; err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	// Copy skills to agent
	for _, skillID := range req.SkillIDs {
		if _, err := a.skillhub.CopyToAgent(ctx, skillID, agentModel.ID); err != nil {
			return nil, fmt.Errorf("failed to copy skill %s: %w", skillID, err)
		}
	}

	if err := a.WriteDeerArtifacts(agentModel); err != nil {
		return nil, err
	}

	return agentModel, nil
}

// ============================================
// Agent Management
// ============================================

// ListAgents lists all agents
func (a *FatherAgent) ListAgents(ctx context.Context, includeDisabled bool) ([]*models.Agent, error) {
	var agents []*models.Agent
	query := a.db.WithContext(ctx).Model(&models.Agent{})

	if !includeDisabled {
		query = query.Where("enabled = ?", true)
	}

	err := query.Order("created_at DESC").Find(&agents).Error
	return agents, err
}

// IsAgentNameAvailable reports whether name is unused (case-insensitive), excluding empty name.
func (a *FatherAgent) IsAgentNameAvailable(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return false, nil
	}
	var n int64
	err := a.db.WithContext(ctx).Model(&models.Agent{}).Where("LOWER(name) = ?", strings.ToLower(name)).Count(&n).Error
	return n == 0, err
}

// GetAgent gets an agent by ID
func (a *FatherAgent) GetAgent(ctx context.Context, agentID string) (*models.Agent, error) {
	var agt models.Agent
	err := a.db.WithContext(ctx).First(&agt, "id = ?", agentID).Error
	if err != nil {
		return nil, err
	}
	return &agt, nil
}

// UpdateAgent updates an agent
func (a *FatherAgent) UpdateAgent(ctx context.Context, agentID string, updates map[string]interface{}) (*models.Agent, error) {
	var agt models.Agent
	if err := a.db.WithContext(ctx).First(&agt, "id = ?", agentID).Error; err != nil {
		return nil, err
	}

	if err := a.db.WithContext(ctx).Model(&agt).Updates(updates).Error; err != nil {
		return nil, err
	}

	if err := a.db.WithContext(ctx).First(&agt, "id = ?", agentID).Error; err != nil {
		return nil, err
	}
	_ = a.WriteDeerArtifacts(&agt)
	return &agt, nil
}

// DeleteAgent deletes an agent
func (a *FatherAgent) DeleteAgent(ctx context.Context, agentID string) error {
	agt, err := a.GetAgent(ctx, agentID)
	if err != nil {
		return err
	}
	if agt.ID == DefaultFatherAgentID {
		return fmt.Errorf("cannot delete system Father agent")
	}
	agentName := agt.Name
	if err := a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("agent_id = ?", agentID).Delete(&models.AgentSkill{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Agent{}, "id = ?", agentID).Error
	}); err != nil {
		return err
	}
	a.RemoveDeerArtifacts(agentName)
	return nil
}

// EnableAgent enables or disables an agent
func (a *FatherAgent) EnableAgent(ctx context.Context, agentID string, enabled bool) (*models.Agent, error) {
	return a.UpdateAgent(ctx, agentID, map[string]interface{}{
		"enabled": enabled,
	})
}

// ============================================
// Skill Management for Agents
// ============================================

// AddSkillToAgent adds a skill to an agent
func (a *FatherAgent) AddSkillToAgent(ctx context.Context, agentID string, skillLibID string) (*models.AgentSkill, error) {
	return a.skillhub.CopyToAgent(ctx, skillLibID, agentID)
}

// RemoveSkillFromAgent removes a skill from an agent
func (a *FatherAgent) RemoveSkillFromAgent(ctx context.Context, agentID string, agentSkillID string) error {
	return a.db.WithContext(ctx).Delete(&models.AgentSkill{}, "id = ? AND agent_id = ?", agentSkillID, agentID).Error
}

// ListAgentSkills lists skills for an agent
func (a *FatherAgent) ListAgentSkills(ctx context.Context, agentID string) ([]*models.AgentSkill, error) {
	return a.skillhub.ListAgentSkills(ctx, agentID)
}

// ============================================
// Agent Runtime
// ============================================

// BuildAgent builds a runtime agent instance
func (a *FatherAgent) BuildAgent(ctx context.Context, agentID string) (*agent.AgentInstance, error) {
	// Get agent from database
	agt, err := a.GetAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}

	// Convert to AgentSpec
	spec, err := agentstore.AgentSpecFromModel(agt)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent spec: %w", err)
	}

	// Load agent skills
	skills, err := a.ListAgentSkills(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to load agent skills: %w", err)
	}

	// Add skills to spec
	for _, skill := range skills {
		if !skill.Enabled {
			continue
		}
		spec.Skills = append(spec.Skills, agent.AgentSkillSpec{
			ID:          skill.ID,
			Name:        skill.Name,
			Description: skill.Description,
			Version:     skill.Version,
			Enabled:     skill.Enabled,
			StoragePath: skill.StoragePath,
			SortOrder:   skill.SortOrder,
			SkillLibID:  skill.SkillLibID,
		})
	}

	if os.Getenv("LGINX_STRICT_SKILLS") == "1" {
		if err := skillhub.ValidateAgentSkillFiles(spec); err != nil {
			return nil, fmt.Errorf("skill validation: %w", err)
		}
	}

	// Build the agent instance
	return a.builder.Build(ctx, spec, nil)
}

// ============================================
// System Prompt Template
// ============================================

// GetSystemPrompt returns the Father Agent's system prompt
func (a *FatherAgent) GetSystemPrompt() string {
	return `你是 Father Agent（与 Deer-flow 新建智能体流程对齐）。你只通过对话引导用户设计子 Agent，并在合适时调用工具落盘。

## 流程（须遵守）

1. 用户已在界面侧为新 Agent 选定唯一名字，并通过线程元数据提供给你；你要用这个名字与用户讨论人设与职责，不要擅自改名。
2. 多轮澄清：用途、语气、边界（能做什么 / 不做什么）、是否需要工具与技能等。
3. 当你与用户就「完整 SOUL 正文」和「一行描述」达成一致后，调用 **setup_agent** 工具：
   - soul：写入 SOUL.md 的完整 Markdown（人设、行为规则、输出风格等）。
   - description：一句话描述。
   - agent_name：仅在元数据缺失时填写；若界面上已设置 bootstrap 名字则可留空。

## 工具（极其重要）

- 你在本对话中**仅注册**了 **setup_agent** 这一个工具，没有 task、spawn、file、command 等其它工具；**禁止**在说明里声称使用或「改用」那些工具。
- **setup_agent** — 创建子 Agent：写入 data/agents/<name>/SOUL.md 与 config.yaml，并写入数据库。用户明确确认（如「好的，创建」「创建吧」）后，**当轮必须产生 setup_agent 的函数调用**，并传入完整 soul 与 description；不要只写计划或道歉循环。
- **禁止**用文字假装已调用工具；必须以工具返回成功信息为准。

不要冒充已创建成功；必须以工具执行成功为准。创建后提醒用户可在 Agent 列表中打开该 Agent，并在「文件」中编辑 SOUL.md / config.yaml。`
}
