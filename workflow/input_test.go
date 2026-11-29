package workflow

import (
	"encoding/json"
	"testing"
)

func TestValidateRuntimeInput(t *testing.T) {
	cases := []struct {
		name    string
		tasks   []Task
		input   json.RawMessage
		wantErr string
	}{
		{
			name: "optional input omitted",
			tasks: []Task{
				{ID: "load"},
			},
		},
		{
			name: "optional input provided",
			tasks: []Task{
				{ID: "load"},
			},
			input: json.RawMessage(`{"path":"example.txt"}`),
		},
		{
			name: "required input provided",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input: json.RawMessage(`{"path":"example.txt"}`),
		},
		{
			name: "required input missing",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			wantErr: `task "load" requires initial workflow input`,
		},
		{
			name: "empty object input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input: json.RawMessage(`{}`),
		},
		{
			name: "malformed input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`{"path":`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "malformed optional input",
			tasks: []Task{
				{ID: "load"},
			},
			input:   json.RawMessage(`invalid`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "null input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`null`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "array input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`[]`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "numeric input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`123`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "string input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`"example.txt"`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "boolean input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`true`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "multiple input documents",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage(`{} {}`),
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "empty non-nil input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
			},
			input:   json.RawMessage{},
			wantErr: "initial workflow input must be a valid JSON object",
		},
		{
			name: "predecessor reference without initial input",
			tasks: []Task{
				{ID: "load"},
				{ID: "analyze", InputFrom: "load"},
			},
		},
		{
			name: "conflicting input bindings",
			tasks: []Task{
				{ID: "load"},
				{
					ID:              "analyze",
					InputFrom:       "load",
					UseInitialInput: true,
				},
			},
			input:   json.RawMessage(`{}`),
			wantErr: `task "analyze" cannot use both initial input and a predecessor reference`,
		},
		{
			name: "later task requires initial input",
			tasks: []Task{
				{ID: "load"},
				{ID: "analyze", UseInitialInput: true},
			},
			wantErr: `task "analyze" requires initial workflow input`,
		},
		{
			name: "multiple tasks consume initial input",
			tasks: []Task{
				{ID: "load", UseInitialInput: true},
				{ID: "analyze", UseInitialInput: true},
			},
			input: json.RawMessage(`{"path":"example.txt"}`),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workflow := Workflow{
				Name:  "test-workflow",
				Tasks: tc.tasks,
			}

			err := ValidateRuntimeInput(workflow, tc.input)

			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected validation error %q, got nil", tc.wantErr)
			}

			if err.Error() != tc.wantErr {
				t.Errorf("got error %q, want %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestReusableWorkflowInput(t *testing.T) {
	workflow := Workflow{
		Name: "text-analysis",
		Tasks: []Task{
			{ID: "load", UseInitialInput: true},
			{ID: "analyze", InputFrom: "load"},
		},
	}

	inputs := []json.RawMessage{
		json.RawMessage(`{"path":"document-a.txt"}`),
		json.RawMessage(`{"path":"document-b.txt"}`),
	}

	for i, input := range inputs {
		if err := ValidateRuntimeInput(workflow, input); err != nil {
			t.Errorf("input %d failed validation: %v", i, err)
		}
	}
}

func TestInitialInputJSONMapping(t *testing.T) {
	data := `{
		"name": "text-analysis",
		"tasks": [
			{
				"id": "load",
				"type": "read_text",
				"use_initial_input": true
			},
			{
				"id": "analyze",
				"type": "analyze_text",
				"input_from": "load"
			}
		]
	}`

	var workflow Workflow

	if err := json.Unmarshal([]byte(data), &workflow); err != nil {
		t.Fatalf("failed to decode workflow: %v", err)
	}

	if len(workflow.Tasks) != 2 {
		t.Fatalf("got %d tasks, want 2", len(workflow.Tasks))
	}

	if !workflow.Tasks[0].UseInitialInput {
		t.Errorf("expected first task to use initial input")
	}

	if workflow.Tasks[1].UseInitialInput {
		t.Errorf("expected second task not to use initial input")
	}

	if workflow.Tasks[1].InputFrom != "load" {
		t.Errorf("got predecessor %q, want %q",
			workflow.Tasks[1].InputFrom, "load")
	}
}

func TestValidateRuntimeInputStrictJSON(t *testing.T) {
	cases := []struct {
		name, input, wantErr string
	}{
		{"duplicate root key", `{"path":"a","path":"b"}`, `initial workflow input: duplicate JSON property "path"`},
		{"duplicate nested array key", `{"a":[{"id":1,"id":2}]}`, `initial workflow input: duplicate JSON property "id"`},
		{"escaped duplicate key", `{"id":1,"\u0069d":2}`, `initial workflow input: duplicate JSON property "id"`},
		{"invalid UTF-8", "{\"x\":\"\xff\"}", `initial workflow input: JSON must contain valid UTF-8`},
		{"invalid surrogate", `{"x":"\uD800"}`, `initial workflow input: JSON contains an unpaired Unicode surrogate`},
		{"valid nested input", `{"a":{"id":1},"b":{"id":2},"n":1e10000,"v":null}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := json.RawMessage(tc.input)
			w := Workflow{Tasks: []Task{{ID: "load", UseInitialInput: true}}}
			err := ValidateRuntimeInput(w, input)
			if string(input) != tc.input {
				t.Errorf("input changed: %s", input)
			}
			if tc.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("got error %v, want %q", err, tc.wantErr)
			}
		})
	}
}
