package father

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"lginx/pkg/models"
)

var bootstrapAgentNameRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// BootstrapNameValid is true if name is safe for Deer-style agent ids / directories.
func BootstrapNameValid(name string) bool {
	return bootstrapAgentNameRe.MatchString(strings.TrimSpace(name))
}

// SetupAgentBootstrap is the Deer setup_agent equivalent: writes SOUL/config artifacts and creates the DB row.
func (a *FatherAgent) SetupAgentBootstrap(ctx context.Context, agentName, soul, description string) (*models.Agent, error) {
	agentName = strings.TrimSpace(agentName)
	if agentName == "" {
		return nil, fmt.Errorf("agent_name is required (set tool argument or thread metadata bootstrap_agent_name)")
	}
	if !bootstrapAgentNameRe.MatchString(agentName) {
		return nil, fmt.Errorf("invalid agent_name: use only letters, digits, hyphen and underscore")
	}
	if strings.EqualFold(agentName, DefaultFatherName) {
		return nil, fmt.Errorf("reserved agent name: %s", DefaultFatherName)
	}
	desc := strings.TrimSpace(description)

	var count int64
	if err := a.db.WithContext(ctx).Model(&models.Agent{}).Where("LOWER(name) = ?", strings.ToLower(agentName)).Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, fmt.Errorf("agent name already exists: %s", agentName)
	}

	req := &CreateAgentRequest{
		Name:         agentName,
		Description:  desc,
		SystemPrompt: soul,
		Metadata:     map[string]string{"origin": "setup_agent"},
	}
	created, err := a.CreateAgent(ctx, req)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{"created_by": DefaultFatherAgentID}
	if err := a.db.WithContext(ctx).Model(&models.Agent{}).Where("id = ?", created.ID).Updates(updates).Error; err != nil {
		return nil, err
	}
	return a.GetAgent(ctx, created.ID)
}
