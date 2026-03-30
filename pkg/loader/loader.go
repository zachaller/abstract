package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/zachaller/abstract/pkg/api/v1alpha1"
)

// LoadAbstractParams reads and parses a kind: AbstractParams YAML file.
func LoadAbstractParams(path string) (*v1alpha1.AbstractParams, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading params file %q: %w", path, err)
	}
	var ap v1alpha1.AbstractParams
	if err := yaml.Unmarshal(data, &ap); err != nil {
		return nil, fmt.Errorf("parsing params file %q: %w", path, err)
	}
	return &ap, nil
}

// LoadResourceNode reads a YAML file and returns its root yaml.Node for
// directive-aware processing. The returned node is a DocumentNode.
func LoadResourceNode(path string) (*yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading resource file %q: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsing resource file %q: %w", path, err)
	}
	return &doc, nil
}

// DiscoverFiles scans dir for a params file (kind: AbstractParams) and all
// other .yaml resource files. Resource files are returned sorted alphabetically.
//
// The params file is identified by the presence of "kind: AbstractParams" in
// its content, or by the filename "params.yaml" as a fallback.
func DiscoverFiles(dir string) (paramsFile string, resourceFiles []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, fmt.Errorf("reading directory %q: %w", dir, err)
	}

	var yamlFiles []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		if ext == ".yaml" || ext == ".yml" {
			yamlFiles = append(yamlFiles, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(yamlFiles)

	for _, f := range yamlFiles {
		if isParamsFile(f) {
			paramsFile = f
		} else {
			resourceFiles = append(resourceFiles, f)
		}
	}

	if paramsFile == "" {
		return "", nil, fmt.Errorf("no AbstractParams file found in %q (expected kind: AbstractParams)", dir)
	}
	return paramsFile, resourceFiles, nil
}

// isParamsFile returns true if the file contains "kind: AbstractParams".
func isParamsFile(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	// Quick check: unmarshal just enough to read the Kind field.
	var meta struct {
		Kind string `yaml:"kind"`
	}
	if err := yaml.Unmarshal(data, &meta); err != nil {
		return false
	}
	return meta.Kind == "AbstractParams"
}
