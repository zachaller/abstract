package engine_test

import (
	"strings"
	"testing"

	"github.com/zachaller/abstract/pkg/engine"
)

func TestWhen_TruthyIncludesResource(t *testing.T) {
	input := `
$when: $expose
apiVersion: v1
kind: Service
metadata:
  name: my-app
`
	node := parseNode(t, input)
	params := map[string]interface{}{"expose": true}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if !include {
		t.Error("expected include=true when expose=true")
	}

	// $when key should be stripped from the document
	out := renderNode(t, node)
	if strings.Contains(out, "$when") {
		t.Errorf("$when should be stripped from output, got: %s", out)
	}
	if !strings.Contains(out, "kind: Service") {
		t.Errorf("resource content should be preserved, got: %s", out)
	}
}

func TestWhen_FalsyExcludesResource(t *testing.T) {
	input := `
$when: $expose
apiVersion: v1
kind: Service
metadata:
  name: my-app
`
	node := parseNode(t, input)
	params := map[string]interface{}{"expose": false}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if include {
		t.Error("expected include=false when expose=false")
	}
}

func TestWhen_Absent_AlwaysIncluded(t *testing.T) {
	input := `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
`
	node := parseNode(t, input)
	params := map[string]interface{}{}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if !include {
		t.Error("expected include=true when $when is absent")
	}
}

func TestWhen_WithExpression(t *testing.T) {
	input := `
$when:
  $gt: [$max-replicas, 1]
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
`
	node := parseNode(t, input)
	params := map[string]interface{}{"max-replicas": 10}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if !include {
		t.Error("expected include=true when max-replicas=10 > 1")
	}

	out := renderNode(t, node)
	if strings.Contains(out, "$when") {
		t.Errorf("$when should be stripped, got: %s", out)
	}
	if !strings.Contains(out, "HorizontalPodAutoscaler") {
		t.Errorf("HPA kind should be present, got: %s", out)
	}
}

func TestWhen_WithExpressionFalsy(t *testing.T) {
	input := `
$when:
  $gt: [$max-replicas, 1]
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
`
	node := parseNode(t, input)
	params := map[string]interface{}{"max-replicas": 1}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if include {
		t.Error("expected include=false when max-replicas=1 (not > 1)")
	}
}

func TestWhen_StringFalsy(t *testing.T) {
	// $when with a string value "false"
	input := `
$when: $expose
apiVersion: v1
kind: Service
`
	node := parseNode(t, input)
	params := map[string]interface{}{"expose": false}

	include, err := engine.EvaluateTopLevelWhen(node, params)
	if err != nil {
		t.Fatalf("EvaluateTopLevelWhen: %v", err)
	}
	if include {
		t.Error("expected include=false for bool false")
	}
}
