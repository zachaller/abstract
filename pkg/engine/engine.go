package engine

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/zachaller/abstract/pkg/loader"
	"github.com/zachaller/abstract/pkg/validate"
)

// Render is the main pipeline. It loads the AbstractParams file, applies CLI
// overrides, validates, then processes each resource file in order.
//
// Returns a slice of resolved yaml.Node values (one per included resource file).
func Render(paramsFile string, resourceFiles []string, overrides map[string]string) ([]*yaml.Node, error) {
	// 1. Load and resolve params.
	ap, err := loader.LoadAbstractParams(paramsFile)
	if err != nil {
		return nil, err
	}

	params, err := validate.Validate(ap, overrides)
	if err != nil {
		return nil, fmt.Errorf("param validation failed: %w", err)
	}

	// 2. Process each resource file.
	var output []*yaml.Node
	for _, f := range resourceFiles {
		doc, err := loader.LoadResourceNode(f)
		if err != nil {
			return nil, err
		}

		// a. Top-level $when check.
		include, err := EvaluateTopLevelWhen(doc, params)
		if err != nil {
			return nil, fmt.Errorf("file %q: %w", f, err)
		}
		if !include {
			continue
		}

		// b. Process $if/$loop sibling directives.
		if err := ProcessSiblingDirectives(doc, params); err != nil {
			return nil, fmt.Errorf("file %q directives: %w", f, err)
		}

		// c. Resolve $varname scalar references.
		if err := ResolveScalars(doc, params); err != nil {
			return nil, fmt.Errorf("file %q scalars: %w", f, err)
		}

		output = append(output, doc)
	}

	return output, nil
}

// RenderToString marshals a slice of yaml.Node values to a multi-document YAML
// string separated by "---".
func RenderToString(nodes []*yaml.Node) (string, error) {
	if len(nodes) == 0 {
		return "", nil
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	for _, node := range nodes {
		if err := enc.Encode(node); err != nil {
			return "", fmt.Errorf("encoding node: %w", err)
		}
	}
	if err := enc.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ParseOverrides parses a slice of "key=value" strings into a map.
func ParseOverrides(sets []string) (map[string]string, error) {
	out := make(map[string]string, len(sets))
	for _, s := range sets {
		parts := strings.SplitN(s, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid --set value %q: expected key=value", s)
		}
		out[parts[0]] = parts[1]
	}
	return out, nil
}
