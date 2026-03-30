package v1alpha1_test

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/zachaller/abstract/pkg/api/v1alpha1"
)

func TestParamDef_SimpleString(t *testing.T) {
	input := `image: nginx`
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["image"]
	if p.Value != "nginx" {
		t.Errorf("expected Value=nginx, got %v", p.Value)
	}
}

func TestParamDef_SimpleInt(t *testing.T) {
	input := `replicas: 3`
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["replicas"]
	if p.Value != 3 {
		t.Errorf("expected Value=3, got %v (%T)", p.Value, p.Value)
	}
}

func TestParamDef_SimpleBool(t *testing.T) {
	input := `expose: true`
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["expose"]
	if p.Value != true {
		t.Errorf("expected Value=true, got %v", p.Value)
	}
}

func TestParamDef_SimpleList(t *testing.T) {
	input := "volumes:\n  - a\n  - b"
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["volumes"]
	list, ok := p.Value.([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", p.Value)
	}
	if len(list) != 2 {
		t.Errorf("expected 2 items, got %d", len(list))
	}
}

func TestParamDef_Annotated(t *testing.T) {
	input := `
max-replicas:
  type: int
  default: 10
  description: "HPA upper bound"
`
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["max-replicas"]
	if p.Type != "int" {
		t.Errorf("expected Type=int, got %q", p.Type)
	}
	if p.Default != 10 {
		t.Errorf("expected Default=10, got %v", p.Default)
	}
	if p.Description != "HPA upper bound" {
		t.Errorf("unexpected description: %q", p.Description)
	}
	if p.Value != nil {
		t.Errorf("expected nil Value, got %v", p.Value)
	}
}

func TestParamDef_AnnotatedWithValue(t *testing.T) {
	input := `
image:
  type: string
  value: nginx
  description: "Container image"
`
	var params map[string]v1alpha1.ParamDef
	if err := yaml.Unmarshal([]byte(input), &params); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	p := params["image"]
	if p.Value != "nginx" {
		t.Errorf("expected Value=nginx, got %v", p.Value)
	}
	if p.Type != "string" {
		t.Errorf("expected Type=string, got %q", p.Type)
	}
}

func TestParamDef_ResolvedValue_UsesValue(t *testing.T) {
	p := v1alpha1.ParamDef{Value: "nginx", Default: "alpine"}
	v, ok := p.ResolvedValue()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != "nginx" {
		t.Errorf("expected nginx, got %v", v)
	}
}

func TestParamDef_ResolvedValue_FallsBackToDefault(t *testing.T) {
	p := v1alpha1.ParamDef{Default: 10}
	v, ok := p.ResolvedValue()
	if !ok {
		t.Fatal("expected ok=true")
	}
	if v != 10 {
		t.Errorf("expected 10, got %v", v)
	}
}

func TestParamDef_ResolvedValue_NeitherSet(t *testing.T) {
	p := v1alpha1.ParamDef{}
	_, ok := p.ResolvedValue()
	if ok {
		t.Error("expected ok=false for unset param")
	}
}

func TestAbstractParams_FullUnmarshal(t *testing.T) {
	input := `
apiVersion: abstract.dev/v1alpha1
kind: AbstractParams
metadata:
  name: my-app
  namespace: production
params:
  image: nginx
  replicas: 3
  expose: true
  max-replicas:
    type: int
    default: 10
`
	var ap v1alpha1.AbstractParams
	if err := yaml.Unmarshal([]byte(input), &ap); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ap.Kind != "AbstractParams" {
		t.Errorf("Kind: got %q", ap.Kind)
	}
	if ap.Metadata.Name != "my-app" {
		t.Errorf("Name: got %q", ap.Metadata.Name)
	}
	if ap.Metadata.Namespace != "production" {
		t.Errorf("Namespace: got %q", ap.Metadata.Namespace)
	}
	if ap.Params["image"].Value != "nginx" {
		t.Errorf("image param: got %v", ap.Params["image"].Value)
	}
	if ap.Params["replicas"].Value != 3 {
		t.Errorf("replicas param: got %v", ap.Params["replicas"].Value)
	}
	if ap.Params["max-replicas"].Default != 10 {
		t.Errorf("max-replicas default: got %v", ap.Params["max-replicas"].Default)
	}
}
