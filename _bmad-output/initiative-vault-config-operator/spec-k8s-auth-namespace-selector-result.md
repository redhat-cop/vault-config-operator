---
title: "Pass KubernetesAuthEngineRole namespace selectors through to Vault"
ticket: ""
source: "_bmad-output/initiative-vault-config-operator/spec-k8s-auth-namespace-selector.md"
status: built
interactive: true
review: "medium"
baseline_revision: "38275f7672f6c84120eac5ef740b93d46496fabc"
---

# Result

`KubernetesAuthEngineRole` now writes `spec.targetNamespaces.targetNamespaceSelector` as JSON to Vault `bound_service_account_namespace_selector`. The operator no longer lists or watches Namespaces for this role.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
| --- | --- | --- | --- |
| INV-1 | `config/vap/vco-validate-kubernetesauthenginerole.yaml:15-18`; CR API unchanged | `make test` (`VAP CRD-Specific: KubernetesAuthEngineRole`) | PASS: exactly one of selector or static list |
| INV-2 | `api/v1alpha1/kubernetesauthenginerole_types.go:73-87` | `TestKubernetesAuthEngineRoleGetPayloadMatchLabelsSelector`, `TestKubernetesAuthEngineRoleGetPayloadStaticNamespaces` | PASS: payload built from CR fields only |
| INV-3 | `internal/controller/kubernetesauthenginerole_controller.go:16-18` | inspect controller setup | PASS: generic controller, no Namespace watch |
| INV-4 | `api/v1alpha1/kubernetesauthenginerole_types.go:83-85` | `TestKubernetesAuthEngineRoleGetPayloadStaticNamespaces`; `make integration` static role read | PASS: static names written, selector empty |
| INV-5 | `api/v1alpha1/kubernetessecretenginerole_types.go` unchanged | `git diff` | PASS: secret-engine role files untouched |
| REQ-01 | `api/v1alpha1/kubernetesauthenginerole_types.go:75-82` | `TestKubernetesAuthEngineRoleGetPayloadMatchLabelsSelector` | PASS: selector JSON `{"matchLabels":{"env":"prod"}}` |
| REQ-02 | `api/v1alpha1/kubernetesauthenginerole_types.go:76` | `TestKubernetesAuthEngineRoleGetPayloadMatchLabelsSelector` | PASS: namespaces `[]` |
| REQ-03 | `api/v1alpha1/kubernetesauthenginerole_types.go:83-85` | `TestKubernetesAuthEngineRoleGetPayloadStaticNamespaces` | PASS: names written, selector `""` |
| REQ-04 | `GetPayload` no longer lists namespaces; no `__no_namespace__` | `TestKubernetesAuthEngineRoleGetPayloadSelectorDoesNotWritePlaceholder` | PASS |
| REQ-05 | `internal/controller/kubernetesauthenginerole_controller.go:16-18` | inspect controller | PASS: no Namespace watch |
| REQ-06 | `config/vap/vco-validate-kubernetesauthenginerole.yaml:19-23` | `vap_test.go` create/update matchExpressions cases | PASS: admission rejects |
| REQ-07 | same VAP; empty/`matchLabels` allowed | `vap_test.go` empty selector and matchLabels cases | PASS: admission accepts |
| REQ-08 | `api/v1alpha1/kubernetesauthenginerole_test.go:139-228` | independent expected maps in GetPayload tests | PASS |
| REQ-09 | `internal/controller/kubernetesauthengine_controller_test.go:185-200` | `make integration` | PASS: Vault stores selector and empty namespace list |
| REQ-10 | `docs/auth-engines/kubernetes.md:177`; template, example, sample, `docs/admission-control.md` | inspect listed docs | PASS: Vault 1.16+, matchExpressions rejected, token reviewer JWT + Namespace get documented |
| `make test` | repository unit/envtest suite | `make test` | PASS |
| `make lint` | golangci-lint | `make lint` | PASS, 0 issues |
| `make integration` | Kind/Vault suite | `make integration` | PASS: 147 Passed, 0 Failed |

## Review

- Level: medium
- Reviewer target: default host subagents (no `review_model` configured)
- Verdict: one confirmed integration defect, fixed; leftover operator Namespace RBAC rejected as a separate cleanup
- Coverage: four reviewers covered production Go, tests, admission/docs, and cross-file contracts. Checked lists matched assignments.
- Confirmed and fixed: selector-based login fixtures failed because Vault could not GET Namespaces (`403` on `auth/kubernetes/login`). Login fixtures now use static `test-vault-config-operator` lists. The dedicated selector role-write fixture stays selector-based.
- Rejected: leftover `namespaces` get/list/watch RBAC on `KubernetesAuthEngineConfig` — unused after this change, but removing operator ClusterRole rules is outside this spec.

## Rulings

- Ruling: Convert integration login fixtures from namespace selectors to static namespace lists - selector login now needs Vault Namespace get, and this spec leaves granting that RBAC out of scope - cost if wrong: suite no longer logs in through selector-based roles.
