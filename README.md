# FlowForge

FlowForge is a local-first workflow orchestration engine written in Go. It is designed to take care of execution, retries and state tracking so developers do not have to write that logic for every multi-step local workflow.

## Development status

The current library loads and validates JSON workflow definitions. It checks task identities, declared order, input bindings and operation-specific configuration through a caller-supplied registry.

For now, the executable only prints `FlowForge`. Task execution, built-in Go operations, trusted Python subprocesses, SQLite-backed checkpoints, retries, restart recovery, dependency-aware scheduling and bounded concurrency are planned features. The project does not aim to execute arbitrary shell commands.

## Requirements

- Go 1.27.4 (the version specified in `go.mod`)
- Git

## Build

From the repository root, build a local executable:

```sh
go build -o flowforge .
```

On Windows, use:

```sh
go build -o flowforge.exe .
```

To run the current scaffold without building a named executable, use `go run .`.

## Development

Format the source, run static analysis and uncached tests, then compile all packages:

```sh
go fmt ./...
go vet ./...
go test -v -count=1 ./...
go build ./...
```

## Documentation

- [Workflow definition format](docs/workflow-definition.md)
- [Workflow definition and validation decisions](docs/decisions/0001-workflow-definition.md)
- [Invocation input and task bindings](docs/decisions/0002-invocation-input.md)

## License

Licensed under the [Apache License 2.0](LICENSE).
