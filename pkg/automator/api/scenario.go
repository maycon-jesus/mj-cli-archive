package api

type Scenario struct {
	Executable[ScenarioRun]
	workflowVariables
	Name  string  `json:"name"`
	Steps []*Step `json:"steps"`
}

func (s *Scenario) AddStep(step *Step) {
	s.Steps = append(s.Steps, step)
}

func (s *Scenario) setup() {
	s.setupExecutable()
	s.setupVariables()

	if s.Steps == nil {
		s.Steps = make([]*Step, 0)
	}

	for _, step := range s.Steps {
		step.setup()
	}
}

func (s *Scenario) NewRun() (*ScenarioRun, error) {
	s.IncrementRetryCount()
	run := newScenarioRun()
	s.AddRun(run)
	err := run.initData(s)
	if err != nil {
		return nil, err
	}
	return run, nil
}

func NewScenario() *Scenario {
	return &Scenario{
		Executable: NewExecutable[ScenarioRun](),
		Steps:      make([]*Step, 0),
	}
}
