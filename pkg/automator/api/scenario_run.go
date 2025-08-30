package api

import "github.com/maycon-jesus/mj-cli/pkg/automator/utils"

type ScenarioRun struct {
	ExecutableBase
	Variables   map[string]string `json:"variables"`
	StepsToRun  []*Step           `json:"stepsToRun,omitempty"`  // FIFO
	StepsRunned []*Step           `json:"stepsRunned,omitempty"` // FILO
}

func (s *ScenarioRun) hasStepsToRun() bool {
	return len(s.StepsToRun) > 0
}

func (s *ScenarioRun) popStepToRun() *Step {
	if !s.hasStepsToRun() {
		return nil
	}
	step := s.StepsToRun[0]
	s.StepsToRun = s.StepsToRun[1:len(s.StepsToRun)]
	s.addStepToRunned(step)
	return step
}

func (s *ScenarioRun) addStepToRun(step *Step) {
	s.StepsToRun = append([]*Step{step}, s.StepsToRun...)
}

func (s *ScenarioRun) addStepsToNextRun(steps []*Step) {
	for i := len(steps) - 1; i >= 0; i-- {
		s.addStepToRun(steps[i])
	}
}

func (s *ScenarioRun) addStepToRunned(step *Step) {
	s.StepsRunned = append(s.StepsRunned, step)
}

func (s *ScenarioRun) rollback() {
	step := s.StepsRunned[len(s.StepsRunned)-1]
	s.StepsRunned = s.StepsRunned[:len(s.StepsRunned)-1]
	s.addStepToRun(step)
}

func newScenarioRun() *ScenarioRun {
	return &ScenarioRun{
		ExecutableBase: NewExecutableBase(),
		Variables:      make(map[string]string),
		StepsToRun:     make([]*Step, 0),
		StepsRunned:    make([]*Step, 0),
	}
}

func (run *ScenarioRun) initData(s *Scenario) error {
	if len(s.GetRuns()) == 0 {
		return nil
	}

	for k, v := range s.Variables {
		run.Variables[k] = v
	}

	if len(s.Steps) > 0 {
		steps := make([]*Step, len(s.Steps))
		err := utils.DeepCloneSlice(s.Steps, &steps)
		if err != nil {
			return err
		}
		run.StepsToRun = append(run.StepsToRun, steps...)
	}

	return nil
}
