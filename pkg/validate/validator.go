package validate

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zachaller/abstract/pkg/api/v1alpha1"
)

// Validate resolves all param values (applying CLI overrides) and checks that
// every required param (no value and no default) has been provided.
//
// CLI overrides are coerced to match the type of the original param value when
// possible (e.g., "--set replicas=5" becomes int 5 when replicas is originally
// an int). This ensures type-correct YAML output.
//
// Returns the fully resolved params map ready for the render engine.
func Validate(ap *v1alpha1.AbstractParams, overrides map[string]string) (map[string]interface{}, error) {
	resolved := make(map[string]interface{}, len(ap.Params))

	// Resolve base values (Value ?? Default).
	for name, def := range ap.Params {
		v, ok := def.ResolvedValue()
		if ok {
			resolved[name] = v
		}
		// If not ok, the param is required — we check below after overrides.
	}

	// Apply CLI overrides, coercing string values to match the original param type.
	for k, v := range overrides {
		if existing, ok := resolved[k]; ok {
			resolved[k] = coerceString(v, existing)
		} else {
			// New param from CLI (not in params file); store as string.
			resolved[k] = v
		}
	}

	// Check for missing required params.
	var missing []string
	for name := range ap.Params {
		if _, provided := resolved[name]; !provided {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("required params not provided: %s", strings.Join(missing, ", "))
	}

	return resolved, nil
}

// coerceString attempts to convert a CLI override string to the same type as
// the existing param value. Falls back to the raw string if conversion fails.
func coerceString(s string, example interface{}) interface{} {
	switch example.(type) {
	case int:
		if n, err := strconv.Atoi(s); err == nil {
			return n
		}
	case int64:
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
	case float64:
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f
		}
	case bool:
		switch strings.ToLower(s) {
		case "true", "1", "yes":
			return true
		case "false", "0", "no":
			return false
		}
	}
	return s
}
