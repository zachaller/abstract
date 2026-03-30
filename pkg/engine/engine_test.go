package engine_test

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zachaller/abstract/pkg/engine"
)

func testdataDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata")
}

func TestRender_DeploymentAndService(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{
		filepath.Join(testdataDir(), "deployment.yaml"),
		filepath.Join(testdataDir(), "service.yaml"),
	}

	nodes, err := engine.Render(paramsFile, resourceFiles, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 resources (Deployment + Service), got %d", len(nodes))
	}
}

func TestRender_ServiceExcludedWhenExposeFalse(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{
		filepath.Join(testdataDir(), "deployment.yaml"),
		filepath.Join(testdataDir(), "service.yaml"),
	}

	nodes, err := engine.Render(paramsFile, resourceFiles, map[string]string{"expose": "false"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("expected 1 resource (Deployment only) when expose=false, got %d", len(nodes))
	}
}

func TestRender_ReplicasIsInt(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{filepath.Join(testdataDir(), "deployment.yaml")}

	nodes, err := engine.Render(paramsFile, resourceFiles, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	result, err := engine.RenderToString(nodes)
	if err != nil {
		t.Fatalf("RenderToString: %v", err)
	}
	if !strings.Contains(result, "replicas: 3") {
		t.Errorf("expected int replicas: 3, got:\n%s", result)
	}
	if strings.Contains(result, `"3"`) {
		t.Errorf("replicas should not be quoted, got:\n%s", result)
	}
}

func TestRender_ImageInterpolation(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{filepath.Join(testdataDir(), "deployment.yaml")}

	nodes, err := engine.Render(paramsFile, resourceFiles, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	result, err := engine.RenderToString(nodes)
	if err != nil {
		t.Fatalf("RenderToString: %v", err)
	}
	if !strings.Contains(result, "nginx:1.21") {
		t.Errorf("expected image=nginx:1.21, got:\n%s", result)
	}
}

func TestRender_DebugEnvAbsentByDefault(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{filepath.Join(testdataDir(), "deployment.yaml")}

	// debug=false in params.yaml
	nodes, err := engine.Render(paramsFile, resourceFiles, nil)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	result, err := engine.RenderToString(nodes)
	if err != nil {
		t.Fatalf("RenderToString: %v", err)
	}
	if strings.Contains(result, "DEBUG") {
		t.Errorf("DEBUG env should be absent when debug=false, got:\n%s", result)
	}
}

func TestRender_DebugEnvPresentWhenOverridden(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{filepath.Join(testdataDir(), "deployment.yaml")}

	nodes, err := engine.Render(paramsFile, resourceFiles, map[string]string{"debug": "true"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	result, err := engine.RenderToString(nodes)
	if err != nil {
		t.Fatalf("RenderToString: %v", err)
	}
	if !strings.Contains(result, "DEBUG") {
		t.Errorf("DEBUG env should be present when debug=true, got:\n%s", result)
	}
}

func TestRender_CLIOverrideChangesReplicas(t *testing.T) {
	paramsFile := filepath.Join(testdataDir(), "params.yaml")
	resourceFiles := []string{filepath.Join(testdataDir(), "deployment.yaml")}

	nodes, err := engine.Render(paramsFile, resourceFiles, map[string]string{"replicas": "7"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	result, err := engine.RenderToString(nodes)
	if err != nil {
		t.Fatalf("RenderToString: %v", err)
	}
	if !strings.Contains(result, "replicas: 7") {
		t.Errorf("expected overridden replicas=7, got:\n%s", result)
	}
}
