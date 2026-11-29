# Workflow definition format

The `workflow` package loads JSON definitions and validates them against a caller-supplied task registry. The library does not execute tasks, and the command-line executable does not yet accept workflow definitions.

## Workflow and task fields

A workflow definition must be a single UTF-8 JSON object. Workflow and task property names are exact and case-sensitive. Unknown properties are rejected.

| Field | JSON type | Required | Rule |
| --- | --- | --- | --- |
| `name` | string | Yes | Must contain at least one non-whitespace character; preserved as supplied. |
| `tasks` | array of task objects | Yes | At least one task; declared order is preserved. |

Each task has the following fields:

| Field | JSON type | Required | Rule or default |
| --- | --- | --- | --- |
| `id` | string | Yes | Nonempty, unique, no surrounding whitespace. |
| `type` | string | Yes | Nonempty, no surrounding whitespace, exact registered type. |
| `input_from` | string | No | Omitted or `""` means no predecessor. Otherwise, an exact earlier task ID with no surrounding whitespace. |
| `use_initial_input` | boolean | No | Defaults to `false`. If true, invocation input is required and `input_from` must be empty. |
| `config` | object | Operation-dependent | Omission passes nil to the configuration validator; `{}` is structurally valid. |

Explicit `null` is invalid for every definition field, and every task array element must be an object. Omitted optional fields use their defaults. Nested nulls in configuration and invocation input objects are structurally valid. A configuration validator may impose additional requirements, including rejecting an omitted or empty configuration.

## Task identities and references

Task IDs, task type names and predecessor references are matched exactly and are case-sensitive. Internal whitespace is permitted. FlowForge does not trim, lowercase or normalize Unicode in identifiers. A task may reference any earlier task, not just the immediately preceding task. Self-references, forward references and references to nonexistent tasks are rejected. Declared order does not automatically bind outputs.

## Invocation input

Invocation input is passed separately from the definition as a `json.RawMessage`. In Go, nil means input was omitted. If input is supplied, it must be a valid JSON object; `{}` is allowed. Empty non-nil bytes, `null`, arrays, scalars and malformed JSON are rejected. The object must be valid even when no task requests it.

| `use_initial_input` | `input_from` | Binding |
| --- | --- | --- |
| `false` or omitted | Empty or omitted | No explicit external input source |
| `true` | Empty or omitted | Invocation input (required) |
| `false` or omitted | Earlier task ID | Earlier task output |
| `true` | Nonempty | Invalid: conflicting bindings |

More than one task may request the same invocation input. Validation checks presence, structure and binding compatibility; it does not resolve data, open referenced files or check that a value is usable by an operation. Later execution components will resolve inputs and enforce operation-specific requirements. The loader returns the definition, not a durable invocation snapshot.

## JSON integrity

Definitions, configurations and supplied invocation input must have valid JSON syntax and UTF-8 encoding. A UTF-8 byte order mark (BOM), unpaired escaped UTF-16 surrogates and duplicate object keys at any depth are rejected. Valid surrogate pairs and literal U+FFFD characters are allowed.

Keys are compared after decoding JSON escapes. For example, `"id"` and `"\u0069d"` are duplicates within one object. The same key may occur in separate objects. Keys inside configuration and invocation input are case-sensitive and are not restricted to the definition vocabulary.

The strict JSON check inspects numbers without converting them to `float64`. The loader keeps the raw configuration bytes, but numeric semantics for execution have yet to be defined. Trailing JSON whitespace is allowed. Additional documents and trailing non-whitespace text are rejected.

## Task registry

`TaskRegistry` maps supported task type names to `ConfigValidator` functions. An unregistered task type is rejected and is never interpreted as a shell command. A registered type with a nil validator has no additional operation-specific configuration checks; generic configuration checks still apply.

Each non-nil callback receives its own copy of the configuration bytes, or nil if no configuration was supplied. Callbacks must treat the configuration as read-only and must not execute tasks or produce external side effects. An earlier callback may run before a later registry or configuration failure. Defensive copying protects the accepted configuration if a callback modifies the argument it receives. It does not sandbox callbacks or make returned Go values immutable.

## Validation API

Use `LoadAndValidateWorkflow(reader, input, registry)` to validate a complete definition. The loader checks the definition in this order:

1. Decode one JSON document, check strict JSON and the fixed schema vocabulary, then decode into Go types.
2. Validate the workflow name and require at least one task.
3. Validate task identities and earlier references.
4. Validate invocation input and binding compatibility.
5. Validate registered task types, configuration objects and operation-specific configuration rules.

`DecodeWorkflow` alone does not establish whole-definition acceptance. For example, it can decode an empty name or task array, and the registry validator checks configuration object shape. Individual exported validators cover only their documented responsibilities.

The loader stops at the first error, wraps it with the validation stage and returns the zero-value `Workflow` on failure. Wrapped callback errors retain their identity for `errors.Is`. Error messages are for diagnostics; their wording is not a stable machine-readable protocol.

Examples of diagnostics:

```text
decode workflow: json: unknown field "NAME"
validate workflow metadata: workflow must contain at least one task
validate runtime input: task "load" requires initial workflow input
validate task type and config: task "load" has unsupported type "unknown"
```

## Example

This example validates one definition with two different invocation inputs. The operation names and `count_words` setting are illustrative; they do not represent implemented handlers or finalized production configuration schemas. Neither input file is opened, and no task output is produced.

```go
package main

import (
    "encoding/json"
    "fmt"
    "strings"

    "github.com/sitthiph/FlowForge/workflow"
)

func main() {
    definition := `{
        "name": "text-analysis",
        "tasks": [
            {"id": "load", "type": "read_text", "use_initial_input": true},
            {"id": "analyze", "type": "analyze_text", "input_from": "load",
             "config": {"count_words": true}}
        ]
    }`
    registry := workflow.TaskRegistry{
        "read_text":    nil,
        "analyze_text": nil,
    }
    for _, input := range []json.RawMessage{
        json.RawMessage(`{"path":"document-a.txt"}`),
        json.RawMessage(`{"path":"document-b.txt"}`),
    } {
        accepted, err := workflow.LoadAndValidateWorkflow(
            strings.NewReader(definition), input, registry,
        )
        if err != nil {
            panic(err)
        }
        fmt.Println(accepted.Name, len(accepted.Tasks))
    }
}
```

Expected output:

```text
text-analysis 2
text-analysis 2
```

Changing `input_from` to `"missing"`, omitting required invocation input or using an unregistered task type causes validation to fail.

## Compatibility and limitations

The first workflow format does not accept a `version` property. Incompatible changes will require an explicit compatibility or versioning decision. The current format supports ordered tasks and one explicit input source per task. Dependency graphs and multiple upstream inputs are outside the current contract. Payload size limits, resolved value representations, persistence, reference verification, CLI syntax and production operation schemas remain to be defined.

See [workflow definition and validation](decisions/0001-workflow-definition.md) and [invocation input and task bindings](decisions/0002-invocation-input.md) for the design rationale.
