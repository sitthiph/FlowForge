// Package workflow defines FlowForge's workflow and task models.
package workflow

import (
	"encoding/json"
)

// Task represents an individual operation within a workflow.
type Task struct {
	ID   string `json:"id"`
	Type string `json:"type"`

	// InputFrom identifies the predecessor whose output is used as input.
	// An empty value indicates no predecessor reference.
	InputFrom string `json:"input_from"`

	// UseInitialInput indicates that the task consumes invocation-level input.
	// It cannot be combined with InputFrom in GOOD.
	UseInitialInput bool `json:"use_initial_input,omitempty"`

	// Config contains operation-specific JSON configuration.
	// Its contents are validated according to the task type.
	Config json.RawMessage `json:"config,omitempty"`
}

// Workflow defines an ordered collection of tasks.
type Workflow struct {
	Name  string `json:"name"`
	Tasks []Task `json:"tasks"`
}
