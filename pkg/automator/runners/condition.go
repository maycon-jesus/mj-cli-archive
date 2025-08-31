package runners

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type condition struct {
	Type       string      `json:"type"`
	Conditions []condition `json:"conditions,omitempty"`
	Left       string      `json:"left,omitempty"`
	Right      string      `json:"right,omitempty"`
}

type conditionStepData struct {
	Condition condition `json:"condition,omitempty"`
	Then      []string  `json:"then,omitempty"`
	Else      []string  `json:"else,omitempty"`
}

func evaluateCondition(c condition, variables map[string]string) (bool, error) {
	// normalize type to allow case-insensitive matches
	t := strings.ToLower(c.Type)

	switch t {
	case "equals", "not_equals":
		left := utils.ReplaceVariables(c.Left, variables)
		right := utils.ReplaceVariables(c.Right, variables)
		if t == "equals" {
			return left == right, nil
		}
		return left != right, nil

	case "greater_than", "less_than":
		leftStr := utils.ReplaceVariables(c.Left, variables)
		rightStr := utils.ReplaceVariables(c.Right, variables)

		left, err := strconv.ParseInt(leftStr, 10, 64)
		if err != nil {
			return false, err
		}
		right, err := strconv.ParseInt(rightStr, 10, 64)
		if err != nil {
			return false, err
		}

		if t == "greater_than" {
			return left > right, nil
		}
		return left < right, nil

	case "and":
		for _, cond := range c.Conditions {
			result, err := evaluateCondition(cond, variables)
			if err != nil {
				return false, err
			}
			if !result {
				return false, nil
			}
		}
		return true, nil

	case "or":
		for _, cond := range c.Conditions {
			result, err := evaluateCondition(cond, variables)
			if err != nil {
				return false, err
			}
			if result {
				return true, nil
			}
		}
		return false, nil

	default:
		return false, fmt.Errorf("unknown condition type: %s", c.Type)
	}
}

// ConditionRunner implements the StepRunner interface for condition steps
type ConditionRunner struct{}

// GetType returns the step type this runner handles
func (cr *ConditionRunner) GetType() string {
	return "condition"
}

// Execute executes a condition step
func (cr *ConditionRunner) Execute(context api.VariableAccessor, step api.StepAccessor) ([]string, error) {
	logger := step.GetLogger()
	logger.Info("Executing condition step")

	var data conditionStepData
	if err := json.Unmarshal(step.GetData(), &data); err != nil {
		return nil, err
	}

	conditionMet, err := evaluateCondition(data.Condition, context.GetVariables())
	if err != nil {
		logger.Error("Error evaluating condition: %v", err)
		return nil, err
	}

	if conditionMet {
		logger.Info("Condition met, executing 'then' steps")
	} else {
		logger.Info("Condition not met, executing 'else' steps")
	}

	logger.Info("Condition step executed successfully")

	if conditionMet {
		return data.Then, nil
	} else {
		return data.Else, nil
	}
}

// NewConditionRunner creates a new condition runner
func NewConditionRunner() api.StepRunner {
	return &ConditionRunner{}
}
