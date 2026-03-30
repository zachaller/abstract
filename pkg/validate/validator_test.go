package validate_test

import (
	"testing"

	"github.com/zachaller/abstract/pkg/api/v1alpha1"
	"github.com/zachaller/abstract/pkg/validate"
)

func makeParams(vals map[string]interface{}) map[string]v1alpha1.ParamDef {
	out := make(map[string]v1alpha1.ParamDef, len(vals))
	for k, v := range vals {
		out[k] = v1alpha1.ParamDef{Value: v}
	}
	return out
}

func TestValidate_AllProvided(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: makeParams(map[string]interface{}{
			"image":    "nginx",
			"replicas": 3,
		}),
	}
	resolved, err := validate.Validate(ap, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved["image"] != "nginx" {
		t.Errorf("image: got %v", resolved["image"])
	}
	if resolved["replicas"] != 3 {
		t.Errorf("replicas: got %v", resolved["replicas"])
	}
}

func TestValidate_DefaultUsedWhenValueAbsent(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: map[string]v1alpha1.ParamDef{
			"tag": {Default: "latest"},
		},
	}
	resolved, err := validate.Validate(ap, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved["tag"] != "latest" {
		t.Errorf("tag: got %v", resolved["tag"])
	}
}

func TestValidate_MissingRequired(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: map[string]v1alpha1.ParamDef{
			"image": {}, // no value, no default → required
		},
	}
	_, err := validate.Validate(ap, nil)
	if err == nil {
		t.Error("expected error for missing required param")
	}
}

func TestValidate_MultipleMissingRequired(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: map[string]v1alpha1.ParamDef{
			"image": {},
			"tag":   {},
		},
	}
	_, err := validate.Validate(ap, nil)
	if err == nil {
		t.Error("expected error for missing required params")
	}
}

func TestValidate_CLIOverrideApplied(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: makeParams(map[string]interface{}{
			"replicas": 1,
		}),
	}
	resolved, err := validate.Validate(ap, map[string]string{"replicas": "5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// CLI override string "5" should be coerced to int 5 since the original param is int.
	if resolved["replicas"] != 5 {
		t.Errorf("replicas override: got %v (%T), want 5 (int)", resolved["replicas"], resolved["replicas"])
	}
}

func TestValidate_CLIOverrideSatisfiesRequired(t *testing.T) {
	ap := &v1alpha1.AbstractParams{
		Params: map[string]v1alpha1.ParamDef{
			"image": {}, // required, but provided via CLI
		},
	}
	resolved, err := validate.Validate(ap, map[string]string{"image": "alpine"})
	if err != nil {
		t.Fatalf("CLI override should satisfy required param: %v", err)
	}
	if resolved["image"] != "alpine" {
		t.Errorf("image: got %v", resolved["image"])
	}
}
