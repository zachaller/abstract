package engine_test

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/zachaller/abstract/pkg/engine"
)

func parseNode(t *testing.T, input string) *yaml.Node {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(input), &doc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	return &doc
}

func renderNode(t *testing.T, node *yaml.Node) string {
	t.Helper()
	b, err := yaml.Marshal(node)
	if err != nil {
		t.Fatalf("yaml.Marshal: %v", err)
	}
	return string(b)
}

func TestResolveScalars_IntTypePreserved(t *testing.T) {
	node := parseNode(t, "replicas: $replicas")
	params := map[string]interface{}{"replicas": 3}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	// Should be "replicas: 3" not "replicas: \"3\""
	if !strings.Contains(out, "replicas: 3") {
		t.Errorf("expected int output, got: %s", out)
	}
	if strings.Contains(out, `"3"`) || strings.Contains(out, "'3'") {
		t.Errorf("replicas should not be quoted, got: %s", out)
	}
}

func TestResolveScalars_BoolTypePreserved(t *testing.T) {
	node := parseNode(t, "expose: $expose")
	params := map[string]interface{}{"expose": true}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "expose: true") {
		t.Errorf("expected bool output, got: %s", out)
	}
}

func TestResolveScalars_StringValue(t *testing.T) {
	node := parseNode(t, "image: $image")
	params := map[string]interface{}{"image": "nginx"}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "image: nginx") {
		t.Errorf("expected string output, got: %s", out)
	}
}

func TestResolveScalars_StringInterpolation(t *testing.T) {
	node := parseNode(t, "image: $image:$tag")
	params := map[string]interface{}{"image": "nginx", "tag": "1.21"}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "nginx:1.21") {
		t.Errorf("expected interpolated string, got: %s", out)
	}
}

func TestResolveScalars_DotAccess(t *testing.T) {
	node := parseNode(t, "name: $vol.name")
	params := map[string]interface{}{
		"vol": map[string]interface{}{"name": "config-vol"},
	}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "config-vol") {
		t.Errorf("expected dot-access resolution, got: %s", out)
	}
}

func TestResolveScalars_UnknownParamLeftAsIs(t *testing.T) {
	node := parseNode(t, "name: $unknown")
	params := map[string]interface{}{}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "$unknown") {
		t.Errorf("unknown param should be left as-is, got: %s", out)
	}
}

func TestResolveScalars_NoRefUnchanged(t *testing.T) {
	node := parseNode(t, "name: my-app")
	params := map[string]interface{}{"image": "nginx"}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "name: my-app") {
		t.Errorf("plain value should be unchanged, got: %s", out)
	}
}

func TestResolveScalars_HyphenatedParamName(t *testing.T) {
	node := parseNode(t, "maxReplicas: $max-replicas")
	params := map[string]interface{}{"max-replicas": 10}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "maxReplicas: 10") {
		t.Errorf("hyphenated param should resolve, got: %s", out)
	}
}

func TestResolveScalars_NestedMapping(t *testing.T) {
	input := `
spec:
  replicas: $replicas
  selector:
    matchLabels:
      app: my-app
`
	node := parseNode(t, input)
	params := map[string]interface{}{"replicas": 5}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "replicas: 5") {
		t.Errorf("nested mapping resolution failed, got: %s", out)
	}
}

func TestResolveScalars_InSequence(t *testing.T) {
	input := `
ports:
  - containerPort: $port
`
	node := parseNode(t, input)
	params := map[string]interface{}{"port": 8080}

	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "containerPort: 8080") {
		t.Errorf("sequence resolution failed, got: %s", out)
	}
}
