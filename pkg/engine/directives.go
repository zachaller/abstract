package engine

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ProcessSiblingDirectives walks the yaml.Node tree and processes $if, $loop,
// and $as sibling-key directives in every MappingNode encountered.
//
// Semantics:
//
//	$if: <expr>
//	<key>: <value>        ← controlled by $if; included if expr is truthy, removed if falsy
//
//	$loop: $listParam
//	$as: varName
//	<key>: <value>        ← repeated once per item; $as variable is bound to each item
//
// The $if, $loop, and $as key-value pairs are always removed from the output.
func ProcessSiblingDirectives(node *yaml.Node, params map[string]interface{}) error {
	return processNode(node, params)
}

func processNode(node *yaml.Node, params map[string]interface{}) error {
	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			if err := processNode(child, params); err != nil {
				return err
			}
		}
	case yaml.MappingNode:
		if err := processMappingDirectives(node, params); err != nil {
			return err
		}
		// Recurse into remaining value nodes.
		for i := 1; i < len(node.Content); i += 2 {
			if err := processNode(node.Content[i], params); err != nil {
				return err
			}
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			if err := processNode(child, params); err != nil {
				return err
			}
		}
	}
	return nil
}

// processMappingDirectives scans a MappingNode for $if and $loop/$as directives
// and rewrites its Content slice accordingly.
func processMappingDirectives(node *yaml.Node, params map[string]interface{}) error {
	var newContent []*yaml.Node
	i := 0
	for i < len(node.Content)-1 {
		keyNode := node.Content[i]
		valNode := node.Content[i+1]

		switch keyNode.Value {
		case "$if":
			// Evaluate condition.
			result, err := EvaluateExpr(valNode, params)
			if err != nil {
				return fmt.Errorf("evaluating $if: %w", err)
			}
			// Consume the $if key-value pair.
			i += 2
			// The next key-value pair is the controlled body (if it exists).
			if i < len(node.Content)-1 {
				bodyKey := node.Content[i]
				bodyVal := node.Content[i+1]
				i += 2
				if isTruthy(result) {
					newContent = append(newContent, bodyKey, bodyVal)
				}
				// If falsy: body pair is simply dropped.
			}

		case "$loop":
			// Read the list param reference from the value.
			listVal, err := resolveLoopParam(valNode, params)
			if err != nil {
				return fmt.Errorf("$loop: %w", err)
			}
			i += 2 // consume $loop pair

			// Expect $as next.
			if i >= len(node.Content)-1 || node.Content[i].Value != "$as" {
				return fmt.Errorf("$loop must be followed by $as")
			}
			loopVar := node.Content[i+1].Value
			i += 2 // consume $as pair

			// Next pair is the body template.
			if i >= len(node.Content)-1 {
				return fmt.Errorf("$loop/$as must be followed by a body key-value pair")
			}
			bodyKey := node.Content[i]
			bodyVal := node.Content[i+1]
			i += 2 // consume body pair

			// Expand the loop.
			expanded, err := expandLoop(bodyKey, bodyVal, loopVar, listVal, params)
			if err != nil {
				return fmt.Errorf("expanding $loop: %w", err)
			}
			newContent = append(newContent, expanded...)

		default:
			// Regular key-value pair: keep as-is.
			newContent = append(newContent, keyNode, valNode)
			i += 2
		}
	}

	node.Content = newContent
	return nil
}

// resolveLoopParam extracts the list value for $loop.
// The value node may be a scalar $ref or an inline sequence.
func resolveLoopParam(valNode *yaml.Node, params map[string]interface{}) ([]interface{}, error) {
	if valNode.Kind == yaml.ScalarNode {
		if m := fullRefRe.FindStringSubmatch(valNode.Value); len(m) > 0 {
			path := m[1]
			v, err := resolvePath(path, params)
			if err != nil {
				return nil, fmt.Errorf("param %q not found", path)
			}
			list, ok := v.([]interface{})
			if !ok {
				return nil, fmt.Errorf("param %q is not a list", path)
			}
			return list, nil
		}
	}
	if valNode.Kind == yaml.SequenceNode {
		var list []interface{}
		if err := valNode.Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	}
	return nil, fmt.Errorf("$loop value must be a list param reference or inline sequence")
}

// expandLoop generates key-value node pairs for each item in the list.
//
// When bodyVal is a SequenceNode with exactly one template item, all expanded
// items are merged into a single output SequenceNode (the common case for
// generating multiple volumeMounts, env vars, etc.).
//
// Otherwise, separate key-value pairs are generated for each item.
func expandLoop(
	bodyKey, bodyVal *yaml.Node,
	loopVar string,
	list []interface{},
	params map[string]interface{},
) ([]*yaml.Node, error) {
	if len(list) == 0 {
		return nil, nil
	}

	if bodyVal.Kind == yaml.SequenceNode && len(bodyVal.Content) == 1 {
		// Template sequence: one template item → expand into a merged sequence.
		templateItem := bodyVal.Content[0]
		outSeq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}

		for _, item := range list {
			merged := mergeParams(params, map[string]interface{}{loopVar: item})
			cloned := cloneNode(templateItem)
			if err := processNode(cloned, merged); err != nil {
				return nil, err
			}
			if err := resolveNode(cloned, merged); err != nil {
				return nil, err
			}
			outSeq.Content = append(outSeq.Content, cloned)
		}
		return []*yaml.Node{cloneNode(bodyKey), outSeq}, nil
	}

	// Fallback: generate a separate key-value pair per item.
	var result []*yaml.Node
	for _, item := range list {
		merged := mergeParams(params, map[string]interface{}{loopVar: item})
		clonedKey := cloneNode(bodyKey)
		clonedVal := cloneNode(bodyVal)
		if err := processNode(clonedVal, merged); err != nil {
			return nil, err
		}
		if err := resolveNode(clonedVal, merged); err != nil {
			return nil, err
		}
		result = append(result, clonedKey, clonedVal)
	}
	return result, nil
}

// mergeParams returns a new map with base params overridden by extra.
func mergeParams(base, extra map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{}, len(base)+len(extra))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range extra {
		merged[k] = v
	}
	return merged
}

// cloneNode performs a deep clone of a yaml.Node.
func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	clone := *n
	if len(n.Content) > 0 {
		clone.Content = make([]*yaml.Node, len(n.Content))
		for i, child := range n.Content {
			clone.Content[i] = cloneNode(child)
		}
	}
	return &clone
}
