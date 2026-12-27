---
title: "Remove the unused Helm ServiceAccount from vault-config-operator"
ticket: ""
source: "_bmad-output/initiative-vault-config-operator/spec-issue-431-helm-serviceaccount.md"
status: built
interactive: true
review: "medium"
baseline_revision: "85a0d4d08c08a24e1d23e2cfa72dd1693cc32ca6"
---

# Result

`make helmchart` now removes the leftover `controller-manager` ServiceAccount from the generated chart. The chart keeps `vault-config-operator-controller-manager`, which the Deployment and operator RBAC already use. The Tilt overlay still emits `controller-manager`.

Ruling: Remove the leftover ServiceAccount file in `make helmchart` after kustomize, matching the existing generated-Deployment removal - a kustomize `$patch: delete` of that ServiceAccount also rewrote the bound ServiceAccount and RBAC subjects - if this ruling is wrong, `kustomize build ./config/helmchart` still emits the leftover file unless callers use `make helmchart`.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
| --- | --- | --- | --- |
| INV-1 | `Makefile:595` | `make helmchart`; `helm template ... --include-crds` | Chart ServiceAccount is only `vault-config-operator-controller-manager` |
| INV-2 | `config/helmchart/templates/manager.yaml:28` | `helm template ... --include-crds` | Deployment and operator bindings use `vault-config-operator-controller-manager` |
| INV-3 | `config/local-development/tilt/service-account.yaml:4` | `kustomize build ./config/local-development/tilt` | Tilt still emits `controller-manager` and `vault-config-operator-controller-manager` |
| INV-4 | `Makefile:595` | `diff` of pre-fix and post-fix `helm template --include-crds` | Only the leftover `controller-manager` ServiceAccount document is gone |
| REQ-01 | `Makefile:595` | `make helmchart` | Generated chart contains `v1_serviceaccount_vault-config-operator-controller-manager.yaml` |
| REQ-02 | `Makefile:595` | `helm template ... --include-crds` | Rendered release has no ServiceAccount named `controller-manager` |
| REQ-03 | `config/helmchart/templates/manager.yaml:28` | `helm template ... --include-crds` | `spec.template.spec.serviceAccountName` is `vault-config-operator-controller-manager` |
| REQ-04 | generated operator bindings | `helm template ... --include-crds` | Manager, metrics-auth, and leader-election bindings use `vault-config-operator-controller-manager` |
| REQ-05 | `Makefile:595` | pre-fix vs post-fix manifest diff | Manifests differ only by the removed leftover ServiceAccount |
| REQ-06 | `config/helmchart/tests/serviceaccount_test.yaml:1` | `make helmchart-unittest` | 15 tests passed, including the ServiceAccount suite |
| REQ-07 | generated chart install | `make helmchart-test` | Operator pod ready; live namespace has `vault-config-operator-controller-manager` and no leftover `controller-manager` |
| make test | n/a | `make test` | PASS |

## Review

Level: medium. Independent two-pass reviewer. Verdict: zero findings. Coverage included `Makefile`, the new ServiceAccount suite, the spec, Helm/Tilt callers, and generated chart bindings. No rejected findings.
