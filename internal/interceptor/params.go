package interceptor

import "fmt"

// ParamClass describes one parameter observed across pattern occurrences
// (E05-F03-T01).
type ParamClass struct {
	Constant bool
	Value    any    // set when Constant
	Type     string // JSON Schema type of observed values
	Optional bool   // missing in at least one sample
}

func jsonType(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case float64, float32, int, int64:
		return "number"
	case bool:
		return "boolean"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	default:
		return "string"
	}
}

// ClassifyParams analyzes argument samples: a parameter with a single
// distinct value is constant; others are variable and typed.
func ClassifyParams(samples []map[string]any) map[string]ParamClass {
	if len(samples) == 0 {
		return nil
	}

	keys := map[string]bool{}
	for _, s := range samples {
		for k := range s {
			keys[k] = true
		}
	}

	out := make(map[string]ParamClass, len(keys))
	for k := range keys {
		var values []any
		present := 0
		for _, s := range samples {
			if v, ok := s[k]; ok {
				values = append(values, v)
				present++
			}
		}
		pc := ParamClass{
			Optional: present < len(samples),
			Type:     jsonType(values[0]),
		}
		allSame := true
		first := fmt.Sprintf("%v", values[0])
		for _, v := range values[1:] {
			if fmt.Sprintf("%v", v) != first {
				allSame = false
				break
			}
		}
		if allSame && present == len(samples) {
			pc.Constant = true
			pc.Value = values[0]
		}
		out[k] = pc
	}
	return out
}

// GenerateSchema builds a JSON Schema for the variable parameters
// (E05-F03-T02); constants are baked into the artifact content instead.
func GenerateSchema(classes map[string]ParamClass) map[string]any {
	props := map[string]any{}
	var required []any
	for name, pc := range classes {
		if pc.Constant {
			continue
		}
		props[name] = map[string]any{"type": pc.Type}
		if !pc.Optional {
			required = append(required, name)
		}
	}
	schema := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if required != nil {
		schema["required"] = required
	}
	return schema
}
