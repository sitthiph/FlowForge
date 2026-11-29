package workflow

import (
	"strings"
	"testing"
)

func TestDecodeWorkflow(t *testing.T) {
	valid := `{
        "name": "text-analysis",
        "tasks": [
            {"id": "load", "type": "read_text"}
        ]
    }`

	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid workflow", valid, false},
		{"trailing whitespace", valid + "\n ", false},
		{"malformed JSON", `{"name":`, true},
		{"empty input", "", true},
		{"multiple documents", valid + valid, true},
		{"trailing text", valid + "invalid", true},
		{"null definition", `null`, true},
		{"array instead of object", `[]`, true},
		{"unknown workflow field", `{"unknown": true}`, true},
		{"unknown task field", `{"tasks": [{"typo": "read_text"}]}`, true},
		{"number instead of object", `123`, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workflow, err := DecodeWorkflow(strings.NewReader(tc.input))

			if tc.wantErr {
				if err == nil {
					t.Errorf("expected decoding to fail, got nil error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected decoding error: %v", err)
			}

			if workflow.Name != "text-analysis" {
				t.Errorf("got workflow name %q, want %q", workflow.Name, "text-analysis")
			}

			if len(workflow.Tasks) != 1 {
				t.Fatalf("got %d tasks, want %d", len(workflow.Tasks), 1)
			}

			if workflow.Tasks[0].ID != "load" {
				t.Errorf("got task ID %q, want %q", workflow.Tasks[0].ID, "load")
			}

			if workflow.Tasks[0].Type != "read_text" {
				t.Errorf("got task type %q, want %q", workflow.Tasks[0].Type, "read_text")
			}
		})
	}
}

func TestDecodeWorkflowStrictJSON(t *testing.T) {
	cases := []struct {
		name, definition, wantErr string
	}{
		{"duplicate workflow name", `{"name":"a","name":"b"}`, `duplicate JSON property "name"`},
		{"duplicate task ID", `{"tasks":[{"id":"a","id":"b"}]}`, `duplicate JSON property "id"`},
		{"duplicate type", `{"tasks":[{"type":"unknown","type":"read_text"}]}`, `duplicate JSON property "type"`},
		{"duplicate initial binding", `{"tasks":[{"use_initial_input":true,"use_initial_input":false}]}`, `duplicate JSON property "use_initial_input"`},
		{"duplicate predecessor binding", `{"tasks":[{"input_from":"a","input_from":"b"}]}`, `duplicate JSON property "input_from"`},
		{"escaped duplicate key", `{"name":"a","\u006eame":"b"}`, `duplicate JSON property "name"`},
		{"duplicate config key", `{"tasks":[{"config":{"x":1,"x":2}}]}`, `duplicate JSON property "x"`},
		{"invalid UTF-8 ID", "{\"tasks\":[{\"id\":\"\xff\"}]}", "valid UTF-8"},
		{"invalid escaped ID", `{"tasks":[{"id":"\uD800"}]}`, "unpaired Unicode surrogate"},
		{"valid Unicode and large number", `{"name":"\uD83D\uDE00","tasks":[{"id":"load","type":"read_text","config":{"n":1e10000,"literal":"\\uD800"}}]}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeWorkflow(strings.NewReader(tc.definition))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got error %v, want error containing %q", err, tc.wantErr)
				}
				if got.Name != "" || got.Tasks != nil {
					t.Error("expected empty workflow on failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != "😀" || len(got.Tasks) != 1 {
				t.Fatalf("unexpected workflow: %+v", got)
			}
			if string(got.Tasks[0].Config) != `{"n":1e10000,"literal":"\\uD800"}` {
				t.Errorf("configuration changed: %s", got.Tasks[0].Config)
			}
		})
	}
}
