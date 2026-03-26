package father

import (
	"context"
	"errors"

	"lginx/pkg/models"

	"gorm.io/gorm"
)

// EnsureDefaultFatherAgent upserts the system Father agent used for Deer-style bootstrap chat.
func (a *FatherAgent) EnsureDefaultFatherAgent(ctx context.Context) error {
	prompt := a.GetSystemPrompt()
	toolNames := models.ToJSONB([]string{"father"})
	var existing models.Agent
	err := a.db.WithContext(ctx).Where("id = ?", DefaultFatherAgentID).First(&existing).Error
	if err == nil {
		return a.db.WithContext(ctx).Model(&models.Agent{}).Where("id = ?", DefaultFatherAgentID).Updates(map[string]interface{}{
			"system_prompt": prompt,
			"tool_names":    toolNames,
			"enabled":       true,
			"name":          DefaultFatherName,
			"description":   "引导创建与管理子 Agent（与 Deer setup_agent 流程对齐）",
		}).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	ag := &models.Agent{
		ID:           DefaultFatherAgentID,
		Name:         DefaultFatherName,
		Description:  "引导创建与管理子 Agent（与 Deer setup_agent 流程对齐）",
		Version:      "0.1.0",
		SystemPrompt: prompt,
		ToolNames:    toolNames,
		Enabled:      true,
		IsPublic:     false,
	}
	return a.db.WithContext(ctx).Create(ag).Error
}
