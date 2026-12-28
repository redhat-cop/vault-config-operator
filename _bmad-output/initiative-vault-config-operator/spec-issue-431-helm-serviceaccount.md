---
title: Remove the unused Helm ServiceAccount from vault-config-operator
source: https://github.com/redhat-cop/vault-config-operator/issues/431
references:
  - _bmad-output/project-context.md
  - _bmad-output/initiative-vault-config-operator/initiative-vault-config-operator.md
---

# Remove the unused Helm ServiceAccount from vault-config-operator

## Intent & Invariants

The generated Helm chart currently ships two operator ServiceAccounts. The Deployment and RBAC bindings use `vault-config-operator-controller-manager`. The extra `controller-manager` account is leftover from the Tilt overlay. This change leaves one operator ServiceAccount in the chart and keeps the current bound name so existing Helm releases keep working.

INV-1: The generated Helm chart shall contain exactly one operator ServiceAccount, named `vault-config-operator-controller-manager`.

INV-2: The Helm Deployment and the operator RoleBinding and ClusterRoleBindings shall keep `vault-config-operator-controller-manager` as the operator ServiceAccount.

INV-3: The Tilt overlay in `config/local-development/tilt` shall keep a `controller-manager` ServiceAccount for local non-Helm deploys.

INV-4: Rendered Helm manifests from the current HEAD chart and the fixed chart shall differ only by the absence of the unused `controller-manager` ServiceAccount.

Out of scope:
- Making the operator ServiceAccount name configurable in `values.yaml`
- Renaming the Helm ServiceAccount back to `controller-manager`
- Changing OLM or kustomize install ServiceAccount names

Must not change:
- Default Helm Deployment `serviceAccountName`
- Operator RBAC subject names
- Prometheus `prometheus-k8s` RoleBinding subject
- Chart values, image, monitoring, or certificate behavior

## Requirements

REQ-01: WHEN `make helmchart` generates the chart, THEN the chart shall include a ServiceAccount named `vault-config-operator-controller-manager`.

REQ-02: WHEN the generated chart is rendered with `helm template`, THEN the release shall contain no ServiceAccount named `controller-manager`.

REQ-03: WHEN the generated chart is rendered, THEN the manager Deployment `spec.template.spec.serviceAccountName` shall be `vault-config-operator-controller-manager`.

REQ-04: WHEN the generated chart is rendered, THEN the manager ClusterRoleBinding, metrics-auth ClusterRoleBinding, and leader-election RoleBinding shall bind ServiceAccount `vault-config-operator-controller-manager` in the release namespace.

REQ-05: WHEN the pre-fix and post-fix charts are rendered with the same release name, namespace, and values, THEN the manifests shall differ only by the removed `controller-manager` ServiceAccount document.

REQ-06: WHEN `make helmchart-unittest` runs, THEN the Helm unit tests shall pass, including a check that the chart emits only the bound operator ServiceAccount.

REQ-07: WHEN `make helmchart-test` installs the generated chart, THEN the operator pod shall become ready.

| Check | Expected |
| --- | --- |
| Rendered operator ServiceAccounts | `vault-config-operator-controller-manager` only |
| Deployment `serviceAccountName` | `vault-config-operator-controller-manager` |
| Operator RBAC subjects | `vault-config-operator-controller-manager` |
| Manifest diff vs current HEAD | only the unused `controller-manager` ServiceAccount is gone |

## Verification

Reproduce the current defect on HEAD before the fix: `make helmchart` and `helm template` currently emit both `controller-manager` and `vault-config-operator-controller-manager`. The Deployment and operator bindings already use the prefixed name.

Prove REQ-01, REQ-02, REQ-03, and REQ-04 from the public Helm seam: regenerate the chart with `make helmchart`, render it with `helm template`, and inspect ServiceAccount, Deployment, and binding documents.

Prove REQ-05 by saving the current HEAD `helm template` output, applying the fix, regenerating, rendering again with the same release name and namespace, and diffing the two manifests. The diff shall remove only the unused ServiceAccount document.

Prove REQ-06 with `make helmchart-unittest`. Existing suites live in `config/helmchart/tests/` (`pod_labels_test.yaml`, `certificate_test.yaml`, `image_test.yaml`). Add a ServiceAccount suite that asserts the rendered chart has the bound operator ServiceAccount and does not emit `controller-manager`.

Prove REQ-07 with `make helmchart-test`, which installs the generated chart on the Helm Kind cluster and waits for the operator pod to become ready.

Also run `make test` so unrelated unit tests stay green.
