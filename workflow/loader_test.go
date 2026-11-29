package workflow

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLoadAndValidateWorkflow(t *testing.T) {
	valid := `{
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
				"input_from": "load",
				"config": {
					"count_words": true
				}
			}
		]
	}`

	cases := []struct {
		name       string
		definition string
		input      json.RawMessage
		wantErr    string
		wantCalls  int
	}{
		{
			name:       "valid workflow with first input",
			definition: valid,
			input:      json.RawMessage(`{"path":"document-a.txt"}`),
			wantCalls:  1,
		},
		{
			name:       "same workflow with different input",
			definition: valid,
			input:      json.RawMessage(`{"path":"document-b.txt"}`),
			wantCalls:  1,
		},
		{
			name:       "malformed workflow",
			definition: `{"name":`,
			wantErr:    "decode workflow:",
		},
		{
			name:       "additional JSON document",
			definition: valid + `{}`,
			wantErr:    "decode workflow: multiple JSON documents are not allowed",
		},
		{
			name:       "unknown workflow field",
			definition: `{"unknown":true}`,
			wantErr:    `decode workflow: json: unknown field "unknown"`,
		},
		{
			name: "unsupported operation",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"unknown"}
				]
			}`,
			wantErr: `validate task type and config: task "load" has unsupported type "unknown"`,
		},
		{
			name: "duplicate task IDs",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"read_text"},
					{"id":"load","type":"analyze_text"}
				]
			}`,
			wantErr: `validate task identity and order: duplicate task ID "load"`,
		},
		{
			name: "forward reference",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"read_text","input_from":"analyze"},
					{"id":"analyze","type":"analyze_text"}
				]
			}`,
			wantErr: `validate task identity and order: task "load" references "analyze", which is not an earlier task`,
		},
		{
			name: "nonexistent reference",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"read_text","input_from":"unknown"}
				]
			}`,
			wantErr: `validate task identity and order: task "load" references "unknown", which is not an earlier task`,
		},
		{
			name: "self-reference",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"read_text","input_from":"load"}
				]
			}`,
			wantErr: `validate task identity and order: task "load" references itself`,
		},
		{
			name:       "missing required initial input",
			definition: valid,
			wantErr:    `validate runtime input: task "load" requires initial workflow input`,
		},
		{
			name:       "malformed initial input",
			definition: valid,
			input:      json.RawMessage(`{"path":`),
			wantErr:    "validate runtime input: initial workflow input must be a valid JSON object",
		},
		{
			name: "conflicting input bindings",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"load","type":"read_text"},
					{
						"id":"analyze",
						"type":"analyze_text",
						"input_from":"load",
						"use_initial_input":true
					}
				]
			}`,
			input:   json.RawMessage(`{}`),
			wantErr: `validate runtime input: task "analyze" cannot use both initial input and a predecessor reference`,
		},
		{
			name: "non-object configuration",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"analyze","type":"analyze_text","config":[]}
				]
			}`,
			wantErr: `validate task type and config: task "analyze" config must be a JSON object`,
		},
		{
			name: "missing required configuration",
			definition: `{
				"name":"test",
				"tasks":[
					{"id":"analyze","type":"analyze_text"}
				]
			}`,
			wantErr:   `validate task type and config: task "analyze" config: configuration is required`,
			wantCalls: 1,
		},
		{
			name: "operation-specific configuration rejection",
			definition: `{
				"name":"test",
				"tasks":[
					{
						"id":"analyze",
						"type":"analyze_text",
						"config":{"count_words":false}
					}
				]
			}`,
			wantErr:   `validate task type and config: task "analyze" config: count_words must be true`,
			wantCalls: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			validatorCalls := 0

			// Controlled registrations test validation without
			// depending on production task handlers.
			registry := TaskRegistry{
				"read_text": nil,
				"analyze_text": func(config json.RawMessage) error {
					validatorCalls++

					if config == nil {
						return errors.New("configuration is required")
					}

					var options struct {
						CountWords bool `json:"count_words"`
					}

					if err := json.Unmarshal(config, &options); err != nil {
						return err
					}

					if !options.CountWords {
						return errors.New("count_words must be true")
					}

					return nil
				},
			}

			workflow, err := LoadAndValidateWorkflow(
				strings.NewReader(tc.definition),
				tc.input,
				registry,
			)

			if validatorCalls != tc.wantCalls {
				t.Errorf("got %d validator calls, want %d",
					validatorCalls, tc.wantCalls)
			}

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected validation error %q, got nil",
						tc.wantErr)
				}

				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("got error %q, want error containing %q",
						err.Error(), tc.wantErr)
				}

				if workflow.Name != "" || workflow.Tasks != nil {
					t.Errorf("expected empty workflow after validation failure")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}

			if workflow.Name != "text-analysis" {
				t.Errorf("got workflow name %q, want %q",
					workflow.Name, "text-analysis")
			}

			if len(workflow.Tasks) != 2 {
				t.Fatalf("got %d tasks, want 2", len(workflow.Tasks))
			}

			if workflow.Tasks[0].ID != "load" {
				t.Errorf("got first task ID %q, want %q",
					workflow.Tasks[0].ID, "load")
			}

			if workflow.Tasks[1].ID != "analyze" {
				t.Errorf("got second task ID %q, want %q",
					workflow.Tasks[1].ID, "analyze")
			}

			if !workflow.Tasks[0].UseInitialInput {
				t.Errorf("expected first task to use initial input")
			}

			if workflow.Tasks[1].InputFrom != "load" {
				t.Errorf("got predecessor %q, want %q",
					workflow.Tasks[1].InputFrom, "load")
			}
		})
	}
}

// TestLoadAndValidateLaterTaskFailures verifies that a valid first task cannot
// make a workflow acceptable when a subsequent task or invocation is invalid.
// Counts track validation callbacks only, not handler dispatch.
func TestLoadAndValidateLaterTaskFailures(t *testing.T) {
	const prefix = `{"name":"adversarial","tasks":[{"id":"first","type":"first_op","config":{"ok":true}},`
	const suffix = `]}`
	const validLater = `{"id":"second","type":"second_op","input_from":"first","config":{"ok":true}}`
	const decodePrefix = "decode workflow: "
	const identityPrefix = "validate task identity and order: "
	const inputPrefix = "validate runtime input: "
	const configPrefix = "validate task type and config: "
	policyErr := errors.New("second operation policy rejected configuration")

	cases := []struct {
		name       string
		later      string
		input      json.RawMessage
		wantErr    string
		wantFirst  int
		wantSecond int
		cause      error
	}{
		{
			name:      "unsupported later operation",
			later:     `{"id":"second","type":"unknown"}`,
			wantErr:   configPrefix + `task "second" has unsupported type "unknown"`,
			wantFirst: 1,
		},
		{
			name:    "duplicate later ID",
			later:   `{"id":"first","type":"second_op"}`,
			wantErr: identityPrefix + `duplicate task ID "first"`,
		},
		{
			name:    "nonexistent later reference",
			later:   `{"id":"second","type":"second_op","input_from":"missing"}`,
			wantErr: identityPrefix + `task "second" references "missing", which is not an earlier task`,
		},
		{
			name:    "later self-reference",
			later:   `{"id":"second","type":"second_op","input_from":"second"}`,
			wantErr: identityPrefix + `task "second" references itself`,
		},
		{
			name:    "later conflicting bindings",
			later:   `{"id":"second","type":"second_op","input_from":"first","use_initial_input":true}`,
			input:   json.RawMessage(`{}`),
			wantErr: inputPrefix + `task "second" cannot use both initial input and a predecessor reference`,
		},
		{
			name:    "later missing required input",
			later:   `{"id":"second","type":"second_op","use_initial_input":true}`,
			wantErr: inputPrefix + `task "second" requires initial workflow input`,
		},
		{
			name:      "later non-object configuration",
			later:     `{"id":"second","type":"second_op","config":[]}`,
			wantErr:   configPrefix + `task "second" config must be a JSON object`,
			wantFirst: 1,
		},
		{
			name:       "later operation-specific rejection",
			later:      `{"id":"second","type":"second_op","config":{"reject":true}}`,
			wantErr:    configPrefix + `task "second" config: ` + policyErr.Error(),
			wantFirst:  1,
			wantSecond: 1,
			cause:      policyErr,
		},
		{
			name:    "duplicate later type",
			later:   `{"id":"second","type":"unknown","type":"second_op"}`,
			wantErr: decodePrefix + `duplicate JSON property "type"`,
		},
		{
			name:    "duplicate nested later configuration key",
			later:   `{"id":"second","type":"second_op","config":{"options":[{"ok":false,"\u006fk":true}]}}`,
			wantErr: decodePrefix + `duplicate JSON property "ok"`,
		},
		{
			name:    "invalid UTF-8 in later ID",
			later:   `{"id":"sec` + string([]byte{0xff}) + `ond","type":"second_op"}`,
			wantErr: decodePrefix + "JSON must contain valid UTF-8",
		},
		{
			name:    "unpaired surrogate in later configuration",
			later:   `{"id":"second","type":"second_op","config":{"value":"\uD800"}}`,
			wantErr: decodePrefix + "JSON contains an unpaired Unicode surrogate",
		},
		{
			name:    "incorrectly spelled later field",
			later:   `{"id":"second","type":"second_op","INPUT_FROM":"first"}`,
			wantErr: decodePrefix + `task at index 1: json: unknown field "INPUT_FROM"`,
		},
		{
			name:    "explicit null later binding",
			later:   `{"id":"second","type":"second_op","use_initial_input":null}`,
			wantErr: decodePrefix + `task at index 1: field "use_initial_input" must not be null`,
		},
		{
			name:    "whitespace-padded later ID",
			later:   `{"id":" second ","type":"second_op"}`,
			wantErr: identityPrefix + `task ID " second " must not have surrounding whitespace`,
		},
		{
			name:    "duplicate invocation property",
			later:   validLater,
			input:   json.RawMessage(`{"path":"a","path":"b"}`),
			wantErr: inputPrefix + `initial workflow input: duplicate JSON property "path"`,
		},
		{
			name:    "invalid invocation Unicode",
			later:   validLater,
			input:   json.RawMessage(`{"path":"\uDC00"}`),
			wantErr: inputPrefix + "initial workflow input: JSON contains an unpaired Unicode surrogate",
		},
		{
			name:    "malformed required later invocation",
			later:   `{"id":"second","type":"second_op","use_initial_input":true}`,
			input:   json.RawMessage(`{"path":`),
			wantErr: inputPrefix + "initial workflow input must be a valid JSON object",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			firstCalls, secondCalls := 0, 0
			registry := TaskRegistry{
				"first_op": func(config json.RawMessage) error {
					firstCalls++
					return nil
				},
				"second_op": func(config json.RawMessage) error {
					secondCalls++
					if tc.cause != nil {
						return tc.cause
					}
					return nil
				},
			}
			result, err := LoadAndValidateWorkflow(strings.NewReader(prefix+tc.later+suffix), tc.input, registry)
			if err == nil {
				t.Fatalf("expected rejection %q, got nil", tc.wantErr)
			}
			if err.Error() != tc.wantErr {
				t.Errorf("got error %q, want %q", err.Error(), tc.wantErr)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Errorf("error chain lost cause %v: %v", tc.cause, err)
			}
			if result.Name != "" || result.Tasks != nil {
				t.Errorf("expected zero-value workflow on rejection, got %+v", result)
			}
			if firstCalls != tc.wantFirst || secondCalls != tc.wantSecond {
				t.Errorf("callback counts = (%d, %d), want (%d, %d)", firstCalls, secondCalls, tc.wantFirst, tc.wantSecond)
			}
		})
	}
}

// TestLoadAndValidatePreservesAcceptedDefinition checks isolation at the public
// entry point, including repeated calls with distinct invocation-level values.
func TestLoadAndValidatePreservesAcceptedDefinition(t *testing.T) {
	const config = `{"value":"\uD83D\uDE00","number":9007199254740993,"nested":{"id":null}}`
	const definition = `{"name":" Reusable ","tasks":[{"id":"Load","type":"first_op","use_initial_input":true,"config":` + config + `},{"id":"load","type":"second_op","input_from":"Load"}]}`
	var retained json.RawMessage
	var calls []string
	registry := TaskRegistry{
		"first_op": func(raw json.RawMessage) error {
			calls = append(calls, "first")
			if string(raw) != config {
				return errors.New("first callback received changed configuration")
			}
			retained = raw
			raw[0] = '[' // Deliberate contract violation to probe isolation.
			return nil
		},
		"second_op": func(raw json.RawMessage) error {
			calls = append(calls, "second")
			if raw != nil {
				return errors.New("omitted configuration must remain nil")
			}
			return nil
		},
	}
	inputs := []string{`{"path":"a.txt"}`, `{"path":"b.txt"}`}
	results := make([]Workflow, 0, len(inputs))
	for _, original := range inputs {
		input := json.RawMessage(original)
		result, err := LoadAndValidateWorkflow(strings.NewReader(definition), input, registry)
		if err != nil {
			t.Fatalf("valid invocation %q rejected: %v", original, err)
		}
		if string(input) != original {
			t.Errorf("invocation input changed: got %q, want %q", input, original)
		}
		if result.Name != " Reusable " || len(result.Tasks) != 2 {
			t.Fatalf("accepted metadata changed: %+v", result)
		}
		if retained == nil {
			t.Fatal("first callback did not retain configuration")
		}
		retained[1] = '!' // Mutation after the loader has returned.
		results = append(results, result)
	}
	if strings.Join(calls, ",") != "first,second,first,second" {
		t.Errorf("unexpected validation callback order: %v", calls)
	}
	for i, result := range results {
		first, second := result.Tasks[0], result.Tasks[1]
		if first.ID != "Load" || first.Type != "first_op" || !first.UseInitialInput || first.InputFrom != "" || string(first.Config) != config {
			t.Errorf("invocation %d: first task changed: %+v", i, first)
		}
		if second.ID != "load" || second.Type != "second_op" || second.InputFrom != "Load" || second.UseInitialInput || second.Config != nil {
			t.Errorf("invocation %d: second task changed: %+v", i, second)
		}
	}
	// Independent loads must not share decoded configuration storage.
	results[0].Tasks[0].Config[0] = '['
	if string(results[1].Tasks[0].Config) != config {
		t.Error("mutating one returned workflow changed the other")
	}
}
