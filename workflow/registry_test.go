package workflow

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestValidateTaskTypesAndConfig(t *testing.T) {
	configErr := errors.New("invalid operation configuration")

	cases := []struct {
		name        string
		taskType    string
		config      json.RawMessage
		callbackErr error
		wantErr     string
		wantCalls   int
	}{
		{
			name:     "supported type without validator",
			taskType: "read_text",
		},
		{
			name:     "unsupported type",
			taskType: "unknown",
			wantErr:  `task "test" has unsupported type "unknown"`,
		},
		{
			name:    "empty task type",
			wantErr: `task "test" has unsupported type ""`,
		},
		{
			name:     "valid empty configuration",
			taskType: "read_text",
			config:   json.RawMessage(`{}`),
		},
		{
			name:     "valid object configuration",
			taskType: "read_text",
			config:   json.RawMessage(`{"path":"example.txt"}`),
		},
		{
			name:     "array configuration",
			taskType: "analyze_text",
			config:   json.RawMessage(`[]`),
			wantErr:  `task "test" config must be a JSON object`,
		},
		{
			name:     "number configuration",
			taskType: "analyze_text",
			config:   json.RawMessage(`123`),
			wantErr:  `task "test" config must be a JSON object`,
		},
		{
			name:     "string configuration",
			taskType: "analyze_text",
			config:   json.RawMessage(`"invalid"`),
			wantErr:  `task "test" config must be a JSON object`,
		},
		{
			name:     "null configuration",
			taskType: "analyze_text",
			config:   json.RawMessage(`null`),
			wantErr:  `task "test" config must be a JSON object`,
		},
		{
			name:     "malformed configuration",
			taskType: "analyze_text",
			config:   json.RawMessage(`{"invalid":`),
			wantErr:  `task "test" config must be a JSON object`,
		},
		{
			name:      "successful custom validator",
			taskType:  "analyze_text",
			config:    json.RawMessage(`{"count_words":true}`),
			wantCalls: 1,
		},
		{
			name:      "custom validator receives omitted configuration",
			taskType:  "analyze_text",
			wantCalls: 1,
		},
		{
			name:        "custom validator rejects configuration",
			taskType:    "analyze_text",
			config:      json.RawMessage(`{}`),
			callbackErr: configErr,
			wantErr:     `task "test" config: invalid operation configuration`,
			wantCalls:   1,
		},
		{
			name:        "custom validator rejects missing configuration",
			taskType:    "analyze_text",
			callbackErr: configErr,
			wantErr:     `task "test" config: invalid operation configuration`,
			wantCalls:   1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			var receivedConfig json.RawMessage

			registry := TaskRegistry{
				"read_text": nil,
				"analyze_text": func(config json.RawMessage) error {
					calls++
					receivedConfig = config
					return tc.callbackErr
				},
			}

			workflow := Workflow{
				Name: "test-workflow",
				Tasks: []Task{
					{
						ID:     "test",
						Type:   tc.taskType,
						Config: tc.config,
					},
				},
			}

			err := ValidateTaskTypesAndConfig(workflow, registry)

			if calls != tc.wantCalls {
				t.Errorf("got %d validator calls, want %d",
					calls, tc.wantCalls)
			}

			if tc.wantCalls > 0 {
				if string(receivedConfig) != string(tc.config) ||
					(receivedConfig == nil) != (tc.config == nil) {
					t.Errorf("validator received config %q, want %q",
						receivedConfig, tc.config)
				}
			}

			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected validation error %q, got nil",
					tc.wantErr)
			}

			if err.Error() != tc.wantErr {
				t.Errorf("got error %q, want %q",
					err.Error(), tc.wantErr)
			}

			if tc.callbackErr != nil && !errors.Is(err, tc.callbackErr) {
				t.Errorf("expected original configuration error to be preserved")
			}
		})
	}
}

func TestValidateTaskTypesAndConfigStrictJSON(t *testing.T) {
	cases := []struct {
		name, config, wantErr string
	}{
		{"duplicate nested key", `{"x":{"a":1,"a":2}}`, `task "test" config: duplicate JSON property "a"`},
		{"duplicate escaped key", `{"a":1,"\u0061":2}`, `task "test" config: duplicate JSON property "a"`},
		{"invalid UTF-8", "{\"x\":\"\xff\"}", `task "test" config: JSON must contain valid UTF-8`},
		{"invalid surrogate", `{"x":"\uDC00"}`, `task "test" config: JSON contains an unpaired Unicode surrogate`},
		{"valid nested config", `{"a":{"x":1},"b":{"x":2},"n":1e10000,"v":null}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			registry := TaskRegistry{"test": func(config json.RawMessage) error {
				calls++
				if string(config) != tc.config {
					t.Errorf("configuration changed: %s", config)
				}
				return nil
			}}
			w := Workflow{Tasks: []Task{{ID: "test", Type: "test", Config: json.RawMessage(tc.config)}}}
			err := ValidateTaskTypesAndConfig(w, registry)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("got error %v, want %q", err, tc.wantErr)
				}
				if calls != 0 {
					t.Errorf("got %d callback calls, want 0", calls)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("got %d callback calls, want 1", calls)
			}
		})
	}
}

func TestValidateTaskTypesAndConfigIsolation(t *testing.T) {
	const original = `{"count_words":true}`
	callbackErr := errors.New("configuration rejected")

	cases := []struct {
		name         string
		mutateDuring bool
		mutateAfter  bool
		wantErr      error
	}{
		{name: "mutation during successful validation", mutateDuring: true},
		{name: "mutation during failed validation", mutateDuring: true, wantErr: callbackErr},
		{name: "mutation of retained configuration after validation", mutateAfter: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := Workflow{Tasks: []Task{{ID: "test", Type: "test", Config: json.RawMessage(original)}}}
			var retained json.RawMessage
			calls := 0
			registry := TaskRegistry{"test": func(config json.RawMessage) error {
				calls++
				if string(config) != original {
					t.Fatalf("got configuration %q, want %q", config, original)
				}
				retained = config
				if tc.mutateDuring {
					config[0] = '['
				}
				return tc.wantErr
			}}

			err := ValidateTaskTypesAndConfig(w, registry)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got error %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil && (err == nil || err.Error() != `task "test" config: configuration rejected`) {
				t.Errorf("missing expected error context: %v", err)
			}
			if calls != 1 {
				t.Fatalf("got %d callback calls, want 1", calls)
			}
			if tc.mutateAfter {
				retained[0] = '['
			}
			if string(w.Tasks[0].Config) != original {
				t.Errorf("original configuration changed: got %q, want %q", w.Tasks[0].Config, original)
			}
		})
	}
}

func TestValidateTaskTypesAndConfigTypeSpelling(t *testing.T) {
	cases := []struct {
		name, taskType        string
		registered, wantValid bool
	}{
		{"registered empty type", "", true, false},
		{"registered whitespace only type", " ", true, false},
		{"registered leading whitespace type", " read_text", true, false},
		{"registered trailing whitespace type", "read_text ", true, false},
		{"case mismatch", "READ_TEXT", false, false},
		{"exact valid type", "read_text", true, true},
		{"registered distinct case type", "READ_TEXT", true, true},
		{"registered internal whitespace type", "read text", true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			callback := func(json.RawMessage) error { calls++; return nil }
			registry := TaskRegistry{"read_text": callback}
			if tc.registered {
				registry[tc.taskType] = callback
			}
			err := ValidateTaskTypesAndConfig(Workflow{Tasks: []Task{{ID: "load", Type: tc.taskType}}}, registry)
			if tc.wantValid {
				if err != nil || calls != 1 {
					t.Errorf("got error %v and %d calls, want success and 1 call", err, calls)
				}
				return
			}
			if err == nil || calls != 0 {
				t.Errorf("got error %v and %d calls, want rejection and no callback", err, calls)
			}
		})
	}
}
