package loader_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/zachaller/abstract/pkg/loader"
)

func testdata(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "engine", "testdata", name)
}

func TestLoadAbstractParams_Simple(t *testing.T) {
	ap, err := loader.LoadAbstractParams(testdata("params.yaml"))
	if err != nil {
		t.Fatalf("LoadAbstractParams: %v", err)
	}
	if ap.Kind != "AbstractParams" {
		t.Errorf("Kind: got %q, want AbstractParams", ap.Kind)
	}
	if ap.Metadata.Name != "test-app" {
		t.Errorf("Name: got %q, want test-app", ap.Metadata.Name)
	}
	if ap.Params["image"].Value != "nginx" {
		t.Errorf("image: got %v", ap.Params["image"].Value)
	}
	if ap.Params["replicas"].Value != 3 {
		t.Errorf("replicas: got %v", ap.Params["replicas"].Value)
	}
	if ap.Params["expose"].Value != true {
		t.Errorf("expose: got %v", ap.Params["expose"].Value)
	}
	// Annotated param
	mr := ap.Params["max-replicas"]
	if mr.Default != 10 {
		t.Errorf("max-replicas default: got %v", mr.Default)
	}
}

func TestLoadAbstractParams_FileNotFound(t *testing.T) {
	_, err := loader.LoadAbstractParams("/nonexistent/path.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoadResourceNode_ReturnsNode(t *testing.T) {
	node, err := loader.LoadResourceNode(testdata("deployment.yaml"))
	if err != nil {
		t.Fatalf("LoadResourceNode: %v", err)
	}
	if node == nil {
		t.Fatal("expected non-nil node")
	}
}

func TestLoadResourceNode_FileNotFound(t *testing.T) {
	_, err := loader.LoadResourceNode("/nonexistent/path.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestDiscoverFiles_FindsParamsAndResources(t *testing.T) {
	dir := testdata("")
	paramsFile, resourceFiles, err := loader.DiscoverFiles(dir)
	if err != nil {
		t.Fatalf("DiscoverFiles: %v", err)
	}
	if paramsFile == "" {
		t.Error("expected params file to be discovered")
	}
	if len(resourceFiles) == 0 {
		t.Error("expected at least one resource file")
	}
	// params.yaml should not appear in resource files
	for _, f := range resourceFiles {
		if filepath.Base(f) == "params.yaml" {
			t.Error("params.yaml should not appear in resource files")
		}
	}
}
