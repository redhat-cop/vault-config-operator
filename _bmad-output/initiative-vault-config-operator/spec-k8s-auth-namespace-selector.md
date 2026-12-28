---
title: Pass KubernetesAuthEngineRole namespace selectors through to Vault
source: GitHub issue 178 follow-up; conversation 2026-12-28
references:
  - _bmad-output/project-context.md
  - _bmad-output/initiative-vault-config-operator/initiative-vault-config-operator.md
  - docs/auth-engines/kubernetes.md
  - https://developer.hashicorp.com/vault/api-docs/auth/kubernetes#create-role
---

# Pass KubernetesAuthEngineRole namespace selectors through to Vault

## Intent & Invariants

`KubernetesAuthEngineRole` currently resolves `spec.targetNamespaces.targetNamespaceSelector` by listing cluster namespaces and writing a static `bound_service_account_namespaces` list. Vault 1.16+ can evaluate `bound_service_account_namespace_selector` at login. This change writes that Vault field, stops local namespace discovery, and rejects `matchExpressions` because Vault does not support them.

INV-1: The `KubernetesAuthEngineRole` CR API shall keep `spec.targetNamespaces.targetNamespaceSelector` and `spec.targetNamespaces.targetNamespaces` as the only namespace-binding inputs, with exactly one of them set.

INV-2: The operator shall write Vault role namespace bindings from the CR without listing Kubernetes namespaces.

INV-3: The `KubernetesAuthEngineRole` controller shall reconcile role CRs without watching Kubernetes `Namespace` objects.

INV-4: Static `spec.targetNamespaces.targetNamespaces` behavior shall continue to write `bound_service_account_namespaces` and shall leave `bound_service_account_namespace_selector` empty.

INV-5: `KubernetesSecretEngineRole` namespace and selector fields shall stay unchanged.

Out of scope:
- Changing `KubernetesSecretEngineRole` or its unused `targetNamespaces` field
- Granting Vault or token-reviewer RBAC to read Namespaces
- Making `tokenReviewerServiceAccount` required on `KubernetesAuthEngineConfig`
- Supporting Vault versions older than 1.16 for selector-based roles
- Adding a login-path integration test that authenticates with a selected namespace

Must not change:
- Existing CR YAML shape for selector and static-list roles
- Mutual exclusivity of selector versus static list
- Other `KubernetesAuthEngineRole` Vault fields (`bound_service_account_names`, policies, TTLs, audience, alias source, token type)

## Requirements

REQ-01: WHEN a `KubernetesAuthEngineRole` sets `spec.targetNamespaces.targetNamespaceSelector` with `matchLabels` only, THEN the operator shall write that selector as JSON to Vault field `bound_service_account_namespace_selector`.

REQ-02: WHEN a `KubernetesAuthEngineRole` sets `spec.targetNamespaces.targetNamespaceSelector`, THEN the operator shall write `bound_service_account_namespaces` as an empty list so leftover static names cannot remain authorized through Vault's OR semantics.

REQ-03: WHEN a `KubernetesAuthEngineRole` sets `spec.targetNamespaces.targetNamespaces`, THEN the operator shall write those names to `bound_service_account_namespaces` and shall write an empty `bound_service_account_namespace_selector`.

REQ-04: WHEN a selector-based role is reconciled, THEN the operator shall not populate Vault namespaces from a live namespace list and shall not write the `__no_namespace__` placeholder.

REQ-05: WHEN a matching namespace is created, labeled, unlabeled, or deleted, THEN the operator shall leave the Vault role selector unchanged.

REQ-06: WHEN a `KubernetesAuthEngineRole` selector contains any `matchExpressions` entry, THEN admission shall reject the CR.

REQ-07: WHEN a `KubernetesAuthEngineRole` selector is empty (`{}`) or uses only `matchLabels`, THEN admission shall accept the CR.

REQ-08: WHEN selector-based or static-list roles are reconciled against Vault, THEN unit tests shall assert the payload keys and values from independent expected maps.

REQ-09: WHEN the Kubernetes auth integration suite creates a selector-based role, THEN it shall assert that Vault stores the selector and an empty namespace list.

REQ-10: WHEN Kubernetes auth documentation, samples, and examples describe `targetNamespaceSelector`, THEN they shall state that the operator writes Vault `bound_service_account_namespace_selector`, that Vault 1.16+ is required, that `matchExpressions` are rejected, and that Vault needs a token reviewer JWT plus permission to get Namespaces.

| Input | Vault `bound_service_account_namespaces` | Vault `bound_service_account_namespace_selector` | Admission |
| --- | --- | --- | --- |
| `targetNamespaces: [ns-a]` | `[ns-a]` | `""` | accept |
| `targetNamespaceSelector.matchLabels.env=prod` | `[]` | JSON `{"matchLabels":{"env":"prod"}}` | accept |
| `targetNamespaceSelector: {}` | `[]` | JSON `{}` | accept |
| selector with `matchExpressions` | n/a | n/a | reject |
| both selector and static list | n/a | n/a | reject |
| neither selector nor static list | n/a | n/a | reject |

## Verification

Prove REQ-01, REQ-02, REQ-03, REQ-04, and REQ-08 with unit tests in `api/v1alpha1/kubernetesauthenginerole_test.go` against `GetPayload()` / `toMap()`. Replace the current local-resolution tests (`PrepareInternalValues` listing namespaces and `__no_namespace__`) with payload tests that do not need a fake namespace client.

Prove REQ-05 by confirming `internal/controller/kubernetesauthenginerole_controller.go` uses the generic controller setup with no `Namespace` watch.

Prove REQ-06 and REQ-07 with envtest VAP cases in `api/v1alpha1/vap_test.go` next to the existing KubernetesAuthEngineRole mutual-exclusivity tests. The public seam is create/update of a `KubernetesAuthEngineRole`.

Prove REQ-09 with `internal/controller/kubernetesauthengine_controller_test.go` and fixture `test/kubernetesauthengine/test-kube-auth-role-selector.yaml`. The selector assertion shall read `auth/test-k8s-auth/test-kaec-mount/role/test-kaer-role-selector` and check the selector string plus empty `bound_service_account_namespaces`. Integration role-write does not require a login with the selector.

Prove REQ-10 by inspecting `docs/auth-engines/kubernetes.md`, `docs/engine-doc-template.md`, `docs/examples/auth-kubernetes/auth-kubernetes.yaml`, and `docs/admission-control.md`.

Run `make test` and `make lint`. Run `make integration` if the Kind/Vault integration environment is available; otherwise report that the integration suite was not executed.
