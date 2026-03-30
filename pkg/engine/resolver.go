package engine

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// identifierRe matches $identifier or $identifier.field.subfield
// Identifiers may contain letters, digits, underscores, and hyphens.
var identifierRe = regexp.MustCompile(`\$([a-zA-Z][a-zA-Z0-9_\-]*)(?:\.([a-zA-Z][a-zA-Z0-9_\-]*))*`)

// fullRefRe matches when the entire scalar value is a single $ref (possibly with dot-path).
var fullRefRe = regexp.MustCompile(`^\$([a-zA-Z][a-zA-Z0-9_\-]*(?:\.[a-zA-Z][a-zA-Z0-9_\-]*)*)$`)

// ResolveScalars walks the yaml.Node tree and replaces $paramName references
// with their resolved values from the params map.
//
// Type preservation:
//   - If the entire scalar value is exactly "$name" and the param is an int/bool/float,
//     the node's Tag is updated to match (!!int, !!bool, !!float).
//   - If the value is a mixed string like "$image:$tag", all refs are stringified
//     and the result is kept as !!str.
func ResolveScalars(node *yaml.Node, params map[string]interface{}) error {
	return resolveNode(node, params)
}

func resolveNode(node *yaml.Node, params map[string]interface{}) error {
	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			if err := resolveNode(child, params); err != nil {
				return err
			}
		}
	case yaml.MappingNode:
		// Recurse into value nodes only (odd indices); key nodes are not substituted.
		for i := 1; i < len(node.Content); i += 2 {
			if err := resolveNode(node.Content[i], params); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			if err := resolveNode(child, params); err != nil {
				return err
			}
		}
	case yaml.ScalarNode:
		return resolveScalar(node, params)
	}
	return nil
}

func resolveScalar(node *yaml.Node, params map[string]interface{}) error {
	val := node.Value

	// Whole-value match: replace with the typed param value.
	if m := fullRefRe.FindStringSubmatch(val); len(m) > 0 {
		path := m[1] // everything after $
		resolved, err := resolvePath(path, params)
		if err != nil {
			// Unknown param: leave as-is.
			return nil
		}
		setNodeValue(node, resolved)
		return nil
	}

	// Partial match: string interpolation — stringify all $refs and substitute.
	if strings.Contains(val, "$") {
		newVal := identifierRe.ReplaceAllStringFunc(val, func(match string) string {
			path := match[1:] // strip leading $
			resolved, err := resolvePath(path, params)
			if err != nil {
				return match // unknown: leave as-is
			}
			return fmt.Sprintf("%v", resolved)
		})
		if newVal != val {
			node.Value = newVal
			node.Tag = "!!str"
		}
	}
	return nil
}

// resolvePath navigates a dot-separated path (e.g. "vol.name") through the
// params map, returning the final value.
func resolvePath(path string, params map[string]interface{}) (interface{}, error) {
	parts := strings.SplitN(path, ".", 2)
	val, exists := params[parts[0]]
	if !exists {
		return nil, fmt.Errorf("unknown param %q", parts[0])
	}
	if len(parts) == 1 {
		return val, nil
	}
	// Navigate into a nested map.
	m, ok := toStringMap(val)
	if !ok {
		return nil, fmt.Errorf("param %q is not a map, cannot access field %q", parts[0], parts[1])
	}
	return resolvePath(parts[1], m)
}

// toStringMap converts interface{} to map[string]interface{} if possible.
func toStringMap(v interface{}) (map[string]interface{}, bool) {
	switch m := v.(type) {
	case map[string]interface{}:
		return m, true
	case map[interface{}]interface{}:
		out := make(map[string]interface{}, len(m))
		for k, v := range m {
			out[fmt.Sprintf("%v", k)] = v
		}
		return out, true
	}
	return nil, false
}

// setNodeValue updates a ScalarNode's Value and Tag to match the Go value type.
func setNodeValue(node *yaml.Node, v interface{}) {
	node.Kind = yaml.ScalarNode
	switch val := v.(type) {
	case int:
		node.Value = fmt.Sprintf("%d", val)
		node.Tag = "!!int"
	case int32:
		node.Value = fmt.Sprintf("%d", val)
		node.Tag = "!!int"
	case int64:
		node.Value = fmt.Sprintf("%d", val)
		node.Tag = "!!int"
	case float32:
		node.Value = fmt.Sprintf("%g", val)
		node.Tag = "!!float"
	case float64:
		node.Value = fmt.Sprintf("%g", val)
		node.Tag = "!!float"
	case bool:
		if val {
			node.Value = "true"
		} else {
			node.Value = "false"
		}
		node.Tag = "!!bool"
	case string:
		node.Value = val
		node.Tag = "!!str"
	default:
		node.Value = fmt.Sprintf("%v", val)
		node.Tag = "!!str"
	}
}
