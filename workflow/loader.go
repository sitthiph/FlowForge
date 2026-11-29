package workflow

import (
	"encoding/json"
	"fmt"
	"io"
)

// LoadAndValidateWorkflow decodes and validates a workflow definition
// against the supplied runtime input and task registry.
//
// It returns an empty Workflow on failure and performs no task execution.
// Input resolution and persistence are handled by separate components.
func LoadAndValidateWorkflow(
	reader io.Reader,
	input json.RawMessage,
	registry TaskRegistry,
) (Workflow, error) {
	workflow, err := DecodeWorkflow(reader)

	if err != nil {
		return Workflow{}, fmt.Errorf("decode workflow: %w", err)
	}

	if err := validateWorkflowMetadata(workflow); err != nil {
		return Workflow{}, fmt.Errorf("validate workflow metadata: %w", err)
	}

	if err := ValidateIdentityAndOrder(workflow); err != nil {
		return Workflow{}, fmt.Errorf("validate task identity and order: %w", err)
	}

	if err := ValidateRuntimeInput(workflow, input); err != nil {
		return Workflow{}, fmt.Errorf("validate runtime input: %w", err)
	}

	if err := ValidateTaskTypesAndConfig(workflow, registry); err != nil {
		return Workflow{}, fmt.Errorf("validate task type and config: %w", err)
	}

	return workflow, nil
}
