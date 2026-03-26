// Package agentstore bridges persistence (GORM models) and harness agent specs.
package agentstore

import (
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
		})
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
	for _, skill := range s.Skills {
		m.Skills = append(m.Skills, models.AgentSkill{
			ID:          skill.ID,
			Name:        skill.Name,
			Description: skill.Description,
			Version:     skill.Version,
			StoragePath: skill.StoragePath,
			Enabled:     skill.Enabled,
			SortOrder:   skill.SortOrder,
		})
	}
	return m
}

// AgentSpecFromModel loads an Agent from DB shape into harness spec (error reserved for future validation).
func AgentSpecFromModel(m *models.Agent) (*agent.AgentSpec, error) {
	return AgentFromModel(m), nil
}
