# Abstract

A YAML-native Kubernetes templating tool. Express developer intent directly in standard Kubernetes resource files — no new resource kinds, no `{{ }}` syntax, no whitespace wrestling.

## The Problem with Helm

Helm is the de-facto Kubernetes package manager, but its templating layer gets in the way:

- **Go template syntax breaks YAML** — `{{ }}` blocks destroy readability, confuse editors, and make indentation a constant battle
- **Intent is buried in mechanics** — what a developer *wants* gets lost in layers of template helpers and values wiring
- **Type safety is an afterthought** — `values.yaml` is a flat file with no required-field enforcement or type checking
- **Hard to read, hard to review** — a Helm template is not a Kubernetes file anymore; it's Go code that happens to produce YAML

## The Approach

Abstract lets you write **regular Kubernetes YAML files** with lightweight `$`-prefixed directives inline. A separate `params.yaml` (using the `AbstractParams` KRM kind) defines your parameters and their values. The `abstract` CLI resolves everything into clean, standard Kubernetes manifests.

The entire expression system is **YAML-native** — directives are YAML keys and values, not a separate language embedded as strings.

## Quick Example

```
my-app/
  params.yaml       ← define parameter values here
  deployment.yaml   ← standard Deployment + $param references
  service.yaml      ← standard Service + $when conditional
  hpa.yaml          ← HPA with expression-based $when
```

**`params.yaml`**
```yaml
apiVersion: abstract.dev/v1alpha1
kind: AbstractParams
metadata:
  name: my-app

params:
  image: nginx
  tag: "1.21"
  replicas: 3
  port: 8080
  expose: true
  max-replicas:
    type: int
    default: 10
    description: "HPA upper bound"
```

**`deployment.yaml`**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
spec:
  replicas: $replicas
  template:
    spec:
      containers:
        - name: main
          image: $image:$tag
          ports:
            - containerPort: $port
```

**`service.yaml`** — whole resource is conditional
```yaml
$when: $expose

apiVersion: v1
kind: Service
metadata:
  name: my-app
spec:
  selector:
    app: my-app
  ports:
    - port: 80
      targetPort: $port
```

**Render:**
```bash
abstract render ./my-app/
```

Outputs clean Kubernetes YAML — no directives, no abstract metadata, ready to `kubectl apply`.

## Directive Reference

### Value References (in scalar fields)

| Syntax | Purpose |
|--------|---------|
| `$name` | Substitute param value (type preserved — int stays int, bool stays bool) |
| `$name:$other` | String interpolation with multiple references |
| `$name.field` | Access a field on a map-type param |

### Sibling-Key Directives (control flow, alongside standard k8s fields)

| Key | Purpose |
|-----|---------|
| `$when: expr` | Top-level: include or exclude the entire resource |
| `$if: expr` | Field-level: include following sibling fields only if truthy |
| `$loop: $param` | Repeat following sibling fields for each item in a list param |
| `$as: name` | Bind the loop iteration variable (used with `$loop`) |

### Expression Directives (used as values inside `$when`/`$if`)

| Directive | Result |
|-----------|--------|
| `$gt: [a, b]` | `a > b` |
| `$lt: [a, b]` | `a < b` |
| `$eq: [a, b]` | `a == b` |
| `$and: [...]` | all operands truthy |
| `$or: [...]` | any operand truthy |
| `$not: expr` | negation |

## CLI

```bash
# Render a directory (auto-discovers params.yaml + resource files)
abstract render ./my-app/

# Render specific files
abstract render -p params.yaml deployment.yaml service.yaml

# Override a param at render time
abstract render ./my-app/ --set replicas=5 --set tag=2.0

# Write rendered output to a directory instead of stdout
abstract render ./my-app/ -o ./rendered/

# Validate that all required params are provided
abstract validate ./my-app/
```

## Param Definition

Params support two forms in `params.yaml`:

```yaml
params:
  # Simple: YAML value is the value, type is inferred
  image: nginx          # string
  replicas: 3           # int
  expose: true          # bool

  # Annotated: explicit type, default, description
  max-replicas:
    type: int
    default: 10
    description: "Upper bound for HPA scaling"

  # Required param (annotated with no default — must be set or overridden via --set)
  db-password:
    type: string
    description: "Database password (required)"
```

## Design Goals

1. **Stay in YAML** — templates remain syntactically valid YAML; no embedded language to learn
2. **No new resource kinds for resources** — your Deployment is still a Deployment; Abstract only adds a `params.yaml` alongside it
3. **Types flow through** — `$replicas` where `replicas: 3` renders as the integer `3`, not the string `"3"`
4. **Readable intent** — a template file should be readable as a near-complete picture of the resource it produces
5. **Composable** — params can be overridden at CLI time, making the same template usable across environments

## Comparison with Helm

| | Helm | Abstract |
|--|------|---------|
| Template syntax | Go templates `{{ }}` | YAML-native `$param` references |
| Conditionals | `{{- if .Values.expose }}` | `$when: $expose` as a sibling key |
| Loops | `{{- range .Values.volumes }}` | `$loop: $volumes` as a sibling key |
| Type safety | None (everything is strings) | Types preserved from YAML scalar types |
| Resource files | Not valid YAML (before rendering) | Valid YAML throughout |
| Learning curve | Go template language | Plain YAML conventions |

## Status

Early development. The core rendering engine, param resolution, and conditional logic are being built.
