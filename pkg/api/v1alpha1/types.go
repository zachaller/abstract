package v1alpha1

import "gopkg.in/yaml.v3"

// AbstractParams is the KRM kind that defines parameter values for a set of
// resource templates. It is the only new apiVersion/kind introduced by abstract;
// the resource files (Deployment, Service, etc.) remain standard Kubernetes YAML.
type AbstractParams struct {
	APIVersion string              `yaml:"apiVersion"`
	Kind       string              `yaml:"kind"`
	Metadata   ObjectMeta          `yaml:"metadata"`
	Params     map[string]ParamDef `yaml:"params"`
}

// ObjectMeta holds the standard name/namespace fields.
type ObjectMeta struct {
	Name      string `yaml:"name"`
	Namespace string `yaml:"namespace,omitempty"`
}

// ParamDef represents a single parameter. It supports two forms in YAML:
//
// Simple (scalar value, type inferred):
//
//	image: nginx
//	replicas: 3
//	expose: true
//
// Annotated (mapping with explicit fields):
//
//	max-replicas:
//	  type: int
//	  default: 10
//	  description: "HPA upper bound"
//
//	image:
//	  type: string
//	  value: nginx
//	  description: "Container image name"
type ParamDef struct {
	Value       interface{}
	Type        string
	Default     interface{}
	Description string
}

// UnmarshalYAML implements yaml.Unmarshaler to handle both simple and annotated forms.
func (p *ParamDef) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		// Simple form: the scalar value IS the param value.
		var v interface{}
		if err := value.Decode(&v); err != nil {
			return err
		}
		p.Value = v
		return nil

	case yaml.SequenceNode:
		// Simple form: a list value.
		var v interface{}
		if err := value.Decode(&v); err != nil {
			return err
		}
		p.Value = v
		return nil

	case yaml.MappingNode:
		// Check whether this is an annotated param (has type/default/description/value keys)
		// or a plain map value.
		if isAnnotatedParam(value) {
			type annotated struct {
				Value       interface{} `yaml:"value"`
				Type        string      `yaml:"type"`
				Default     interface{} `yaml:"default"`
				Description string      `yaml:"description"`
			}
			var a annotated
			if err := value.Decode(&a); err != nil {
				return err
			}
			p.Value = a.Value
			p.Type = a.Type
			p.Default = a.Default
			p.Description = a.Description
			return nil
		}
		// Plain map value.
		var v interface{}
		if err := value.Decode(&v); err != nil {
			return err
		}
		p.Value = v
		return nil
	}
	return nil
}

// isAnnotatedParam returns true if the mapping node contains at least one of the
// reserved annotation keys: type, default, description, value.
func isAnnotatedParam(node *yaml.Node) bool {
	for i := 0; i < len(node.Content)-1; i += 2 {
		switch node.Content[i].Value {
		case "type", "default", "description", "value":
			return true
		}
	}
	return false
}

// ResolvedValue returns the effective value to use: Value if set, otherwise Default.
// Returns (nil, false) if neither is set (required param not provided).
func (p *ParamDef) ResolvedValue() (interface{}, bool) {
	if p.Value != nil {
		return p.Value, true
	}
	if p.Default != nil {
		return p.Default, true
	}
	return nil, false
}
