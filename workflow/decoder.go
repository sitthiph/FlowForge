package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// DecodeWorkflow decodes exactly one JSON workflow definition.
// It rejects unknown or incorrectly spelled definition fields, missing required
// fields, explicit null definition fields, additional non-whitespace content,
// duplicate properties and invalid Unicode.
//
// Semantic validation is performed separately.
func DecodeWorkflow(reader io.Reader) (Workflow, error) {
	decoder := json.NewDecoder(reader)

	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return Workflow{}, err
	}

	var extra json.RawMessage
	err := decoder.Decode(&extra)
	if err == nil {
		return Workflow{}, errors.New("multiple JSON documents are not allowed")
	}
	if err != io.EOF {
		return Workflow{}, err
	}

	if err := validateStrictJSON(raw); err != nil {
		return Workflow{}, err
	}

	if err := validateDefinitionSchema(raw); err != nil {
		return Workflow{}, err
	}

	typedDecoder := json.NewDecoder(bytes.NewReader(raw))
	typedDecoder.DisallowUnknownFields()

	var workflow Workflow
	if err := typedDecoder.Decode(&workflow); err != nil {
		return Workflow{}, err
	}
	return workflow, nil
}
