package api

type StepRun struct {
	ExecutableBase
}

func newStepRun() *StepRun {
	return &StepRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: newLogger(),
		},
	}
}
