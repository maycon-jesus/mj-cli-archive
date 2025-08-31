package api

// Scenario represents a collection of steps that execute together as a unit.
// It combines execution capabilities with variable management and step orchestration.
type Scenario struct {
	Executable[ScenarioRun]
	variableManager

	// Name is the human-readable identifier for this scenario
	Name string `json:"name"`

	// Steps contains the ordered list of steps to execute
	Steps []*Step `json:"steps"`
}

// NewScenario creates a new Scenario with default values
func NewScenario() *Scenario {
	return &Scenario{
		Executable: NewExecutable[ScenarioRun](),
		Steps:      make([]*Step, 0),
	}
}

// AddStep appends a step to the scenario's execution list
func (s *Scenario) AddStep(step *Step) {
	s.Steps = append(s.Steps, step)
}

// NewRun creates a new execution run for this scenario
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

// setup initializes default values and prepares the scenario for execution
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