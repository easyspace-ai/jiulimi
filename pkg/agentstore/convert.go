// Package agentstore bridges persistence (GORM models) and harness agent specs.
package agentstore

import (
	"encoding/json"

	"lginx/pkg/harness/agent"
	"lginx/pkg/models"
)

// AgentFromModel converts models.Agent to harness AgentSpec.
func AgentFromModel(m *models.Agent) *agent.AgentSpec {
	spec := &agent.AgentSpec{
		ID:           m.ID,
		Name:         m.Name,
		Description:  m.Description,
		Version:      m.Version,
		SystemPrompt: m.SystemPrompt,
		IsPublic:     m.IsPublic,
		Enabled:      m.Enabled,
		CreatedBy:    m.CreatedBy,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	if m.ModelConfig != nil {
		if mc, err := models.FromJSONB[agent.ModelConfig](m.ModelConfig); err == nil {
			spec.Model = mc
		}
	}
	if m.ToolNames != nil {
		if t, err := models.FromJSONB[[]string](m.ToolNames); err == nil {
			spec.ToolNames = t
		}
	}
	if m.MCPServers != nil {
		if ms, err := models.FromJSONB[[]agent.MCPServerConfig](m.MCPServers); err == nil {
			spec.MCPServers = ms
		}
	}
	if m.Tags != nil {
		if t, err := models.FromJSONB[[]string](m.Tags); err == nil {
			spec.Tags = t
		}
	}
	for _, skill := range m.Skills {
		spec.Skills = append(spec.Skills, agent.AgentSkillSpec{
			ID:          skill.ID,
			Name:        skill.Name,
			Description: skill.Description,
			Version:     skill.Version,
			StoragePath: skill.StoragePath,
			Enabled:     skill.Enabled,
			SortOrder:   skill.SortOrder,
			SkillLibID:  skill.SkillLibID,
		})
	}
	if len(m.HarnessDefaults) > 0 {
		hd, err := models.FromJSONB[models.HarnessDefaults](m.HarnessDefaults)
		if err == nil {
			spec.ThinkingEnabled = hd.ThinkingEnabled
			spec.PlanMode = hd.IsPlanMode
			spec.SubagentEnabled = hd.SubagentEnabled
			spec.MaxConcurrentSubagents = hd.MaxConcurrentSubagents
			spec.ReasoningEffort = hd.ReasoningEffort
			spec.DeerMode = hd.DeerMode
		}
	}
	return spec
}

// AgentSpecToModel converts AgentSpec to models.Agent.
func AgentSpecToModel(s *agent.AgentSpec) *models.Agent {
	m := &models.Agent{
		ID:           s.ID,
		Name:         s.Name,
		Description:  s.Description,
		Version:      s.Version,
		SystemPrompt: s.SystemPrompt,
		IsPublic:     s.IsPublic,
		Enabled:      s.Enabled,
		CreatedBy:    s.CreatedBy,
		CreatedAt:    s.CreatedAt,
		UpdatedAt:    s.UpdatedAt,
		ModelConfig:  models.ToJSONB(s.Model),
		ToolNames:    models.ToJSONB(s.ToolNames),
		MCPServers:   models.ToJSONB(s.MCPServers),
		Tags:         models.ToJSONB(s.Tags),
	}
	if s != nil && harnessDefaultsAnySet(s) {
		hd := models.HarnessDefaults{
			ThinkingEnabled:        s.ThinkingEnabled,
			IsPlanMode:             s.PlanMode,
			SubagentEnabled:        s.SubagentEnabled,
			MaxConcurrentSubagents: s.MaxConcurrentSubagents,
			ReasoningEffort:        s.ReasoningEffort,
			DeerMode:               s.DeerMode,
		}
		m.HarnessDefaults = models.ToJSONB(hd)
	}
	for _, skill := range s.Skills {
		m.Skills = append(m.Skills, models.AgentSkill{
			ID:          skill.ID,
			Name:        skill.Name,
			Description: skill.Description,
			Version:     skill.Version,
			StoragePath: skill.StoragePath,
			Enabled:     skill.Enabled,
			SortOrder:   skill.SortOrder,
			SkillLibID:  skill.SkillLibID,
		})
	}
	return m
}

// AgentSpecFromModel loads an Agent from DB shape into harness spec (error reserved for future validation).
func AgentSpecFromModel(m *models.Agent) (*agent.AgentSpec, error) {
	return AgentFromModel(m), nil
}

func harnessDefaultsAnySet(s *agent.AgentSpec) bool {
	if s == nil {
		return false
	}
	if s.ThinkingEnabled != nil || s.PlanMode != nil || s.SubagentEnabled != nil {
		return true
	}
	if s.MaxConcurrentSubagents != nil || s.ReasoningEffort != nil || s.DeerMode != nil {
		return true
	}
	return false
}

// HarnessDefaultsJSON returns a JSON-serializable object for API responses (never nil map keys issue).
func HarnessDefaultsJSON(m *models.Agent) map[string]interface{} {
	if m == nil || len(m.HarnessDefaults) == 0 {
		return nil
	}
	data, err := json.Marshal(m.HarnessDefaults)
	if err != nil {
		return nil
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
