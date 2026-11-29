package workflow

import "encoding/json"

// ConfigValidator validates operation-specific configuration.
// Validators receive a defensive copy of the configuration, or nil if omitted.
// They must treat configuration as read-only and must not execute tasks
// or produce external side effects.
type ConfigValidator func(config json.RawMessage) error

// TaskRegistry maps supported task types to configuration validators.
// A nil validator indicates no additional operation-specific validation.
//
// The registry provides a validation boundary, not task execution.
type TaskRegistry map[string]ConfigValidator
