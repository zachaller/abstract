package engine_test

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/zachaller/abstract/pkg/engine"
)

func TestIf_TruthyKeepsSiblings(t *testing.T) {
	input := `
name: main
$if: $debug
env:
  - name: DEBUG
    value: "true"
`
	node := parseNode(t, input)
	params := map[string]interface{}{"debug": true}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "env:") {
		t.Errorf("expected env block to be kept when debug=true, got: %s", out)
	}
	if strings.Contains(out, "$if") {
		t.Errorf("$if key should be stripped from output, got: %s", out)
	}
}

func TestIf_FalsyRemovesSiblings(t *testing.T) {
	input := `
name: main
$if: $debug
env:
  - name: DEBUG
    value: "true"
`
	node := parseNode(t, input)
	params := map[string]interface{}{"debug": false}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if strings.Contains(out, "env:") {
		t.Errorf("env block should be removed when debug=false, got: %s", out)
	}
	if strings.Contains(out, "$if") {
		t.Errorf("$if key should not appear in output, got: %s", out)
	}
	// name should still be present
	if !strings.Contains(out, "name: main") {
		t.Errorf("preceding fields should be preserved, got: %s", out)
	}
}

func TestIf_WithExpression(t *testing.T) {
	input := `
name: my-app
$if:
  $gt: [$replicas, 1]
podDisruptionBudget: enabled
`
	node := parseNode(t, input)

	// replicas=3: condition true
	params := map[string]interface{}{"replicas": 3}
	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}
	out := renderNode(t, node)
	if !strings.Contains(out, "podDisruptionBudget") {
		t.Errorf("expected podDisruptionBudget present when replicas=3, got: %s", out)
	}
}

func TestIf_WithExpressionFalsy(t *testing.T) {
	input := `
name: my-app
$if:
  $gt: [$replicas, 1]
podDisruptionBudget: enabled
`
	node := parseNode(t, input)

	// replicas=1: condition false
	params := map[string]interface{}{"replicas": 1}
	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}
	out := renderNode(t, node)
	if strings.Contains(out, "podDisruptionBudget") {
		t.Errorf("expected podDisruptionBudget absent when replicas=1, got: %s", out)
	}
}

func TestLoop_ExpandsList(t *testing.T) {
	input := `
name: main
$loop: $volumes
$as: vol
volumeMounts:
  - name: $vol.name
    mountPath: $vol.path
`
	node := parseNode(t, input)
	params := map[string]interface{}{
		"volumes": []interface{}{
			map[string]interface{}{"name": "config", "path": "/etc/config"},
			map[string]interface{}{"name": "data", "path": "/var/data"},
		},
	}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}
	if err := engine.ResolveScalars(node, params); err != nil {
		t.Fatalf("ResolveScalars: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "config") {
		t.Errorf("expected first volume item, got: %s", out)
	}
	if !strings.Contains(out, "data") {
		t.Errorf("expected second volume item, got: %s", out)
	}
	if !strings.Contains(out, "/etc/config") {
		t.Errorf("expected first volume path, got: %s", out)
	}
	if strings.Contains(out, "$loop") || strings.Contains(out, "$as") {
		t.Errorf("$loop/$as should be stripped from output, got: %s", out)
	}
}

func TestLoop_EmptyListProducesNoOutput(t *testing.T) {
	input := `
name: main
$loop: $volumes
$as: vol
volumeMounts:
  - name: $vol.name
    mountPath: $vol.path
`
	node := parseNode(t, input)
	params := map[string]interface{}{
		"volumes": []interface{}{},
	}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if strings.Contains(out, "volumeMounts") {
		t.Errorf("empty list should produce no volumeMounts, got: %s", out)
	}
}

func TestIf_MultipleDirectives(t *testing.T) {
	input := `
name: main
$if: $debug
env:
  - name: DEBUG
    value: "true"
$if: $expose
ports:
  - containerPort: 80
`
	node := parseNode(t, input)
	params := map[string]interface{}{"debug": false, "expose": true}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if strings.Contains(out, "env:") {
		t.Errorf("env should be absent (debug=false), got: %s", out)
	}
	if !strings.Contains(out, "ports:") {
		t.Errorf("ports should be present (expose=true), got: %s", out)
	}
}

func TestIf_NestedInMapping(t *testing.T) {
	input := `
apiVersion: apps/v1
kind: Deployment
spec:
  replicas: 1
  template:
    spec:
      containers:
        - name: main
          $if: $debug
          env:
            - name: DEBUG
              value: "true"
`
	node := parseNode(t, input)
	params := map[string]interface{}{"debug": true}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "env:") {
		t.Errorf("env should be present in nested context, got: %s", out)
	}
	if strings.Contains(out, "$if") {
		t.Errorf("$if should be stripped, got: %s", out)
	}
}

func TestSequenceItemIf_TruthyKeepsItem(t *testing.T) {
	input := `
containers:
  - name: app
    image: nginx
  - $if: $enable-sidecar
    name: sidecar
    image: envoy
`
	node := parseNode(t, input)
	params := map[string]interface{}{"enable-sidecar": true}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if !strings.Contains(out, "sidecar") {
		t.Errorf("sidecar should be present when enable-sidecar=true, got: %s", out)
	}
	if strings.Contains(out, "$if") {
		t.Errorf("$if should be stripped from output, got: %s", out)
	}
	if !strings.Contains(out, "name: app") {
		t.Errorf("main container should still be present, got: %s", out)
	}
}

func TestSequenceItemIf_FalsyDropsItem(t *testing.T) {
	input := `
containers:
  - name: app
    image: nginx
  - $if: $enable-sidecar
    name: sidecar
    image: envoy
`
	node := parseNode(t, input)
	params := map[string]interface{}{"enable-sidecar": false}

	if err := engine.ProcessSiblingDirectives(node, params); err != nil {
		t.Fatalf("ProcessSiblingDirectives: %v", err)
	}

	out := renderNode(t, node)
	if strings.Contains(out, "sidecar") {
		t.Errorf("sidecar should be absent when enable-sidecar=false, got: %s", out)
	}
	if !strings.Contains(out, "name: app") {
		t.Errorf("main container should still be present, got: %s", out)
	}
}

// TestEvaluateExpr_Gt tests the $gt expression evaluator
func TestEvaluateExpr_Gt(t *testing.T) {
	exprYAML := `$gt: [3, 1]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("3 > 1 should be true, got %v", result)
	}
}

func TestEvaluateExpr_GtFalsy(t *testing.T) {
	exprYAML := `$gt: [1, 3]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != false {
		t.Errorf("1 > 3 should be false, got %v", result)
	}
}

func TestEvaluateExpr_Lt(t *testing.T) {
	exprYAML := `$lt: [1, 3]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("1 < 3 should be true, got %v", result)
	}
}

func TestEvaluateExpr_Eq(t *testing.T) {
	exprYAML := `$eq: [foo, foo]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("foo == foo should be true, got %v", result)
	}
}

func TestEvaluateExpr_And(t *testing.T) {
	exprYAML := `$and: [true, true]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("and(true,true) should be true, got %v", result)
	}
}

func TestEvaluateExpr_AndWithFalse(t *testing.T) {
	exprYAML := `$and: [true, false]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != false {
		t.Errorf("and(true,false) should be false, got %v", result)
	}
}

func TestEvaluateExpr_Or(t *testing.T) {
	exprYAML := `$or: [false, true]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("or(false,true) should be true, got %v", result)
	}
}

func TestEvaluateExpr_Not(t *testing.T) {
	exprYAML := `$not: true`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != false {
		t.Errorf("not(true) should be false, got %v", result)
	}
}

func TestEvaluateExpr_WithParamRef(t *testing.T) {
	exprYAML := `$gt: [$replicas, 1]`
	var node yaml.Node
	if err := yaml.Unmarshal([]byte(exprYAML), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	result, err := engine.EvaluateExpr(node.Content[0], map[string]interface{}{"replicas": 3})
	if err != nil {
		t.Fatalf("EvaluateExpr: %v", err)
	}
	if result != true {
		t.Errorf("$replicas(3) > 1 should be true, got %v", result)
	}
}
