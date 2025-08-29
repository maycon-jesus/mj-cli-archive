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

func createConditionRunner() api.StepRunnerFactory {
	return api.StepRunnerFactory{
		Type: "condition",
		Execute: func(w api.WorkflowInterface, step api.StepInterface) ([]string, error) {
			logger := step.GetLogger()
			logger.AddLog("Executing condition step", "info")
			var data conditionStepData
			if err := json.Unmarshal(step.GetData(), &data); err != nil {
				return nil, err
			}
			conditionMet, err := evaluateCondition(data.Condition, w.GetVariables())
			if err != nil {
				logger.AddLog(fmt.Sprintf("Error evaluating condition: %v", err), "error")
				return nil, err
			}

			if conditionMet {
				logger.AddLog("Condition met, executing 'then' steps", "info")
			} else {
				logger.AddLog("Condition not met, executing 'else' steps", "info")
			}

			logger.AddLog("Condition step executed successfully", "info")

			if conditionMet {
				return data.Then, nil
			} else {
				return data.Else, nil
			}
		},
	}
}
