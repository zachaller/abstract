# Abstract Examples

Each subdirectory is a self-contained example. Run any with:

```bash
abstract render ./examples/<name>/
abstract render ./examples/<name>/ --set key=value
```

| Example | Features demonstrated |
|---------|----------------------|
| `my-app/` | Basic `$param`, `$image:$tag` interpolation, `$if`, `$loop`, `$when` |
| `my-cron/` | CronJob with scalar params |
| `basic/` | Minimal — just `$param` scalar substitution |
| `string-ops/` | String interpolation, dot-path access (`$vol.name`) |
| `conditionals/` | `$if` truthy/falsy, `$when`, nested conditionals |
| `expressions/` | `$gt`, `$lt`, `$eq`, `$and`, `$or`, `$not` |
| `loops/` | `$loop`+`$as` for env vars, volume mounts, ports |
| `annotated-params/` | Typed params with `default`, `description`, `type` |
| `web-full/` | Full production stack: Deployment, Service, Ingress, HPA, PDB, NetworkPolicy |
| `rbac/` | ServiceAccount, Role, RoleBinding with `$if`/`$when` |
| `statefulset/` | StatefulSet with PVC templates using `$loop` |
| `multi-container/` | Sidecar injection via `$if`, init containers via `$loop` |
| `configmap/` | ConfigMap data entries generated with `$loop` |
| `ingress/` | Ingress with conditional TLS, multiple hosts via `$loop` |
