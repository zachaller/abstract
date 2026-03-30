package output

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// WriteToStdout marshals the nodes as multi-document YAML and writes to stdout.
func WriteToStdout(nodes []*yaml.Node) error {
	out, err := marshal(nodes)
	if err != nil {
		return err
	}
	_, err = os.Stdout.WriteString(out)
	return err
}

// WriteToDir writes each node to a separate file in dir, named <kind>-<name>.yaml.
func WriteToDir(nodes []*yaml.Node, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}
	for i, node := range nodes {
		kind, name := extractKindName(node)
		var filename string
		if kind != "" && name != "" {
			filename = fmt.Sprintf("%s-%s.yaml", strings.ToLower(kind), name)
		} else {
			filename = fmt.Sprintf("resource-%03d.yaml", i)
		}

		var buf bytes.Buffer
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(2)
		if err := enc.Encode(node); err != nil {
			return fmt.Errorf("encoding resource %d: %w", i, err)
		}
		if err := enc.Close(); err != nil {
			return err
		}
		path := filepath.Join(dir, filename)
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return fmt.Errorf("writing %q: %w", path, err)
		}
	}
	return nil
}

// marshal returns a multi-document YAML string for all nodes.
func marshal(nodes []*yaml.Node) (string, error) {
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

// extractKindName finds the kind and metadata.name from a document node.
func extractKindName(doc *yaml.Node) (kind, name string) {
	root := doc
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		root = doc.Content[0]
	}
	if root.Kind != yaml.MappingNode {
		return "", ""
	}
	for i := 0; i < len(root.Content)-1; i += 2 {
		switch root.Content[i].Value {
		case "kind":
			kind = root.Content[i+1].Value
		case "metadata":
			meta := root.Content[i+1]
			if meta.Kind == yaml.MappingNode {
				for j := 0; j < len(meta.Content)-1; j += 2 {
					if meta.Content[j].Value == "name" {
						name = meta.Content[j+1].Value
					}
				}
			}
		}
	}
	return kind, name
}
