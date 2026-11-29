# ADR 0001: Workflow definition and validation

Status: Accepted

## Context

The engine needs a predictable definition format before execution and persistence can rely on accepted work. Go's standard JSON decoder alone permits some ambiguous inputs, including duplicate keys and case-insensitive field matches. It can also replace malformed Unicode and leave scalar fields at their zero values when explicit nulls are decoded into a fresh struct.

The initial format describes ordered work and preserves task identities. Dependency graphs and schema migrations can wait until their requirements are defined.

## Decision

Use a strict JSON object with `name` and `tasks`. Each task requires `id` and `type` and may contain `input_from`, `use_initial_input` and `config` fields. At whole-definition acceptance, names must contain a non-whitespace character and task collections must contain at least one task. Reject unknown or incorrectly capitalized definition keys, explicit null definition fields and null task elements. Optional omitted fields retain their defaults; nested data nulls remain structurally valid.

Accept one valid UTF-8 JSON document. Reject the UTF-8 BOM, malformed Unicode escapes and duplicate decoded property names at all depths, including nested configuration and invocation input. Inspect numbers without converting them to floating-point values. Preserve raw configuration bytes. These rules reduce ambiguity between consumers, including future Go and Python components.

Use exact case-sensitive IDs and type names, without surrounding whitespace or automatic normalization. References must identify earlier tasks. A caller-supplied registry determines which operations are supported, and optional configuration validators receive defensive copies of their inputs. This separates validation from execution and protects accepted configuration from accidental callback mutation. Callbacks remain trusted and must not perform external side effects.

The format has no `version` field at present. Introduce a compatibility and migration policy before making incompatible schema or persisted-format changes.

## Alternatives considered

- Permissive JSON decoding and last-write-wins duplicate handling: rejected because consumers may disagree about the meaning of a definition.
- Normalizing identifiers: rejected because changing a task identity silently could break references.
- Hardcoding operation names in the decoder: rejected because the operation registry is a separate capability boundary.
- Introducing a dependency graph and version migration mechanism immediately: deferred until their requirements are defined.

## Consequences

The loader rejects malformed or ambiguous definitions, including some inputs that Go's standard decoder would accept. The validation API remains independent of task execution.

Supporting dependency graphs and multiple input sources will require changes to the format. Production Go and trusted Python operations will define their own configuration schemas. Schema evolution must be coordinated with the persistence and migration design before incompatible changes are introduced.

See the [workflow definition format](../workflow-definition.md) for the complete validation contract.
