package engine

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// EvaluateTopLevelWhen checks for a top-level $when key in the document.
//
//   - If absent: returns (true, nil) — always include.
//   - If present and truthy: strips the $when key from the mapping and returns (true, nil).
//   - If present and falsy: returns (false, nil) — exclude the whole resource.
func EvaluateTopLevelWhen(doc *yaml.Node, params map[string]interface{}) (bool, error) {
	root := docRoot(doc)
	if root == nil || root.Kind != yaml.MappingNode {
		return true, nil
	}

	whenIdx := -1
	for i := 0; i < len(root.Content)-1; i += 2 {
		if root.Content[i].Value == "$when" {
			whenIdx = i
			break
		}
	}
	if whenIdx == -1 {
		return true, nil // no $when key
	}

	condNode := root.Content[whenIdx+1]
	result, err := EvaluateExpr(condNode, params)
	if err != nil {
		return false, fmt.Errorf("evaluating $when: %w", err)
	}

	if isTruthy(result) {
		// Strip the $when key-value pair.
		root.Content = append(root.Content[:whenIdx], root.Content[whenIdx+2:]...)
		return true, nil
	}
	return false, nil
}

// EvaluateExpr evaluates a condition node, which can be:
//   - A scalar: a $param reference or a literal value (bool/int/string).
//   - A mapping with a single $directive key ($gt, $lt, $eq, $and, $or, $not).
func EvaluateExpr(node *yaml.Node, params map[string]interface{}) (interface{}, error) {
	switch node.Kind {
	case yaml.ScalarNode:
		// Resolve $param reference.
		if m := fullRefRe.FindStringSubmatch(node.Value); len(m) > 0 {
			path := m[1]
			v, err := resolvePath(path, params)
			if err != nil {
				return false, nil // unknown param → falsy
			}
			return v, nil
		}
		// Decode literal value.
		var v interface{}
		if err := node.Decode(&v); err != nil {
			return node.Value, nil
		}
		return v, nil

	case yaml.MappingNode:
		if len(node.Content) < 2 {
			return false, fmt.Errorf("expression mapping is empty")
		}
		directive := node.Content[0].Value
		valueNode := node.Content[1]

		switch directive {
		case "$gt":
			a, b, err := evalTwoNumericArgs(valueNode, params)
			if err != nil {
				return false, err
			}
			return a > b, nil
		case "$lt":
			a, b, err := evalTwoNumericArgs(valueNode, params)
			if err != nil {
				return false, err
			}
			return a < b, nil
		case "$eq":
			a, b, err := evalTwoArgs(valueNode, params)
			if err != nil {
				return false, err
			}
			return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b), nil
		case "$and":
			return evalAll(valueNode, params)
		case "$or":
			return evalAny(valueNode, params)
		case "$not":
			v, err := EvaluateExpr(valueNode, params)
			if err != nil {
				return false, err
			}
			return !isTruthy(v), nil
		default:
			return false, fmt.Errorf("unknown expression directive %q", directive)
		}

	case yaml.SequenceNode:
		// A bare sequence is truthy if non-empty.
		return len(node.Content) > 0, nil
	}
	return false, fmt.Errorf("unexpected node kind %v in expression", node.Kind)
}

// isTruthy returns the truthiness of a Go value.
func isTruthy(v interface{}) bool {
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case bool:
		return val
	case int:
		return val != 0
	case int64:
		return val != 0
	case float64:
		return val != 0
	case string:
		return val != "" && val != "false" && val != "0"
	default:
		return true
	}
}

// evalTwoArgs evaluates a 2-element sequence node and returns both values.
func evalTwoArgs(seqNode *yaml.Node, params map[string]interface{}) (interface{}, interface{}, error) {
	if seqNode.Kind != yaml.SequenceNode || len(seqNode.Content) != 2 {
		return nil, nil, fmt.Errorf("expected 2-element sequence, got %d elements", len(seqNode.Content))
	}
	a, err := EvaluateExpr(seqNode.Content[0], params)
	if err != nil {
		return nil, nil, err
	}
	b, err := EvaluateExpr(seqNode.Content[1], params)
	if err != nil {
		return nil, nil, err
	}
	return a, b, nil
}

// evalTwoNumericArgs evaluates a 2-element sequence and converts both to float64.
func evalTwoNumericArgs(seqNode *yaml.Node, params map[string]interface{}) (float64, float64, error) {
	a, b, err := evalTwoArgs(seqNode, params)
	if err != nil {
		return 0, 0, err
	}
	fa, err := toFloat64(a)
	if err != nil {
		return 0, 0, fmt.Errorf("left operand: %w", err)
	}
	fb, err := toFloat64(b)
	if err != nil {
		return 0, 0, fmt.Errorf("right operand: %w", err)
	}
	return fa, fb, nil
}

// evalAll evaluates all elements in a sequence; returns true if all are truthy.
func evalAll(seqNode *yaml.Node, params map[string]interface{}) (bool, error) {
	if seqNode.Kind != yaml.SequenceNode {
		return false, fmt.Errorf("$and expects a sequence")
	}
	for _, child := range seqNode.Content {
		v, err := EvaluateExpr(child, params)
		if err != nil {
			return false, err
		}
		if !isTruthy(v) {
			return false, nil
		}
	}
	return true, nil
}

// evalAny evaluates all elements in a sequence; returns true if any is truthy.
func evalAny(seqNode *yaml.Node, params map[string]interface{}) (bool, error) {
	if seqNode.Kind != yaml.SequenceNode {
		return false, fmt.Errorf("$or expects a sequence")
	}
	for _, child := range seqNode.Content {
		v, err := EvaluateExpr(child, params)
		if err != nil {
			return false, err
		}
		if isTruthy(v) {
			return true, nil
		}
	}
	return false, nil
}

// toFloat64 converts an interface{} numeric value to float64.
func toFloat64(v interface{}) (float64, error) {
	switch val := v.(type) {
	case int:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case string:
		var f float64
		if _, err := fmt.Sscanf(val, "%g", &f); err != nil {
			return 0, fmt.Errorf("cannot convert %q to number", val)
		}
		return f, nil
	default:
		return 0, fmt.Errorf("cannot convert %T to number", v)
	}
}

// docRoot returns the root MappingNode of a DocumentNode, or nil.
func docRoot(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	if doc.Kind == yaml.MappingNode {
		return doc
	}
	return nil
}
