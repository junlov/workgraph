package workgraph

import _ "embed"

// EmbeddedSchema is the JSON Schema compiled from schema/workgraph.yaml
// by LinkML's gen-json-schema (make schema-json).
//
//go:embed workgraph.schema.json
var EmbeddedSchema []byte
