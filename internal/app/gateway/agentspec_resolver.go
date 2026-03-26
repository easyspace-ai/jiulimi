package gateway

import (
	"context"
	"fmt"

	"lginx/agents/father"
	"lginx/pkg/agentstore"
	"lginx/pkg/harness/agent"
	"lginx/pkg/harness/client"
)

// FatherResolver resolves AgentSpec from thread.Metadata["agent_id"] via Father + DB.
func FatherResolver(f *father.FatherAgent) client.AgentSpecResolver {
	return func(ctx context.Context, thread *client.Thread) (*agent.AgentSpec, error) {
		if thread == nil || thread.Metadata == nil {
			return nil, fmt.Errorf("no thread metadata")
		}
		agentID := thread.Metadata["agent_id"]
		if agentID == "" {
			return nil, fmt.Errorf("no agent_id in thread metadata")
		}
		agt, err := f.GetAgent(ctx, agentID)
		if err != nil {
			return nil, err
		}
		skills, err := f.ListAgentSkills(ctx, agentID)
		if err != nil {
			return nil, err
		}
		spec, err := agentstore.AgentSpecFromModel(agt)
		if err != nil {
			return nil, err
		}
		spec.Skills = nil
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
		return spec, nil
	}
}
