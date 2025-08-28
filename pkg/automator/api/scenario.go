package api

type Scenario struct {
	Executable[ScenarioRun]
	ExecutableSoftFail
	Name      string            `json:"name"`
	Steps     []*Step           `json:"steps"`
	Variables map[string]string `json:"variables"`
}

func (s *Scenario) AddStep(step *Step) {
	s.Steps = append(s.Steps, step)
}

func (s *Scenario) SetVariables(vars map[string]string) {
	for k, v := range vars {
		s.Variables[k] = v
	}
}

func (s *Scenario) setup() {
	s.setupExecutable()

	if s.Steps == nil {
		s.Steps = make([]*Step, 0)
	}
	if s.Variables == nil {
		s.Variables = make(map[string]string)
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
		Variables:  make(map[string]string),
	}
}
