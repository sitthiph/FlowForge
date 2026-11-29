# ADR 0002: Invocation input and task bindings

Status: Accepted

## Context

A workflow definition should be reusable with different input values. Editing the definition for each invocation ties the description of the work to one run's data. Implicitly passing every prior output also obscures which task supplies a value.

## Decision

Keep invocation input separate from the workflow definition. Represent input as `json.RawMessage` at the validation boundary. Nil means omitted. Supplied input must be one strict JSON object, which may be empty.

Each task may explicitly select invocation input through `use_initial_input` or an earlier task's output through `input_from`. A task cannot select both, and it may select neither. Multiple tasks may select the same invocation input. Configuration and runtime input are separate data sources. The loader checks presence, structure and binding compatibility without resolving values or opening files. It returns the validated definition, not a resolved request or a durable snapshot.

## Alternatives considered

- Embed invocation data in the workflow: rejected because it prevents reuse without changing the definition.
- Implicitly bind every preceding task: rejected because it hides the input source.
- Accept scalar or array invocation input at this boundary: rejected in favor of a consistent object representation.
- Treat a file path as an immutable value: rejected because the contents of a referenced file can change.

## Consequences and remaining design

Accepted nonsecret structured values must remain associated with their run when persistence is implemented. External references need a snapshot, immutable or versioned identity, content verification or safe refusal when reproducibility depends on them. Retry and recovery must not silently substitute changed data. Avoid persisting secrets. A general artifact store is not required.

Later components will handle the following responsibilities:

| Component | Responsibility |
| --- | --- |
| Input resolution | Resolve invocation data and committed predecessor outputs; preserve source and run identity; define structured-value, numeric, null and size policies. |
| Operations | Define usable inputs and safe source/output paths and collision behavior. |
| Persistence | Associate accepted definitions and inputs with a run, define snapshots and ensure atomic acceptance. |
| Execution | Dispatch only validated, accepted work and never pass uncommitted results. |
| Command-line interface | Define how invocation input is supplied and how errors are presented. |
| Retry and recovery | Verify references and account for uncertain external effects. |
| Dependency scheduling | Support multiple committed upstream outputs and prerequisites in a future format. |

These are design obligations for later components. A structurally valid input may still be unusable by an operation. End-to-end verification will require actual execution, persistence, reopening saved state and checking external references.

See the [workflow definition format](../workflow-definition.md) for input and binding rules.
