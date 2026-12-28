---
ticket: 3
status: done
type: chore
---
# Story D4.3: Create Additional End-to-End Examples

Status: done

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As a user designing a complete Vault configuration,
I want end-to-end examples beyond the PostgreSQL one,
so that I can see how different engines and auth methods work together.

## Acceptance Criteria

1. **Given** only one end-to-end example exists (PostgreSQL with Kubernetes auth), **when** additional end-to-end examples are created, **then** at least two new examples exist:
   - `docs/examples/e2e-jwt-pki/` — JWT/OIDC auth + PKI secret engine: complete walkthrough for certificate issuance
   - `docs/examples/e2e-azure/` — Azure auth + Azure secret engine: complete walkthrough for Azure service principal provisioning

2. **Given** each end-to-end example, **when** reviewed for completeness, **then** it includes: prerequisites, Vault setup (operator CRs), verification commands, and cleanup instructions — all in a single well-commented YAML file with a companion README.md.

3. **Given** each end-to-end example, **when** validated, **then** all CRs use the correct `apiVersion: redhatcop.redhat.io/v1alpha1`, include required fields, and contain inline comments explaining how the resources connect to each other.

## Tasks / Subtasks

- [x] Task 1: Create `docs/examples/e2e-jwt-pki/` directory (AC: #1, #2, #3)
  - [x] Create `README.md` with scenario description, prerequisites, walkthrough steps, verification, and cleanup
  - [x] Create `e2e-jwt-pki.yaml` with: AuthEngineMount (JWT) + JWTOIDCAuthEngineConfig (JWT mode with JWKS) + JWTOIDCAuthEngineRole + SecretEngineMount (PKI) + PKISecretEngineConfig (root CA) + PKISecretEngineRole + Policy (connecting auth to secrets)
- [x] Task 2: Create `docs/examples/e2e-azure/` directory (AC: #1, #2, #3)
  - [x] Create `README.md` with scenario description, prerequisites, walkthrough steps, verification, and cleanup
  - [x] Create `e2e-azure.yaml` with: AuthEngineMount (Azure) + AzureAuthEngineConfig + AzureAuthEngineRole + SecretEngineMount (Azure) + AzureSecretEngineConfig + AzureSecretEngineRole + Policy (connecting auth to secrets)

## Dev Notes

### Key Difference from D4.1/D4.2

D4.1 and D4.2 created **single-engine** examples (one auth OR one secret engine per directory). This story creates **cross-engine** examples that show how auth and secret engines **work together** in a real deployment scenario. The distinguishing factor is:

- Each example includes a **Policy** CRD granting the auth role access to the secret engine paths
- Resources reference each other via mount paths (the auth role's policy grants access to the secret engine's mount path)
- The README provides a narrative walkthrough explaining how the pieces connect

### End-to-End Example File Pattern

Each example directory contains:

1. **README.md** — Narrative documentation:
   - Scenario description (what problem this solves)
   - Prerequisites (what must exist before applying)
   - Step-by-step walkthrough (apply resources, explain what happens)
   - Verification commands (vault CLI commands to verify the configuration works)
   - Cleanup instructions (delete CRs, note what persists in Vault)

2. **e2e-<name>.yaml** — All CRs in a single multi-document YAML:
   - Resources ordered by dependency: auth mount → auth config → policy → secret mount → secret config → secret role → auth role (role last because it references the policy)
   - Inline comments explaining how resources connect to each other (e.g., "this policy grants access to the PKI engine mounted at the path above")

### apiVersion and Kind for All CRDs

All CRDs use:
```yaml
apiVersion: redhatcop.redhat.io/v1alpha1
```

### Authentication Block Pattern

Every CRD includes an `authentication` block — this is how the **operator** authenticates to Vault to perform the operation. Use this standard pattern:
```yaml
spec:
  authentication:
    path: kubernetes
    role: policy-admin
```

The `spec.path` field (separate from `spec.authentication.path`) is the Vault mount path of the **engine being configured**.

### Example 1: JWT/OIDC Auth + PKI Secret Engine (`e2e-jwt-pki/`)

**Scenario:** An organization uses JWT tokens (from a CI/CD system like GitHub Actions) to authenticate to Vault, and needs to issue short-lived TLS certificates for internal services via PKI.

**Mount path composition:** `AuthEngineMount` and `SecretEngineMount` compose their Vault path as `{spec.path}/{metadata.name}`. This example uses `path: ci` as a grouping prefix, producing auth mount `ci/jwt` and secret mount `ci/pki`.

**CRD Stack (in order):**

1. **AuthEngineMount** — Mounts JWT auth at `ci/jwt`
   - `metadata.name: jwt`, `type: jwt`, `path: ci`

2. **JWTOIDCAuthEngineConfig** — Configures JWT validation via JWKS URL
   - `path: ci/jwt` (composite mount path)
   - Use `JWKSURL` mode (no credentials needed — JWT mode, not OIDC)
   - Example JWKS URL: `https://token.actions.githubusercontent.com/.well-known/jwks` (GitHub Actions)
   - Set `boundIssuer: https://token.actions.githubusercontent.com`
   - No `OIDCCredentials` needed (JWT mode)

3. **Policy** — Grants certificate issuance access
   - Name: `ci-cert-issuer`
   - Policy content: allow `read` on `ci/pki/issue/ci-service` and `ci/pki/sign/ci-service`
   - Also allow `read` on `ci/pki/ca/pem` (for CA cert retrieval)

4. **SecretEngineMount** — Mounts PKI engine at `ci/pki`
   - `metadata.name: pki`, `type: pki`, `path: ci`

5. **PKISecretEngineConfig** — Creates root CA
   - `path: ci/pki` (composite mount path)
   - `type: root`, `privateKeyType: internal`
   - `commonName: ci.internal.example.com`
   - `TTL: "87600h"` (10 years)
   - `organization`, `country`, etc. with placeholder values
   - `issuingCertificates` and `CRLDistributionPoints` URLs

6. **PKISecretEngineRole** — Certificate issuance role
   - `path: ci/pki` (composite mount path)
   - `allowedDomains: ["internal.example.com", "svc.cluster.local"]`
   - `allowSubdomains: true`
   - `TTL: "1h"`, `maxTTL: "24h"` (short-lived CI certificates)
   - `keyType: rsa`, `keyBits: 2048`
   - `keyUsage: [DigitalSignature, KeyEncipherment]`
   - `extKeyUsage: [ServerAuth, ClientAuth]`

7. **JWTOIDCAuthEngineRole** — JWT auth role (references policy)
   - `path: ci/jwt` (composite mount path)
   - `roleType: jwt` — **MUST be explicit** (default is `oidc`)
   - `userClaim: sub`
   - `boundAudiences: ["https://vault.example.com"]`
   - `boundClaims` to restrict to specific repo/workflow
   - `tokenPolicies: ["ci-cert-issuer"]` — connects to Policy above
   - `tokenTTL: "10m"`, `tokenMaxTTL: "30m"`

**Verification commands in README:**
```shell
# Verify auth engine is mounted
vault auth list | grep ci/jwt

# Verify PKI CA is configured
vault read ci/pki/ca/pem

# Verify role exists
vault read ci/pki/roles/ci-service

# Issue a test certificate (after authenticating via JWT)
vault write ci/pki/issue/ci-service common_name="myapp.internal.example.com" ttl="1h"
```

### Example 2: Azure Auth + Azure Secret Engine (`e2e-azure/`)

**Scenario:** Azure VMs authenticate to Vault using their managed identity, then request dynamic Azure service principal credentials for cross-subscription resource access.

**Mount path composition:** This example uses `path: infra` as a grouping prefix and distinct resource names (`azure-auth`, `azure-se`) to avoid collision.

**CRD Stack (in order):**

1. **AuthEngineMount** — Mounts Azure auth at `infra/azure-auth`
   - `metadata.name: azure-auth`, `type: azure`, `path: infra`

2. **AzureAuthEngineConfig** — Configures Azure auth
   - `path: infra/azure-auth` (composite mount path)
   - `tenantID: 00000000-0000-0000-0000-000000000000` (placeholder)
   - `resource: https://management.azure.com/`
   - `azureCredentials`: reference Kubernetes Secret with `usernameKey: clientid`, `passwordKey: clientsecret`

3. **Policy** — Grants access to Azure secret engine credentials
   - Name: `azure-sp-reader`
   - Policy: allow `read` on `infra/azure-se/creds/contributor-role`

4. **SecretEngineMount** — Mounts Azure secret engine at `infra/azure-se`
   - `metadata.name: azure-se`, `type: azure`, `path: infra`
   - Distinct `metadata.name` from the auth mount prevents path collision

5. **AzureSecretEngineConfig** — Configures Azure secret engine
   - `path: infra/azure-se` (composite mount path)
   - `subscriptionID`, `tenantID` with placeholder UUIDs
   - `azureCredentials`: reference Kubernetes Secret with `usernameKey: clientid`, `passwordKey: clientsecret`

6. **AzureSecretEngineRole** — Dynamic SP credential role
   - `path: infra/azure-se` (composite mount path)
   - `azureRoles`: JSON-encoded string — `'[{"role_name":"Contributor","scope":"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-rg"}]'`
   - `TTL: "1h"`, `maxTTL: "4h"`

7. **AzureAuthEngineRole** — Auth role (references policy)
   - `path: infra/azure-auth` (composite mount path)
   - `name: azure-vm-role`
   - `boundSubscriptionIDs` with placeholder UUID
   - `boundResourceGroups: ["my-resource-group"]`
   - `tokenPolicies: ["azure-sp-reader"]` — connects to Policy above
   - `tokenTTL: "1h"`, `tokenMaxTTL: "4h"`

**Verification commands in README:**
```shell
# Verify auth engine is mounted
vault auth list | grep infra/azure-auth

# Verify secret engine is configured
vault read infra/azure-se/config

# Verify role exists
vault read infra/azure-se/roles/contributor-role

# Generate credentials (after authenticating via Azure auth)
vault read infra/azure-se/creds/contributor-role
```

### Naming Conventions

- Directory: `e2e-<descriptive-name>/` (the `e2e-` prefix distinguishes these from single-engine examples)
- YAML file: `e2e-<name>.yaml` (matches directory name)
- Resource metadata.name: descriptive, showing the scenario context (e.g., `jwt-ci`, `pki-ci-root`, `ci-service`)

### What NOT to Do

- Do NOT include `namespace` in metadata — let user decide
- Do NOT include `status` blocks — those are runtime-generated
- Do NOT use actual secrets/credentials — use placeholders with comments
- Do NOT copy test fixtures from `test/` directory — those are terse; examples should be user-friendly
- Do NOT use `roleType: oidc` (the default) in the JWT example — this is a JWT-mode example, must set `roleType: jwt` explicitly
- Do NOT use YAML lists for `azureRoles` — this is a JSON-encoded string in the CRD
- Do NOT use the same `metadata.name` for both the Azure auth engine and Azure secret engine — use distinct names (`azure-auth` and `azure-se`) under a shared `spec.path` prefix to avoid mount path collision
- Do NOT make README.md excessively long — keep it focused and scannable, under 100 lines
- Do NOT include a `connection` block in examples (optional, most users don't need it)
- Do NOT use `OIDCDiscoveryURL` or `OIDCCredentials` in the JWT example — this is JWT mode (JWKS), not OIDC mode

### README.md Template Pattern

Each README.md should follow this structure:
```markdown
# <Scenario Title>

## Scenario
<2-3 sentence description of what this example demonstrates>

## Prerequisites
- <bullet list of requirements>

## Resources Created
<table or list of CRDs and what each one does>

## Apply
<kubectl apply commands>

## Verify
<vault CLI verification commands>

## How It Works
<brief explanation of how auth → policy → secret engine flow works>

## Cleanup
<kubectl delete commands + note about what persists in Vault>
```

### Previous Story Intelligence (D4.1 and D4.2)

D4.1 and D4.2 established these conventions for D4 examples:
- Same authentication block pattern (`path: kubernetes`, `role: policy-admin`) for the operator's own auth
- Multi-document YAML with `---` separators
- Comments are concise: explain "what" and "when to change", not just field name repetition
- Placeholder values use consistent patterns: `example.com`, `00000000-...`, `my-<thing>`
- No `connection` block (optional)
- No `namespace` in metadata

### Project Structure Notes

- All files go under `docs/examples/e2e-<name>/`
- Two files per directory: one README.md + one YAML file
- No Go code changes, no Makefile changes, no CRD changes
- Pure documentation/examples — no build, test, or runtime impact
- The existing `docs/examples/postgresql/` directory is **not modified**

### Git Intelligence

Recent commits are documentation-focused (Epic D2, D3). No code changes affecting this story. The codebase is stable for documentation work.

### References

- [Source: docs/auth-engines/jwt-oidc.md] — JWTOIDCAuthEngineConfig and Role field details, JWT vs OIDC modes, JWKS validation
- [Source: docs/secret-engines/pki.md] — PKISecretEngineConfig and Role field details, root CA generation, URL/CRL config
- [Source: docs/auth-engines/azure.md] — AzureAuthEngineConfig and Role field details, credential resolution
- [Source: docs/secret-engines/azure.md] — AzureSecretEngineConfig and Role field details, JSON-encoded azureRoles
- [Source: docs/examples/postgresql/postgresql-secret-engine.yaml] — Reference pattern for multi-document example YAML
- [Source: docs/examples/postgresql/namespace-config.yaml] — Reference for Policy CRD usage in end-to-end context
- [Source: _bmad-output/initiative-vault-config-operator/tickets/epic-examples-directory-expansion/tickets/story-create-example-yaml-files-for-each-auth-engine-plan.md] — D4.1 story with auth engine example conventions
- [Source: _bmad-output/initiative-vault-config-operator/tickets/epic-examples-directory-expansion/tickets/story-create-example-yaml-files-for-each-secret-engine-plan.md] — D4.2 story with secret engine example conventions

## Dev Agent Record

### Agent Model Used

Claude Opus 4.6 (via Cursor)

### Debug Log References

- Integration tests passed before implementation (baseline established)
- Integration tests passed after implementation (no regressions)

### Completion Notes List

- Created `docs/examples/e2e-jwt-pki/` directory with two files:
  - `README.md`: Scenario description (JWT/OIDC auth + PKI certificates), prerequisites, resources table with path composition note, apply/verify/cleanup commands, "How It Works" narrative
  - `e2e-jwt-pki.yaml`: 7 CRDs — AuthEngineMount (name: jwt, path: ci → ci/jwt), JWTOIDCAuthEngineConfig (JWKS mode), Policy (ci-cert-issuer), SecretEngineMount (name: pki, path: ci → ci/pki), PKISecretEngineConfig (root CA), PKISecretEngineRole (ci-service), JWTOIDCAuthEngineRole (ci-runner, roleType: jwt)
- Created `docs/examples/e2e-azure/` directory with two files:
  - `README.md`: Scenario description (Azure auth + dynamic SP credentials), prerequisites, resources table with path composition note, apply/verify/cleanup commands, "How It Works" narrative
  - `e2e-azure.yaml`: 7 CRDs — AuthEngineMount (name: azure-auth, path: infra → infra/azure-auth), AzureAuthEngineConfig, Policy (azure-sp-reader), SecretEngineMount (name: azure-se, path: infra → infra/azure-se), AzureSecretEngineConfig, AzureSecretEngineRole (contributor-role, JSON-encoded azureRoles), AzureAuthEngineRole (azure-vm-role)
- Both examples follow the e2e pattern: auth mount → auth config → policy → secret mount → secret config → secret role → auth role
- All CRDs use `apiVersion: redhatcop.redhat.io/v1alpha1` with standard `authentication` block
- Mount path composition (`{spec.path}/{metadata.name}`) is correctly applied: mount CRs use a short grouping prefix (`ci`, `infra`) and downstream resources reference the composite path
- Inline comments explain cross-resource connections and mount path composition
- Placeholder values follow established patterns (example.com, 00000000-..., my-<thing>)
- No namespace in metadata, no connection blocks, no status blocks
- Azure example uses distinct `metadata.name` values (`azure-auth` vs `azure-se`) under shared `infra` prefix to avoid collision
- JWT example explicitly sets `roleType: jwt` (not the default `oidc`)
- azureRoles uses JSON-encoded string (not YAML list) as required by the CRD

### File List

- docs/examples/e2e-jwt-pki/README.md (new)
- docs/examples/e2e-jwt-pki/e2e-jwt-pki.yaml (new)
- docs/examples/e2e-azure/README.md (new)
- docs/examples/e2e-azure/e2e-azure.yaml (new)

### Change Log

- 2026-07-07: Created two end-to-end examples (JWT+PKI, Azure+Azure) with README and YAML files each
- 2026-07-07: [Review Fix] Corrected mount path composition — mount CRs now use a short grouping prefix (`ci`, `infra`) with distinct `metadata.name`, and all downstream resources/policies/READMEs reference the composite `{spec.path}/{metadata.name}` path consistently

## Criteria from epics.md

As a user designing a complete Vault configuration,
I want end-to-end examples beyond the PostgreSQL one,
So that I can see how different engines and auth methods work together.

**Acceptance Criteria:**

**Given** only one end-to-end example exists (PostgreSQL with Kubernetes auth)
**When** additional end-to-end examples are created
**Then** at least two new examples exist:
  - JWT/OIDC auth + PKI secret engine: complete walkthrough for certificate issuance
  - Azure auth + Azure secret engine: complete walkthrough for Azure service principal provisioning

**Given** each end-to-end example
**When** reviewed for completeness
**Then** it includes: prerequisites, Vault setup, operator CRs, verification commands, and cleanup

---
---

# Phase 2: Expansion — Dependency Upgrades + Engine Coverage

## Phase 2 Requirements Inventory

### Dependency Upgrade Requirements

DU1: Upgrade Go from 1.22 to 1.26 (required by controller-runtime v0.24; Go 1.24 is EOL as of 2026-07)
DU2: Upgrade controller-runtime from v0.17.3 to v0.24.x in lockstep with K8s client libraries (api, apimachinery, client-go, apiextensions-apiserver) from v0.29.2 to v0.36.x
DU3: Upgrade Operator SDK from v1.31.0 to v1.42.x (Makefile, Dockerfile, bundle, project layout)
DU4: Upgrade hashicorp/vault/api from v1.14.0 to v1.23.x
DU5: Upgrade test dependencies (ginkgo v2.19→v2.28, gomega v1.33→v1.39)
DU6: Upgrade peripheral dependencies (hcl/v2 v2.21→v2.24, sprig/v3 v3.2→v3.3, logr v1.4.2→v1.4.4)
DU7: Upgrade security-sensitive indirect dependencies (golang.org/x/crypto, golang.org/x/net)
DU8: Evaluate migration from archived `pkg/errors` to Go standard `fmt.Errorf` with `%w` wrapping
DU9: Upgrade Makefile K8s-coupled tools: controller-gen v0.14→v0.21, envtest release-0.17→release-0.24, ENVTEST_K8S_VERSION 1.29→1.36, kubectl v1.29→v1.36, Kind v0.27→v0.32
DU10: Upgrade Dockerfile builder image from golang:1.22 to golang:1.26; add multi-arch support
DU11: Update CI workflow version references (GO_VERSION, OPERATOR_SDK_VERSION, reusable workflow pin)
DU12: Upgrade Helm from v3.11.0 to v4.x (major version change with breaking changes)
DU13: Upgrade golangci-lint from v1.59.1 to v2.x (major version change with config format changes)
DU14: Upgrade OPM from v1.23.0 to v1.65.x
DU15: Upgrade Kustomize from v5.4.3 to v5.8.x
DU16: Upgrade Vault integration test infrastructure (Vault 1.19→1.21, chart version, vault-values.yaml images)
DU17: Upgrade cert-manager in helmchart-test from v1.7.1 to current
DU18: Update bundle.Dockerfile labels for new Operator SDK version

### Secret Engine Requirements

SE1: AWS secret engine CRDs (config + role for IAM users, STS assumed roles, federation tokens)
SE2: Transit secret engine CRDs (config + key management + encryption/decryption operations)
SE3: SSH secret engine CRDs (config + role for signed keys and OTP)
SE4: Consul secret engine CRDs (config + role for dynamic ACL tokens)
SE5: GCP secret engine CRDs (config + role for service account keys and OAuth tokens)
SE6: LDAP/AD secret engine CRDs (config + static role + dynamic role + library set)
SE7: Nomad secret engine CRDs (config + role for dynamic Nomad tokens)
SE8: TOTP secret engine CRDs (key generation and management)
SE9: MongoDB Atlas secret engine CRDs (config + role for dynamic API keys)
SE10: Terraform Cloud secret engine CRDs (config + role for dynamic API tokens)

### Auth Engine Requirements

AE1: AppRole auth engine CRDs (config + role + secret-id management)
AE2: AWS auth engine CRDs (config + role for IAM and EC2 auth types)
AE3: Userpass auth engine CRDs (config + user management)
AE4: GitHub auth engine CRDs (config + team/org mapping)
AE5: Okta auth engine CRDs (config + group mapping)
AE6: RADIUS auth engine CRDs (config + user mapping)
AE7: AliCloud auth engine CRDs (config + role)
AE8: OCI auth engine CRDs (config + role)
AE9: Kerberos auth engine CRDs (config + SPNEGO setup)
AE10: Cloud Foundry auth engine CRDs (config + role)

### Phase 2 Non-Functional Requirements

PNFR1: All dependency upgrades must maintain backward compatibility with existing CRD APIs (no CRD schema changes)
PNFR2: CI pipeline must pass after each upgrade epic
PNFR3: New CRD types must follow established patterns from project-context.md (VaultObject, ConditionsAware, toMap, IsEquivalentToDesiredState, webhooks)
PNFR4: New types must include unit tests for toMap() and IsEquivalentToDesiredState() from day one
PNFR5: New types must include integration tests (create, update, delete scenarios) from day one
PNFR6: New types must have admission webhooks with immutable spec.path validation

### CRD Annotation Refactor Requirements

CRD1: Remove redundant `kubebuilder:default` markers for fields whose default value matches Go's zero value (`""`, `false`, `0`, `"0s"`); ensure `omitempty` is present on their JSON tags
CRD2: Remove `omitempty` from JSON tags of fields with non-zero `kubebuilder:default` values, ensuring the field is always present in serialized JSON
CRD3: Add `+kubebuilder:validation:Enum`, `+kubebuilder:validation:Pattern`, `+kubebuilder:validation:MinLength`/`MaxLength`, and `+kubebuilder:validation:Required` markers where applicable to strengthen admission-time validation

### CRD Annotation Refactor FR Coverage Map

CRD1, CRD2, CRD3: Epic 7.5 — CRD field annotation refactor

### Phase 2 FR Coverage Map

DU1, DU10, DU11: Epic 8 — Go + Kubernetes stack upgrade (Go version, Dockerfile, CI)
DU2, DU9: Epic 8 — controller-runtime + K8s libs + coupled Makefile tools
DU4-DU8: Epic 9 — Vault API + peripheral + security upgrades, pkg/errors evaluation
DU16: Epic 9 — Vault integration test infrastructure upgrade
DU3, DU18: Epic 10 — Operator SDK upgrade + bundle.Dockerfile
DU12, DU17: Epic 10 — Helm v3→v4 upgrade + cert-manager update
DU13: Epic 10 — golangci-lint v1→v2 upgrade
DU14, DU15: Epic 10 — OPM + Kustomize upgrades
SE1-SE3: Epic 11 — High-priority missing secret engines (AWS, Transit, SSH)
SE4-SE6: Epic 12 — Medium-priority missing secret engines (Consul, GCP, LDAP/AD)
SE7-SE10: Epic 13 — Lower-priority missing secret engines (Nomad, TOTP, MongoDB Atlas, Terraform Cloud)
AE1-AE2: Epic 14 — High-priority missing auth methods (AppRole, AWS)
AE3-AE5: Epic 15 — Medium-priority missing auth methods (Userpass, GitHub, Okta)
AE6-AE10: Epic 16 — Lower-priority missing auth methods (RADIUS, AliCloud, OCI, Kerberos, CF)

## Phase 2 Epic List

### Epic 7.5: CRD Field Annotation Refactor
Refactor all CRD `*_types.go` files to comply with the CRD Field Default & Validation Rules defined in project-context.md: remove redundant zero-value `kubebuilder:default` markers, remove `omitempty` from non-zero defaults, and add `Enum`/`Pattern`/`MinLength`/`MaxLength`/`Required` validation markers where applicable. ~120 Rule 1 violations (zero-value defaults to remove) and ~50 Rule 2 violations (non-zero defaults with omitempty to fix) across 31 files.
**FRs covered:** CRD1, CRD2, CRD3

### Epic 8: Go + Kubernetes Stack Upgrade
Upgrade Go 1.22→1.26, controller-runtime v0.17→v0.24, K8s libs v0.29→v0.36, and all coupled tools (controller-gen v0.21, envtest 1.36, kubectl v1.36, Kind v0.32). Update Dockerfile, CI workflows, and Makefile version variables. (Targets updated 2026-07-08 from original 1.24/v0.23/v0.35 — Go 1.24 reached EOL, ecosystem moved to v0.36 generation.)
**FRs covered:** DU1, DU2, DU9, DU10, DU11

### Epic 9: Vault API + Peripheral Dependency Upgrades
Upgrade vault/api v1.14→v1.23, test deps (ginkgo v2.32, gomega v1.42), peripheral deps (hcl v2.24, sprig v3.3, logr), security-sensitive indirect deps (x/crypto, x/net), Vault integration test infrastructure (1.19→2.0.3), and evaluate pkg/errors migration. Prepended with RabbitMQ serialization bug fix (Story 9.0 from Epic 8 retro). (Targets updated 2026-07-20 during Epic 8 retro — Vault 1.21 reached EOL April 2026, retargeted to Vault 2.0.3; test deps and peripheral deps refreshed to latest.)
**FRs covered:** DU4, DU5, DU6, DU7, DU8, DU16

### Epic 10: Operator SDK + Build Tooling Upgrades
Upgrade Operator SDK v1.31→v1.42, Helm v3→v4, golangci-lint v1→v2, OPM v1.23→v1.65, Kustomize v5.4→v5.8, cert-manager in helmchart-test, and bundle.Dockerfile labels.
**FRs covered:** DU3, DU12, DU13, DU14, DU15, DU17, DU18

### Epic 11: High-Priority Missing Secret Engines (AWS, Transit, SSH)
Implement CRD types for AWS, Transit, and SSH secret engines following established operator patterns.
**FRs covered:** SE1, SE2, SE3

### Epic 12: Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD)
Implement CRD types for Consul, GCP, and LDAP/AD secret engines.
**FRs covered:** SE4, SE5, SE6

### Epic 13: Lower-Priority Missing Secret Engines (Nomad, TOTP, MongoDB Atlas, Terraform Cloud)
Implement CRD types for remaining secret engines with lower community demand. Includes a remediation story (13.0) to backfill documentation for Epics 11-12 engines shipped without docs.
**FRs covered:** SE7, SE8, SE9, SE10, DNFR5 (remediation)

### Epic 14: High-Priority Missing Auth Methods (AppRole, AWS)
Implement CRD types for AppRole and AWS auth methods — the two most commonly used auth methods not yet supported.
**FRs covered:** AE1, AE2

### Epic 15: Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)
Implement CRD types for Userpass, GitHub, and Okta auth methods.
**FRs covered:** AE3, AE4, AE5

### Epic 16: Lower-Priority Missing Auth Methods (RADIUS, AliCloud, OCI, Kerberos, CF)
Implement CRD types for remaining auth methods with lower community demand.
**FRs covered:** AE6, AE7, AE8, AE9, AE10

---
