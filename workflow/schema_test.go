package workflow

import (
	"strings"
	"testing"
)

func TestDecodeWorkflowSchema(t *testing.T) {
	cases := []struct {
		name, definition, wantErr string
	}{
		{"missing name", `{"tasks":[]}`, `missing required field "name"`},
		{"missing tasks", `{"name":"test"}`, `missing required field "tasks"`},
		{"null name", `{"name":null,"tasks":[]}`, `field "name" must not be null`},
		{"null tasks", `{"name":"test","tasks":null}`, `field "tasks" must not be null`},
		{"wrong tasks type", `{"name":"test","tasks":{}}`, `workflow field "tasks" must be an array`},
		{"null task", `{"name":"test","tasks":[null]}`, `task at index 0 must be a JSON object, not null`},
		{"non-object task", `{"name":"test","tasks":[1]}`, `task at index 0 must be a JSON object`},
		{"missing ID", `{"name":"test","tasks":[{"type":"read_text"}]}`, `task at index 0: missing required field "id"`},
		{"missing type", `{"name":"test","tasks":[{"id":"load"}]}`, `task at index 0: missing required field "type"`},
		{"null ID", `{"name":"test","tasks":[{"id":null,"type":"read_text"}]}`, `field "id" must not be null`},
		{"null type", `{"name":"test","tasks":[{"id":"load","type":null}]}`, `field "type" must not be null`},
		{"null predecessor", `{"name":"test","tasks":[{"id":"load","type":"read_text","input_from":null}]}`, `field "input_from" must not be null`},
		{"null initial flag", `{"name":"test","tasks":[{"id":"load","type":"read_text","use_initial_input":null}]}`, `field "use_initial_input" must not be null`},
		{"null config", `{"name":"test","tasks":[{"id":"load","type":"read_text","config":null}]}`, `field "config" must not be null`},
		{"wrong workflow case", `{"NAME":"test","tasks":[]}`, `json: unknown field "NAME"`},
		{"wrong task case", `{"name":"test","tasks":[{"ID":"load","type":"read_text"}]}`, `json: unknown field "ID"`},
		{"case alias with correct key", `{"name":"test","NAME":"other","tasks":[]}`, `json: unknown field "NAME"`},
		{"camel case binding", `{"name":"test","tasks":[{"id":"load","type":"read_text","inputFrom":"other"}]}`, `json: unknown field "inputFrom"`},
		{"wrong scalar name type", `{"name":123,"tasks":[]}`, `cannot unmarshal number`},
		{"wrong scalar ID type", `{"name":"test","tasks":[{"id":1,"type":"read_text"}]}`, `cannot unmarshal number`},
		{"wrong scalar type type", `{"name":"test","tasks":[{"id":"load","type":1}]}`, `cannot unmarshal number`},
		{"wrong scalar predecessor type", `{"name":"test","tasks":[{"id":"load","type":"read_text","input_from":1}]}`, `cannot unmarshal number`},
		{"wrong scalar flag type", `{"name":"test","tasks":[{"id":"load","type":"read_text","use_initial_input":"true"}]}`, `cannot unmarshal string`},
		{"deterministic unknown fields", `{"name":"test","tasks":[],"zzz":true,"aaa":true}`, `json: unknown field "aaa"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeWorkflow(strings.NewReader(tc.definition))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("got error %v, want error containing %q", err, tc.wantErr)
			}
			if got.Name != "" || got.Tasks != nil {
				t.Errorf("expected zero workflow, got %+v", got)
			}
		})
	}
}

func TestDecodeWorkflowSchemaDefaults(t *testing.T) {
	got, err := DecodeWorkflow(strings.NewReader(`{"name":"test","tasks":[{"id":"load","type":"read_text"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tasks) != 1 {
		t.Fatalf("got %d tasks, want 1", len(got.Tasks))
	}
	task := got.Tasks[0]
	if task.InputFrom != "" || task.UseInitialInput || task.Config != nil {
		t.Errorf("optional fields did not retain defaults: %+v", task)
	}
}

func TestLoadAndValidateWorkflowMetadata(t *testing.T) {
	cases := []struct {
		name, definition, wantErr string
	}{
		{"empty definition", `{}`, `missing required field "name"`},
		{"empty name", `{"name":"","tasks":[{"id":"load","type":"read_text"}]}`, `validate workflow metadata: workflow name must not be empty`},
		{"whitespace name", `{"name":" \t","tasks":[{"id":"load","type":"read_text"}]}`, `validate workflow metadata: workflow name must not be empty`},
		{"empty tasks", `{"name":"test","tasks":[]}`, `validate workflow metadata: workflow must contain at least one task`},
		{"valid metadata", `{"name":"test","tasks":[{"id":"load","type":"read_text"}]}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LoadAndValidateWorkflow(strings.NewReader(tc.definition), nil, TaskRegistry{"read_text": nil})
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("got error %v, want error containing %q", err, tc.wantErr)
				}
				if got.Name != "" || got.Tasks != nil {
					t.Errorf("expected zero workflow, got %+v", got)
				}
				return
			}
			if err != nil || got.Name != "test" || len(got.Tasks) != 1 {
				t.Fatalf("got workflow %+v, error %v", got, err)
			}
		})
	}
}

func TestLoadAndValidateWorkflowPreservesSchemaValues(t *testing.T) {
	definition := `{"name":"  label  ","tasks":[{"id":"Load","type":"read_text","config":{"NAME":null,"name":1}},{"id":"load","type":"read_text","input_from":"Load"},{"id":"internal space","type":"read_text","input_from":"load","use_initial_input":false,"config":{}}]}`
	got, err := LoadAndValidateWorkflow(strings.NewReader(definition), nil, TaskRegistry{"read_text": nil})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "  label  " || len(got.Tasks) != 3 {
		t.Fatalf("unexpected workflow: %+v", got)
	}
	if got.Tasks[0].ID != "Load" || got.Tasks[1].ID != "load" || got.Tasks[1].InputFrom != "Load" || got.Tasks[2].ID != "internal space" || got.Tasks[2].InputFrom != "load" {
		t.Errorf("identifiers or references changed: %+v", got.Tasks)
	}
	if string(got.Tasks[0].Config) != `{"NAME":null,"name":1}` || string(got.Tasks[2].Config) != `{}` {
		t.Errorf("configuration changed: %+v", got.Tasks)
	}
}
