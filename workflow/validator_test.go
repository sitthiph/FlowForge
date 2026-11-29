package workflow

import "testing"

func TestValidateIdentityAndOrder(t *testing.T) {
	cases := []struct {
		name    string
		tasks   []Task
		wantErr string
	}{
		{
			name: "valid ordered workflow",
			tasks: []Task{
				{ID: "load"},
				{ID: "normalize", InputFrom: "load"},
				{ID: "analyze", InputFrom: "normalize"},
			},
		},
		{
			name: "tasks without references",
			tasks: []Task{
				{ID: "load"},
				{ID: "analyze"},
			},
		},
		{
			name: "empty task ID",
			tasks: []Task{
				{ID: ""},
			},
			wantErr: "task at index 0 has an empty ID",
		},
		{
			name: "whitespace-only task ID",
			tasks: []Task{
				{ID: "   "},
			},
			wantErr: "task at index 0 has an empty ID",
		},
		{
			name: "duplicate task ID",
			tasks: []Task{
				{ID: "load"},
				{ID: "load"},
			},
			wantErr: `duplicate task ID "load"`,
		},
		{
			name: "self-reference",
			tasks: []Task{
				{ID: "load", InputFrom: "load"},
			},
			wantErr: `task "load" references itself`,
		},
		{
			name: "forward reference",
			tasks: []Task{
				{ID: "load", InputFrom: "analyze"},
				{ID: "analyze"},
			},
			wantErr: `task "load" references "analyze", which is not an earlier task`,
		},
		{
			name: "nonexistent reference",
			tasks: []Task{
				{ID: "load"},
				{ID: "analyze", InputFrom: "unknown"},
			},
			wantErr: `task "analyze" references "unknown", which is not an earlier task`,
		},
		{
			name: "non-adjacent earlier reference",
			tasks: []Task{
				{ID: "load"},
				{ID: "normalize", InputFrom: "load"},
				{ID: "analyze", InputFrom: "load"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			workflow := Workflow{
				Name:  "test-workflow",
				Tasks: tc.tasks,
			}

			err := ValidateIdentityAndOrder(workflow)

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

func TestValidateIdentityAndOrderIdentifierSpelling(t *testing.T) {
	cases := []struct {
		name    string
		tasks   []Task
		wantErr string
	}{
		{"leading ID whitespace", []Task{{ID: " load"}}, `task ID " load" must not have surrounding whitespace`},
		{"trailing ID whitespace", []Task{{ID: "load "}}, `task ID "load " must not have surrounding whitespace`},
		{"Unicode ID whitespace", []Task{{ID: "load\u00a0"}}, `task ID "load\u00a0" must not have surrounding whitespace`},
		{"padded reference", []Task{{ID: "load"}, {ID: "next", InputFrom: "load "}}, `task "next" predecessor reference "load " must not have surrounding whitespace`},
		{"whitespace only reference", []Task{{ID: "load"}, {ID: "next", InputFrom: " "}}, `task "next" predecessor reference " " must not have surrounding whitespace`},
		{"case sensitive reference mismatch", []Task{{ID: "load"}, {ID: "next", InputFrom: "Load"}}, `task "next" references "Load", which is not an earlier task`},
		{"case distinct IDs and exact references", []Task{{ID: "load"}, {ID: "Load", InputFrom: "load"}, {ID: "next", InputFrom: "Load"}}, ""},
		{"internal whitespace preserved", []Task{{ID: "load text"}, {ID: "next", InputFrom: "load text"}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIdentityAndOrder(Workflow{Tasks: tc.tasks})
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
