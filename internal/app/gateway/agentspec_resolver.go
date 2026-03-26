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
		// Father 引导创建会话只能暴露 setup_agent（工具组 father）。若 DB 里 tool_names 为空，
		// 下面这段会错误地注入 task/spawn 等默认工具，模型会误调 task 而永远不执行 setup_agent。
		if agt.ID == father.DefaultFatherAgentID {
			spec.ToolNames = []string{"father"}
		} else if len(spec.ToolNames) == 0 {
			spec.ToolNames = []string{"file", "command", "search", "fetch", "task", "spawn", "todo", "presentfile"}
		}
		return spec, nil
	}
}
