package workflow

import (
	"strings"
	"testing"
)

func TestValidateStrictJSON(t *testing.T) {
	cases := []struct {
		name    string
		data    string
		wantErr string
	}{
		{"nested valid values", `{"a":[{"b":null},true,12],"c":{}}`, ""},
		{"duplicate root key", `{"a":1,"a":2}`, `duplicate JSON property "a"`},
		{"duplicate nested key", `{"a":{"b":1,"b":2}}`, `duplicate JSON property "b"`},
		{"duplicate inside array", `[{"a":1,"a":2}]`, `duplicate JSON property "a"`},
		{"escaped equivalent key", `{"id":1,"\u0069d":2}`, `duplicate JSON property "id"`},
		{"escaped equivalent Unicode key", `{"😀":1,"\uD83D\uDE00":2}`, `duplicate JSON property "😀"`},
		{"separate object scopes", `{"a":{"id":1},"b":{"id":2},"id":3}`, ""},
		{"case-sensitive keys", `{"a":1,"A":2}`, ""},
		{"invalid UTF-8 value", "{\"a\":\"\xff\"}", "valid UTF-8"},
		{"invalid UTF-8 key", "{\"\xff\":1}", "valid UTF-8"},
		{"high surrogate alone", `"\uD800"`, "unpaired Unicode surrogate"},
		{"low surrogate alone", `"\uDC00"`, "unpaired Unicode surrogate"},
		{"high followed by ordinary escape", `"\uD800\u0041"`, "unpaired Unicode surrogate"},
		{"high followed by literal text", `"\uD800x"`, "unpaired Unicode surrogate"},
		{"high followed by high", `"\uD800\uD800"`, "unpaired Unicode surrogate"},
		{"valid surrogate pair", `"\uD83D\uDE00"`, ""},
		{"literal replacement character", `"�"`, ""},
		{"escaped replacement character", `"\uFFFD"`, ""},
		{"escaped literal backslash", `"\\uD800"`, ""},
		{"ordinary escaped quote", `"a\"b"`, ""},
		{"large integer", `{"n":9007199254740993123456789}`, ""},
		{"large exponent", `{"n":1e10000}`, ""},
		{"trailing whitespace", "{}\r\n\t ", ""},
		{"multiple values", `{} {}`, "exactly one valid JSON value"},
		{"malformed value", `{"a":`, "exactly one valid JSON value"},
		{"BOM", "\xef\xbb\xbf{}", "exactly one valid JSON value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateStrictJSON([]byte(tc.data))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got error %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}
