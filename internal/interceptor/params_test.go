package interceptor

import "testing"

func TestConstantParam(t *testing.T) {
	samples := []map[string]any{
		{"method": "GET", "url": "https://a.com"},
		{"method": "GET", "url": "https://b.com"},
		{"method": "GET", "url": "https://c.com"},
	}
	classes := ClassifyParams(samples)

	if c := classes["method"]; !c.Constant || c.Value != "GET" {
		t.Errorf("method = %+v, want constant GET", c)
	}
	if c := classes["url"]; c.Constant {
		t.Errorf("url classified constant, want variable")
	}
}

func TestVariableParamTypes(t *testing.T) {
	samples := []map[string]any{
		{"count": 1.0, "flag": true},
		{"count": 2.0, "flag": false},
	}
	classes := ClassifyParams(samples)
	if classes["count"].Type != "number" {
		t.Errorf("count type = %s, want number", classes["count"].Type)
	}
	if classes["flag"].Type != "boolean" {
		t.Errorf("flag type = %s, want boolean", classes["flag"].Type)
	}
}

func TestOptionalParam(t *testing.T) {
	samples := []map[string]any{
		{"a": "x", "opt": "y"},
		{"a": "z"},
	}
	classes := ClassifyParams(samples)
	if classes["a"].Optional {
		t.Error("param present everywhere marked optional")
	}
	if !classes["opt"].Optional {
		t.Error("param missing in one sample not marked optional")
	}
}

func TestGenerateSchema(t *testing.T) {
	classes := map[string]ParamClass{
		"url":    {Type: "string"},
		"method": {Constant: true, Value: "GET", Type: "string"},
		"limit":  {Type: "number", Optional: true},
	}
	schema := GenerateSchema(classes)

	props := schema["properties"].(map[string]any)
	if _, ok := props["url"]; !ok {
		t.Error("variable param missing from schema")
	}
	if _, ok := props["method"]; ok {
		t.Error("constant param leaked into schema")
	}

	required := schema["required"].([]any)
	if len(required) != 1 || required[0] != "url" {
		t.Errorf("required = %v, want [url]", required)
	}
}
