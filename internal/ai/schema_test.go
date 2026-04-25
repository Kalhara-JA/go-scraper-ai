package ai

import "testing"

func TestParseRuntimeSchema_ObjectAndArray(t *testing.T) {
	schemaJSON := []byte(`{
		"type":"object",
		"properties":{
			"title":{"type":"string"},
			"tags":{"type":"array","items":{"type":"string"}}
		},
		"required":["title"]
	}`)

	schema, err := parseRuntimeSchema(schemaJSON)
	if err != nil {
		t.Fatalf("parseRuntimeSchema returned error: %v", err)
	}
	if schema.Type != "OBJECT" {
		t.Fatalf("unexpected type: %v", schema.Type)
	}
	if len(schema.Required) != 1 || schema.Required[0] != "title" {
		t.Fatalf("unexpected required fields: %#v", schema.Required)
	}
	if schema.Properties["tags"] == nil || schema.Properties["tags"].Items == nil {
		t.Fatalf("expected array items schema for tags")
	}
}

func TestParseRuntimeSchema_InvalidType(t *testing.T) {
	_, err := parseRuntimeSchema([]byte(`{"type":"funky"}`))
	if err == nil {
		t.Fatalf("expected error for unsupported schema type")
	}
}
