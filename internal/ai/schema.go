package ai

import (
	"encoding/json"
	"fmt"

	genai "google.golang.org/genai"
)

func parseRuntimeSchema(schemaJSON []byte) (*genai.Schema, error) {
	var raw map[string]any
	if err := json.Unmarshal(schemaJSON, &raw); err != nil {
		return nil, fmt.Errorf("invalid json schema: %w", err)
	}
	converted, err := convertSchema(raw)
	if err != nil {
		return nil, fmt.Errorf("convert json schema: %w", err)
	}
	return converted, nil
}

func convertSchema(raw map[string]any) (*genai.Schema, error) {
	t, _ := raw["type"].(string)
	switch t {
	case "object":
		out := &genai.Schema{
			Type:       genai.TypeObject,
			Properties: map[string]*genai.Schema{},
		}
		if required, ok := raw["required"].([]any); ok {
			for _, v := range required {
				if key, ok := v.(string); ok {
					out.Required = append(out.Required, key)
				}
			}
		}
		props, _ := raw["properties"].(map[string]any)
		for key, v := range props {
			childRaw, ok := v.(map[string]any)
			if !ok {
				continue
			}
			child, err := convertSchema(childRaw)
			if err != nil {
				return nil, err
			}
			out.Properties[key] = child
		}
		return out, nil
	case "array":
		itemRaw, _ := raw["items"].(map[string]any)
		itemSchema := &genai.Schema{Type: genai.TypeString}
		if itemRaw != nil {
			converted, err := convertSchema(itemRaw)
			if err != nil {
				return nil, err
			}
			itemSchema = converted
		}
		return &genai.Schema{Type: genai.TypeArray, Items: itemSchema}, nil
	case "integer":
		return &genai.Schema{Type: genai.TypeInteger}, nil
	case "number":
		return &genai.Schema{Type: genai.TypeNumber}, nil
	case "boolean":
		return &genai.Schema{Type: genai.TypeBoolean}, nil
	case "string", "":
		return &genai.Schema{Type: genai.TypeString}, nil
	default:
		return nil, fmt.Errorf("unsupported schema type: %s", t)
	}
}
