package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ValidateRuntimeInput checks invocation-level input and input-binding
// compatibility without resolving data or executing tasks.
//
// Predecessor identities and ordering are checked separately by
// ValidateIdentityAndOrder.
func ValidateRuntimeInput(
	workflow Workflow,
	input json.RawMessage,
) error {
	for _, task := range workflow.Tasks {
		if task.UseInitialInput && task.InputFrom != "" {
			return fmt.Errorf(
				"task %q cannot use both initial input and a predecessor reference",
				task.ID,
			)
		}

		if task.UseInitialInput && input == nil {
			return fmt.Errorf(
				"task %q requires initial workflow input",
				task.ID,
			)
		}
	}

	if input != nil {
		if !isJSONObject(input) {
			return errors.New("initial workflow input must be a valid JSON object")
		}
		if err := validateStrictJSON(input); err != nil {
			return fmt.Errorf("initial workflow input: %w", err)
		}
	}

	return nil
}
