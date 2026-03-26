package father

import (
	"context"
	"fmt"
	"os"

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
}

// NewFatherAgent creates a new FatherAgent
func NewFatherAgent(db *gorm.DB, skillhub *skillhub.SkillHub) *FatherAgent {
	return &FatherAgent{
		db:       db,
		skillhub: skillhub,
		builder:  agent.NewBuilder(),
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
	Name        string            `json:"name"`
	Description string            `json:"description"`
	SystemPrompt string           `json:"system_prompt,omitempty"`
	Model       ModelConfig       `json:"model,omitempty"`
	SkillIDs    []string          `json:"skill_ids,omitempty"`
	ToolNames   []string          `json:"tool_names,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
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

	return &agt, nil
}

// DeleteAgent deletes an agent
func (a *FatherAgent) DeleteAgent(ctx context.Context, agentID string) error {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete agent skills first
		if err := tx.Where("agent_id = ?", agentID).Delete(&models.AgentSkill{}).Error; err != nil {
			return err
		}

		// Delete agent
		return tx.Delete(&models.Agent{}, "id = ?", agentID).Error
	})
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
	return a.builder.Build(ctx, spec)
}

// ============================================
// System Prompt Template
// ============================================

// GetSystemPrompt returns the Father Agent's system prompt
func (a *FatherAgent) GetSystemPrompt() string {
	return `你是 Father Agent，一个专门用来创建和管理其他 Agent 的超级 Agent。

## 你的职责

1. **创建 Agent** - 根据用户需求创建专门的 Agent
2. **管理 Agent** - 列表、查看、更新、删除 Agent
3. **配置 Skill** - 为 Agent 添加和管理 Skills
4. **构建运行时** - 将数据库中的 Agent 配置转换为可运行的实例

## 可用工具

- create_agent - 创建新 Agent
- list_agents - 列出所有 Agent
- get_agent - 获取 Agent 详情
- update_agent - 更新 Agent 配置
- delete_agent - 删除 Agent
- add_skill_to_agent - 为 Agent 添加 Skill
- remove_skill_from_agent - 从 Agent 移除 Skill
- list_agent_skills - 列出 Agent 的 Skills

## 创建 Agent 的最佳实践

1. 先了解用户需求，明确 Agent 的用途
2. 选择合适的 Skills
3. 配置适合的模型
4. 编写清晰的 System Prompt

记住：你创建的每个 Agent 都应该有明确的单一职责。`
}
