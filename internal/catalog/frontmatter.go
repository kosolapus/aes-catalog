package catalog

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// FrontMatterField is one ordered `key: value` pair of a YAML front matter
// block. Values are kept as strings; lists are joined with commas so the
// pair round-trips through the string maps used by the content shapes.
type FrontMatterField struct {
	Key   string
	Value string
}

const frontMatterDelim = "---"

// SplitFrontMatter separates a leading YAML front matter block from the
// markdown body. When the text has no block, ok is false and body is the
// whole text.
func SplitFrontMatter(text string) (fields []FrontMatterField, body string, ok bool) {
	t := strings.TrimLeft(text, "\ufeff")
	if !strings.HasPrefix(t, frontMatterDelim) {
		return nil, text, false
	}
	rest := t[len(frontMatterDelim):]
	nl := strings.IndexByte(rest, '\n')
	if nl < 0 || strings.TrimSpace(rest[:nl]) != "" {
		return nil, text, false
	}
	rest = rest[nl+1:]
	end := -1
	offset := 0
	for _, line := range strings.SplitAfter(rest, "\n") {
		if strings.TrimRight(line, "\r\n") == frontMatterDelim {
			end = offset
			offset += len(line)
			break
		}
		offset += len(line)
	}
	if end < 0 {
		return nil, text, false
	}
	raw := rest[:end]
	body = strings.TrimLeft(rest[offset:], "\r\n")
	fields, err := parseFrontMatter(raw)
	if err != nil {
		return nil, text, false
	}
	return fields, body, true
}

func parseFrontMatter(raw string) ([]FrontMatterField, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("front matter is not a mapping")
	}
	out := make([]FrontMatterField, 0, len(root.Content)/2)
	for i := 0; i+1 < len(root.Content); i += 2 {
		out = append(out, FrontMatterField{Key: root.Content[i].Value, Value: nodeString(root.Content[i+1])})
	}
	return out, nil
}

func nodeString(n *yaml.Node) string {
	switch n.Kind {
	case yaml.ScalarNode:
		return n.Value
	case yaml.SequenceNode:
		parts := make([]string, 0, len(n.Content))
		for _, c := range n.Content {
			parts = append(parts, nodeString(c))
		}
		return strings.Join(parts, ",")
	default:
		raw, err := yaml.Marshal(n)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(raw))
	}
}

// JoinFrontMatter renders an ordered front matter block followed by body.
// An empty field list yields the body alone.
func JoinFrontMatter(fields []FrontMatterField, body string) string {
	if len(fields) == 0 {
		return body
	}
	var sb strings.Builder
	sb.WriteString(frontMatterDelim + "\n")
	for _, f := range fields {
		sb.WriteString(f.Key)
		sb.WriteString(": ")
		sb.WriteString(YAMLScalar(f.Value))
		sb.WriteByte('\n')
	}
	sb.WriteString(frontMatterDelim + "\n\n")
	sb.WriteString(body)
	return sb.String()
}

// YAMLScalar quotes a string so it is a valid single YAML scalar. Plain
// values stay plain; anything ambiguous is emitted the way yaml.v3 would.
func YAMLScalar(v string) string {
	switch v {
	case "":
		return `""`
	case "true", "false":
		// Booleans stay typed so harness parsers see a bool, not a string.
		return v
	}
	raw, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%q", v)
	}
	s := strings.TrimRight(string(raw), "\n")
	if strings.Contains(s, "\n") {
		// Block scalars need their continuation lines indented under the key.
		return strings.ReplaceAll(s, "\n", "\n  ")
	}
	return s
}

// FieldsFromMap orders a string map deterministically for rendering,
// placing the given preferred keys first.
func FieldsFromMap(m map[string]string, first ...string) []FrontMatterField {
	seen := map[string]bool{}
	out := make([]FrontMatterField, 0, len(m))
	for _, k := range first {
		if v, ok := m[k]; ok {
			out = append(out, FrontMatterField{Key: k, Value: v})
			seen[k] = true
		}
	}
	rest := make([]string, 0, len(m))
	for k := range m {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, FrontMatterField{Key: k, Value: m[k]})
	}
	return out
}

// FieldsToMap flattens ordered fields into a map (last key wins).
func FieldsToMap(fields []FrontMatterField) map[string]string {
	if len(fields) == 0 {
		return nil
	}
	out := make(map[string]string, len(fields))
	for _, f := range fields {
		out[f.Key] = f.Value
	}
	return out
}

// SetField sets or overrides a key in place, preserving order.
func SetField(fields []FrontMatterField, key, value string) []FrontMatterField {
	for i := range fields {
		if fields[i].Key == key {
			fields[i].Value = value
			return fields
		}
	}
	return append(fields, FrontMatterField{Key: key, Value: value})
}

// GetField looks a key up in ordered fields.
func GetField(fields []FrontMatterField, key string) (string, bool) {
	for _, f := range fields {
		if f.Key == key {
			return f.Value, true
		}
	}
	return "", false
}
