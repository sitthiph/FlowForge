package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// validateDefinitionSchema checks the fixed definition vocabulary before typed
// decoding can treat null as a zero value or match keys case-insensitively.
// The caller must first validate strict JSON syntax and duplicate properties.
func validateDefinitionSchema(raw json.RawMessage) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("workflow definition must be a JSON object, not null")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return fmt.Errorf("workflow definition must be a JSON object: %w", err)
	}
	if err := validateDefinitionFields(fields, []string{"name", "tasks"}, nil); err != nil {
		return err
	}

	var tasks []json.RawMessage
	if err := json.Unmarshal(fields["tasks"], &tasks); err != nil {
		return fmt.Errorf("workflow field %q must be an array: %w", "tasks", err)
	}
	for i, rawTask := range tasks {
		var taskFields map[string]json.RawMessage
		if err := json.Unmarshal(rawTask, &taskFields); err != nil {
			return fmt.Errorf("task at index %d must be a JSON object: %w", i, err)
		}
		if taskFields == nil {
			return fmt.Errorf("task at index %d must be a JSON object, not null", i)
		}
		if err := validateDefinitionFields(taskFields, []string{"id", "type"}, []string{"input_from", "use_initial_input", "config"}); err != nil {
			return fmt.Errorf("task at index %d: %w", i, err)
		}
	}
	return nil
}

// validateDefinitionFields checks exact keys, explicit nulls and required
// presence. Typed decoding checks scalar types; the registry checks config shape.
func validateDefinitionFields(fields map[string]json.RawMessage, required, optional []string) error {
	allowed := make(map[string]bool, len(required)+len(optional))
	for _, key := range required {
		allowed[key] = true
	}
	for _, key := range optional {
		allowed[key] = true
	}

	// Map iteration order is unspecified. Sort keys for stable diagnostics.
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if !allowed[key] {
			return fmt.Errorf("json: unknown field %q", key)
		}
		if bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) {
			return fmt.Errorf("field %q must not be null", key)
		}
	}
	for _, key := range required {
		if _, exists := fields[key]; !exists {
			return fmt.Errorf("missing required field %q", key)
		}
	}
	return nil
}

// validateWorkflowMetadata rejects definitions that cannot describe a run.
func validateWorkflowMetadata(workflow Workflow) error {
	if strings.TrimSpace(workflow.Name) == "" {
		return errors.New("workflow name must not be empty")
	}
	if len(workflow.Tasks) == 0 {
		return errors.New("workflow must contain at least one task")
	}
	return nil
}
