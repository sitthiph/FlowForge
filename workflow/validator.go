package workflow

import (
	"bytes"
	"fmt"
	"strings"
)

// ValidateIdentityAndOrder checks task IDs and references
// against the workflow's declared execution order.
func ValidateIdentityAndOrder(workflow Workflow) error {
	seen := make(map[string]bool)

	for i, task := range workflow.Tasks {
		if strings.TrimSpace(task.ID) == "" {
			return fmt.Errorf("task at index %d has an empty ID", i)
		}

		if strings.TrimSpace(task.ID) != task.ID {
			return fmt.Errorf("task ID %q must not have surrounding whitespace", task.ID)
		}

		if seen[task.ID] {
			return fmt.Errorf("duplicate task ID %q", task.ID)
		}

		if task.InputFrom != "" {
			if strings.TrimSpace(task.InputFrom) != task.InputFrom {
				return fmt.Errorf("task %q predecessor reference %q must not have surrounding whitespace", task.ID, task.InputFrom)
			}

			if task.InputFrom == task.ID {
				return fmt.Errorf("task %q references itself", task.ID)
			}

			if !seen[task.InputFrom] {
				return fmt.Errorf("task %q references %q, which is not an earlier task", task.ID, task.InputFrom)
			}
		}

		seen[task.ID] = true
	}

	return nil
}

// ValidateTaskTypesAndConfig checks that task types are registered
// and their configurations satisfy the applicable validation rules.
func ValidateTaskTypesAndConfig(workflow Workflow, registry TaskRegistry) error {
	for _, task := range workflow.Tasks {
		validateConfig, exists := registry[task.Type]

		if !exists || task.Type == "" || strings.TrimSpace(task.Type) != task.Type {
			return fmt.Errorf("task %q has unsupported type %q", task.ID, task.Type)
		}

		if task.Config != nil {
			if !isJSONObject(task.Config) {
				return fmt.Errorf("task %q config must be a JSON object", task.ID)
			}
			if err := validateStrictJSON(task.Config); err != nil {
				return fmt.Errorf("task %q config: %w", task.ID, err)
			}
		}

		if validateConfig != nil {
			err := validateConfig(bytes.Clone(task.Config))

			if err != nil {
				return fmt.Errorf("task %q config: %w", task.ID, err)
			}
		}
	}

	return nil
}
