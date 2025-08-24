package runners

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
)

type requestStepData struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    json.RawMessage   `json:"body,omitempty"`
}

type requestStepExpected struct {
	StatusCode int `json:"statusCode"`
}

func createRequestRunner() api.StepRunnerFactory {
	return api.StepRunnerFactory{
		Type: "request",
		Execute: func(w api.WorkflowInterface, step api.StepInterface) ([]string, error) {
			var data requestStepData
			if err := json.Unmarshal(step.GetData(), &data); err != nil {
				return nil, err
			}

			req, err := http.NewRequest(data.Method, data.URL, bytes.NewBuffer(data.Body))
			if err != nil {
				return nil, err
			}

			for key, value := range data.Headers {
				req.Header.Set(key, value)
			}

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()

			// a, _ := io.ReadAll(resp.Body)
			// fmt.Println("Response:", string(a))
			// fmt.Println("Status:", resp.StatusCode)

			var expected requestStepExpected
			if step.GetExpected() == nil {
				// No expectations to validate
				return nil, nil
			}

			if err := json.Unmarshal(step.GetExpected(), &expected); err != nil {
				return nil, err
			}

			if resp.StatusCode != expected.StatusCode {
				return nil, fmt.Errorf("expected status code %d, got %d", expected.StatusCode, resp.StatusCode)
			}

			return nil, nil
		},
	}
}
