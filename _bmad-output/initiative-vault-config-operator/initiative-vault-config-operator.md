---
type: initiative
title: vault-config-operator delivery
sources:
  - _bmad-output/initiative-vault-config-operator/archive-v6/epics.md
  - _bmad-output/initiative-vault-config-operator/phase1-test-coverage-analysis/phase1-test-coverage-analysis.md
  - _bmad-output/initiative-vault-config-operator/phase2-expansion-analysis/phase2-expansion-analysis.md
companions:
  - _bmad-output/project-context.md
status: in-progress
risk: medium
---

# vault-config-operator delivery

## Description

This initiative holds the vault-config-operator v6 plan: test stabilization, documentation, modernization, dependency upgrades, new Vault engines, system backend CRDs, and the webhook-to-VAP migration.

## Outcome

Operators and contributors get a tested, documented, and current vault-config-operator with declarative Vault API coverage.

## Requirements

- R1 (FR1): Unit tests for `IsEquivalentToDesiredState` on all 46 applicable CRD types, verifying correct declarative state comparison against Vault API responses
- R2 (FR2): Unit tests for `toMap()` on all 46 applicable CRD types, verifying correct CRD field-to-Vault-API-key mapping (camelCase → snake_case)
- R3 (FR3): Integration tests with Update scenarios (change spec field → reconcile → verify Vault state updated) for the 7 types that already have Create/Delete integration tests
- R4 (FR4): Integration tests for Policy and PasswordPolicy types (create, reconcile success, delete with Vault cleanup)
- R5 (FR5): Integration tests for SecretEngineMount and AuthEngineMount types (create, reconcile success, delete with Vault cleanup)
- R6 (FR6): Integration tests for DatabaseSecretEngineConfig and DatabaseSecretEngineRole (create, reconcile success, delete, credential resolution)
- R7 (FR7): Integration tests for KubernetesAuthEngineConfig and KubernetesAuthEngineRole (create, reconcile success, delete)
- R8 (FR8): Integration tests for LDAP auth engine types — LDAPAuthEngineConfig and LDAPAuthEngineGroup
- R9 (FR9): Integration tests for JWT/OIDC auth engine types — JWTOIDCAuthEngineConfig and JWTOIDCAuthEngineRole
- R10 (FR10): Integration tests for RabbitMQ secret engine types — RabbitMQSecretEngineConfig and RabbitMQSecretEngineRole
- R11 (FR11): Integration tests for remaining secret engines — GitHubSecretEngineConfig/Role, AzureSecretEngineConfig/Role, QuaySecretEngineConfig/Role/StaticRole, KubernetesSecretEngineConfig/Role
- R12 (FR12): Integration tests for Identity types — Group, GroupAlias, IdentityOIDCProvider, IdentityOIDCScope, IdentityOIDCClient, IdentityOIDCAssignment, IdentityTokenConfig, IdentityTokenKey, IdentityTokenRole
- R13 (FR13): Integration tests for Audit types — Audit and AuditRequestHeader
- R14 (FR14): Webhook validation tests covering the immutable `spec.path` rule, field validation, and defaulting behavior
- R15 (FR15): Error path integration tests — bad authentication, Vault unreachable, invalid configuration
- R16 (FR16): Unit tests for `PrepareInternalValues` on the 15 types with non-trivial credential resolution logic
- R17 (FR17): Integration tests for drift detection (`ENABLE_DRIFT_DETECTION=true`) verifying periodic reconciliation corrects Vault drift
- R18 (NFR1): All existing tests must continue to pass — zero regression
- R19 (NFR2): Integration tests must follow existing patterns (Ginkgo v2, `Eventually` polling, controllertestutils decoder)
- R20 (NFR3): New decoder methods must be added to `controllertestutils/decoder.go` for each newly tested type
- R21 (NFR4): Test YAML fixtures in `test/` directory for each new integration test
- R22 (NFR5): Unit tests must run without external dependencies (no Vault, no cluster)
- R23 (NFR6): Build tags: unit tests `//go:build !integration`, integration tests `//go:build integration`
- R24 (FR2.5): Epic 2 — Stabilize integration test infrastructure (idempotent kind-setup, namespace handling, vendored ingress, configurable port)
- R25 (CRD1): Epic 7.5 — Remove redundant zero-value `kubebuilder:default` markers; ensure `omitempty` on zero-default fields
- R26 (CRD2): Epic 7.5 — Remove `omitempty` from non-zero `kubebuilder:default` fields
- R27 (CRD3): Epic 7.5 — Add `Enum`, `Pattern`, `MinLength`/`MaxLength`, `Required` validation markers
- R28 (DOC1): Create a documentation standard/template that all engine docs must follow (header, config CRD, role CRD, YAML examples, field descriptions, Vault CLI equivalent, credential resolution)
- R29 (DOC2): Document the implemented but undocumented CertAuthEngineConfig and CertAuthEngineRole CRDs
- R30 (DOC3): Fix broken markdown links and field naming inconsistencies (snake_case vs camelCase) across existing docs
- R31 (DOC4): Split `auth-engines.md` into per-engine files under `docs/auth-engines/`
- R32 (DOC5): Split `secret-engines.md` into per-engine files under `docs/secret-engines/`
- R33 (DOC6): Standardize all auth engine docs (Kubernetes, LDAP, JWT/OIDC, GCP, Azure, Cert) to the template pattern
- R34 (DOC7): Standardize all secret engine docs (Database, PKI, RabbitMQ, GitHub, Quay, Kubernetes, Azure) to the template pattern
- R35 (DOC8): Create example YAML files for each auth engine under `docs/examples/`
- R36 (DOC9): Create example YAML files for each secret engine under `docs/examples/`
- R37 (DOC10): Create additional end-to-end examples beyond the existing PostgreSQL one
- R38 (DNFR1): Every engine doc file must follow the standard template
- R39 (DNFR2): All YAML examples must be valid and use `redhatcop.redhat.io/v1alpha1` apiVersion
- R40 (DNFR3): Field descriptions must use camelCase (CRD field names), not snake_case (Vault API names)
- R41 (DNFR4): All internal cross-references between doc files must be updated after the split
- R42 (DNFR5): Phase 2 engine implementation epics (11-16) must include documentation as an acceptance criterion
- R43 (DU1): Upgrade Go from 1.22 to 1.26 (required by controller-runtime v0.24; Go 1.24 is EOL as of 2026-07)
- R44 (DU2): Upgrade controller-runtime from v0.17.3 to v0.24.x in lockstep with K8s client libraries (api, apimachinery, client-go, apiextensions-apiserver) from v0.29.2 to v0.36.x
- R45 (DU3): Upgrade Operator SDK from v1.31.0 to v1.42.x (Makefile, Dockerfile, bundle, project layout)
- R46 (DU4): Upgrade hashicorp/vault/api from v1.14.0 to v1.23.x
- R47 (DU5): Upgrade test dependencies (ginkgo v2.19→v2.28, gomega v1.33→v1.39)
- R48 (DU6): Upgrade peripheral dependencies (hcl/v2 v2.21→v2.24, sprig/v3 v3.2→v3.3, logr v1.4.2→v1.4.4)
- R49 (DU7): Upgrade security-sensitive indirect dependencies (golang.org/x/crypto, golang.org/x/net)
- R50 (DU8): Evaluate migration from archived `pkg/errors` to Go standard `fmt.Errorf` with `%w` wrapping
- R51 (DU9): Upgrade Makefile K8s-coupled tools: controller-gen v0.14→v0.21, envtest release-0.17→release-0.24, ENVTEST_K8S_VERSION 1.29→1.36, kubectl v1.29→v1.36, Kind v0.27→v0.32
- R52 (DU10): Upgrade Dockerfile builder image from golang:1.22 to golang:1.26; add multi-arch support
- R53 (DU11): Update CI workflow version references (GO_VERSION, OPERATOR_SDK_VERSION, reusable workflow pin)
- R54 (DU12): Upgrade Helm from v3.11.0 to v4.x (major version change with breaking changes)
- R55 (DU13): Upgrade golangci-lint from v1.59.1 to v2.x (major version change with config format changes)
- R56 (DU14): Upgrade OPM from v1.23.0 to v1.65.x
- R57 (DU15): Upgrade Kustomize from v5.4.3 to v5.8.x
- R58 (DU16): Upgrade Vault integration test infrastructure (Vault 1.19→1.21, chart version, vault-values.yaml images)
- R59 (DU17): Upgrade cert-manager in helmchart-test from v1.7.1 to current
- R60 (DU18): Update bundle.Dockerfile labels for new Operator SDK version
- R61 (SE1): AWS secret engine CRDs (config + role for IAM users, STS assumed roles, federation tokens)
- R62 (SE2): Transit secret engine CRDs (config + key management + encryption/decryption operations)
- R63 (SE3): SSH secret engine CRDs (config + role for signed keys and OTP)
- R64 (SE4): Consul secret engine CRDs (config + role for dynamic ACL tokens)
- R65 (SE5): GCP secret engine CRDs (config + role for service account keys and OAuth tokens)
- R66 (SE6): LDAP/AD secret engine CRDs (config + static role + dynamic role + library set)
- R67 (SE7): Nomad secret engine CRDs (config + role for dynamic Nomad tokens)
- R68 (SE8): TOTP secret engine CRDs (key generation and management)
- R69 (SE9): MongoDB Atlas secret engine CRDs (config + role for dynamic API keys)
- R70 (SE10): Terraform Cloud secret engine CRDs (config + role for dynamic API tokens)
- R71 (AE1): AppRole auth engine CRDs (config + role + secret-id management)
- R72 (AE2): AWS auth engine CRDs (config + role for IAM and EC2 auth types)
- R73 (AE3): Userpass auth engine CRDs (config + user management)
- R74 (AE4): GitHub auth engine CRDs (config + team/org mapping)
- R75 (AE5): Okta auth engine CRDs (config + group mapping)
- R76 (AE6): RADIUS auth engine CRDs (config + user mapping)
- R77 (AE7): AliCloud auth engine CRDs (config + role)
- R78 (AE8): OCI auth engine CRDs (config + role)
- R79 (AE9): Kerberos auth engine CRDs (config + SPNEGO setup)
- R80 (AE10): Cloud Foundry auth engine CRDs (config + role)
- R81 (PNFR1): All dependency upgrades must maintain backward compatibility with existing CRD APIs (no CRD schema changes)
- R82 (PNFR2): CI pipeline must pass after each upgrade epic
- R83 (PNFR3): New CRD types must follow established patterns from project-context.md (VaultObject, ConditionsAware, toMap, IsEquivalentToDesiredState, webhooks)
- R84 (PNFR4): New types must include unit tests for toMap() and IsEquivalentToDesiredState() from day one
- R85 (PNFR5): New types must include integration tests (create, update, delete scenarios) from day one
- R86 (PNFR6): New types must have admission webhooks with immutable spec.path validation
- R87 (E17): System backend configuration CRDs covering configurable OSS Vault /sys/ endpoints, plus Vault API observability
- R88 (E18): Migrate validating admission webhooks to shared ValidatingAdmissionPolicies and fix existing immutability gaps
- R89 (R1-1): Epic R1 modernization outcome 1
- R90 (R1-2): Epic R1 modernization outcome 2
- R91 (R1-3): Epic R1 modernization outcome 3
- R92 (R1-4): Epic R1 modernization outcome 4
- R93 (R1-5): Epic R1 modernization outcome 5
- R94 (R1-6): Epic R1 modernization outcome 6
- R95 (R1-7): Epic R1 modernization outcome 7
- R96 (R1-8): Epic R1 modernization outcome 8
- R97 (R1-9): Epic R1 modernization outcome 9

## Constraints

- NFR1: All existing tests must continue to pass — zero regression
- Existing CRD APIs stay backward compatible through dependency upgrades

## Done when

- Every epic in the ticket tree is done or explicitly dropped
- Archived v6 tracking sources remain available under `archive-v6/`

## Boundaries

- `party-mode/`, `project-context.md`, and `vap-migration/` stay outside this initiative folder

## References

- parent — n/a
- analysis — _bmad-output/initiative-vault-config-operator/phase1-test-coverage-analysis/phase1-test-coverage-analysis.md
- analysis — _bmad-output/initiative-vault-config-operator/phase2-expansion-analysis/phase2-expansion-analysis.md
- context — _bmad-output/project-context.md

## Notes

- Decision: 2026-12-27 — migrated from the v6 planning and implementation folders with default answers
- Action item: Propagate token_type empty-to-default read-shape emit to other always-emit types (Okta, AppRole, AliCloud, OCI, CF, LDAP, AWS, Azure, GCP, JWT, Cert, Kerberos) (owner: Amelia (Developer); epic: 16)
- Action item: Keep shared VAP policy resource lists updated whenever future epics add CRDs (owner: Amelia (Developer); epic: 18)
- Action item: Consider migrating remaining ~16 Go validators to Tier 3 VAPs where CEL-feasible (owner: Charlie (Senior Dev); epic: 18)
- Action item: Regenerate OLM bundle so published CSV minKubeVersion and OpenShift versions match bases/config (owner: Amelia (Developer); epic: 18)
- Action item: Monitor CEL complexity on CRD-specific VAPs; split policies that become hard to reason about (owner: Charlie (Senior Dev); epic: 18)
- Action item: Validation matrix requirement — story specs with multi-mode/conditional-field types must include field acceptance/rejection matrix per mode (owner: Amelia (Developer); epic: 13)
