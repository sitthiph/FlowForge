package workflow

import (
	"encoding/json"
	"testing"
)

func TestWorkflowTaskOrder(t *testing.T) {
	workflow := Workflow{
		Name: "text-analysis",
		Tasks: []Task{
			{ID: "load", Type: "read_text"},
			{ID: "normalize", Type: "normalize_text", InputFrom: "load"},
			{ID: "analyze", Type: "analyze_text", InputFrom: "normalize"},
		},
	}

	expectedIDs := []string{"load", "normalize", "analyze"}

	if len(workflow.Tasks) != len(expectedIDs) {
		t.Fatalf("got %d tasks, want %d", len(workflow.Tasks), len(expectedIDs))
	}

	for i, expectedID := range expectedIDs {
		actualID := workflow.Tasks[i].ID

		if actualID != expectedID {
			t.Errorf("task at index %d: got %q, want %q", i, actualID, expectedID)
		}
	}

	if workflow.Tasks[1].InputFrom != "load" {
		t.Errorf("got input source %q, want %q", workflow.Tasks[1].InputFrom, "load")
	}
}

func TestWorkflowJSONMapping(t *testing.T) {
	data := `{
        "name": "text-analysis",
        "tasks": [
            {
                "id": "load",
                "type": "read_text"
            },
            {
                "id": "analyze",
                "type": "analyze_text",
                "input_from": "load",
                "config": {
                    "count_words": true
                }
            }
        ]
    }`

	var workflow Workflow

	err := json.Unmarshal([]byte(data), &workflow)
	if err != nil {
		t.Fatalf("failed to decode workflow: %v", err)
	}

	if workflow.Name != "text-analysis" {
		t.Errorf("got workflow name %q, want %q", workflow.Name, "text-analysis")
	}

	if len(workflow.Tasks) != 2 {
		t.Fatalf("got %d tasks, want %d", len(workflow.Tasks), 2)
	}

	expectedIDs := []string{"load", "analyze"}

	for i, expectedID := range expectedIDs {
		actualID := workflow.Tasks[i].ID

		if actualID != expectedID {
			t.Errorf("task at index %d: got %q, want %q", i, actualID, expectedID)
		}
	}

	if workflow.Tasks[1].InputFrom != "load" {
		t.Errorf("got input source %q, want %q", workflow.Tasks[1].InputFrom, "load")
	}

	if workflow.Tasks[0].Config != nil {
		t.Errorf("expected nil config, got %q", workflow.Tasks[0].Config)
	}

	if workflow.Tasks[0].Type != "read_text" {
		t.Errorf("got task type %q, want %q", workflow.Tasks[0].Type, "read_text")
	}

	type AnalysisConfig struct {
		CountWords bool `json:"count_words"`
	}

	var config AnalysisConfig

	err = json.Unmarshal(workflow.Tasks[1].Config, &config)

	if err != nil {
		t.Fatalf("failed to decode config: %v", err)
	}

	if !config.CountWords {
		t.Errorf("expected count_words to be true")
	}
}
