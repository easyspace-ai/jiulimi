package researchgraph

import (
	"encoding/json"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func init() {
	if err := compose.RegisterSerializableType[State]("lginxResearchState"); err != nil {
		panic(err)
	}
}

// StepType mirrors deer-flow plan steps.
type StepType string

const (
	Research   StepType = "research"
	Processing StepType = "processing"
)

// Step is one plan step.
type Step struct {
	NeedWebSearch bool     `json:"need_web_search"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	StepType      StepType `json:"step_type"`
	ExecutionRes  *string  `json:"execution_res,omitempty"`
}

// Plan is the planner JSON output.
type Plan struct {
	Locale           string `json:"locale"`
	HasEnoughContext bool   `json:"has_enough_context"`
	Thought          string `json:"thought"`
	Title            string `json:"title"`
	Steps            []Step `json:"steps"`
}

// State is compose-local graph state (serialized via checkpoint store).
type State struct {
	Messages                      []*schema.Message `json:"messages,omitempty"`
	Goto                          string            `json:"goto,omitempty"`
	CurrentPlan                   *Plan             `json:"current_plan,omitempty"`
	Locale                        string            `json:"locale,omitempty"`
	PlanIterations                int               `json:"plan_iterations,omitempty"`
	BackgroundInvestigationResults string           `json:"background_investigation_results,omitempty"`
	InterruptFeedback             string            `json:"interrupt_feedback,omitempty"`
	MaxPlanIterations             int               `json:"max_plan_iterations,omitempty"`
	MaxStepNum                    int               `json:"max_step_num,omitempty"`
	AutoAcceptedPlan              bool              `json:"auto_accepted_plan"`
	EnableBackgroundInvestigation bool            `json:"enable_background_investigation"`
}

func (s *State) MarshalJSON() ([]byte, error) {
	type Alias State
	return json.Marshal((*Alias)(s))
}

func (s *State) UnmarshalJSON(b []byte) error {
	type Alias State
	var tmp Alias
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	*s = State(tmp)
	return nil
}
