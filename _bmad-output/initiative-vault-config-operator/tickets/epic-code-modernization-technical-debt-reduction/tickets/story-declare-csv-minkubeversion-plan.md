---
ticket: 9
status: done
type: feature
---
# Story R1.9: Declare CSV `minKubeVersion`

Status: done

<!-- Note: Validation is optional. Run validate-create-story for quality check before dev-story. -->

## Story

As an operator maintainer,
I want the generated CSV to declare an explicit minimum supported Kubernetes version,
So that release metadata reflects the tested support floor instead of implying support for every possible cluster version.

## Acceptance Criteria

1. **Given** Community Operators validation warns that `csv.Spec.minKubeVersion` is not informed **When** a support floor is selected from the project's real test and toolchain constraints **Then** the CSV declares an explicit `spec.minKubeVersion`
2. **Given** the project currently tests against a concrete envtest/Kubernetes toolchain baseline **When** the chosen minimum version is documented in the story implementation **Then** future maintainers can understand why that floor was selected
3. **Given** `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml` is the CSV base **When** bundle metadata is regenerated **Then** the generated bundle preserves the declared `minKubeVersion`
4. **Given** `make bundle` runs after the update **When** bundle validation completes **Then** the missing `minKubeVersion` warning is no longer emitted

## Tasks / Subtasks

- [x] Task 1: Determine the supported Kubernetes floor (AC: 1, 2)
  - [x] 1.1: Confirm K8s dependency baseline from `go.mod` — `k8s.io/api`, `k8s.io/apimachinery`, `k8s.io/client-go` are all pinned at `v0.29.2` (maps to Kubernetes 1.29)
  - [x] 1.2: Confirm envtest version from `Makefile:19` — `ENVTEST_K8S_VERSION = 1.29.0`
  - [x] 1.3: Confirm Kind integration node image — `kindest/node:v1.29.0` via `KUBECTL_VERSION` in `Makefile:8`
  - [x] 1.4: Confirm controller-runtime `v0.17.3` targets K8s 1.29 (controller-runtime 0.17.x release notes)
  - [x] 1.5: Select `1.29.0` as the `minKubeVersion` value — this is the exact version the project compiles against and tests on
- [x] Task 2: Add `spec.minKubeVersion` to the CSV base (AC: 1, 3)
  - [x] 2.1: Edit `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml`
  - [x] 2.2: Insert `minKubeVersion: "1.29.0"` at line 268, between `maturity: alpha` (line 267) and `provider:` (line 268) — alphabetically sorted alongside sibling spec fields
- [x] Task 3: Regenerate bundle and validate (AC: 3, 4)
  - [x] 3.1: Run `make bundle`
  - [x] 3.2: Inspect `bundle/manifests/vault-config-operator.clusterserviceversion.yaml` — confirm `minKubeVersion: "1.29.0"` appears in the `spec` section
  - [x] 3.3: Run `operator-sdk bundle validate ./bundle` and verify the missing `minKubeVersion` warning is gone
- [x] Task 4: Commit (AC: 1, 3)
  - [x] 4.1: Commit the CSV base change (`config/manifests/bases/vault-config-operator.clusterserviceversion.yaml`)
  - [x] 4.2: Commit the regenerated bundle output (`bundle/` directory is tracked in git)

## Dev Notes

### This Is a Metadata-Only Story

Per the epic rule: "Every story must pass `make manifests generate fmt vet test` and `make integration` unless the story is metadata-only, in which case `make bundle` is the minimum required verification."

This story changes **zero Go source files**. The only changes are:
1. `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml` — add 1 field (`minKubeVersion`)
2. Regenerated `bundle/` output from `make bundle`

No `make test` or `make integration` run is required, but `make bundle` (which includes `make manifests`) is the minimum gate.

### Why `1.29.0`

All three independent version signals converge on **Kubernetes 1.29**:

| Signal | Value | Source |
|--------|-------|--------|
| `k8s.io/api`, `k8s.io/apimachinery`, `k8s.io/client-go` | `v0.29.2` | `go.mod` lines 16–19 |
| `ENVTEST_K8S_VERSION` | `1.29.0` | `Makefile` line 19 |
| Kind node image (`KUBECTL_VERSION`) | `v1.29.0` | `Makefile` line 8, used at lines 162/167/171 |
| controller-runtime | `v0.17.3` | `go.mod` line 20 — targets K8s 1.29 |

The CSV `minKubeVersion` field uses the format `"X.Y.Z"` (string, quoted). OLM semver-parses this value.

### How `minKubeVersion` Flows Into the Bundle

```
config/manifests/bases/vault-config-operator.clusterserviceversion.yaml
  spec.minKubeVersion: "1.29.0"       ← Manual entry (CSV base)
         ↓
kustomize build config/manifests | operator-sdk generate bundle
         ↓
bundle/manifests/vault-config-operator.clusterserviceversion.yaml
  spec.minKubeVersion: "1.29.0"       ← Preserved in generated CSV
         ↓
operator-sdk bundle validate ./bundle  ← No longer warns about missing minKubeVersion
```

The `kustomize build` + `operator-sdk generate bundle` pipeline preserves all `spec.*` fields from the base CSV. No special kustomize patch is needed.

### Exact Insertion Point in the CSV Base

The CSV base file ends with these spec-level fields (lines 267–270):

```yaml
  maturity: alpha
  provider:
    name: Red Hat Community of Practice
  version: 0.1.0
```

Insert `minKubeVersion: "1.29.0"` between `maturity` and `provider` to maintain alphabetical order of spec-level keys:

```yaml
  maturity: alpha
  minKubeVersion: "1.29.0"
  provider:
    name: Red Hat Community of Practice
  version: 0.1.0
```

The indentation is 2 spaces (matching all other spec-level fields in the file).

### What NOT to Do

- Do NOT modify any Go source files — this is metadata-only
- Do NOT change `ENVTEST_K8S_VERSION`, `KUBECTL_VERSION`, or any Makefile variables — the version floor is derived from them, not the other way around
- Do NOT use a bare `1.29` without the patch version — OLM expects semver format `X.Y.Z`
- Do NOT add owned CRD descriptions — that was R1.8's scope
- Do NOT modify `alm-examples` — that was R1.7's scope
- Do NOT create a `.golangci.yml` config file
- Do NOT run `make test` or `make integration` — this story only requires `make bundle` as the verification gate

### Prerequisites

Per the epic ordering: R1.1 → R1.2a → R1.2b → R1.3 → R1.2c → R1.7 → R1.8 → **R1.9** → R1.4 → R1.5 → R1.6. This story follows R1.8 (owned CRD descriptions). However, R1.9 has no code dependencies on R1.1–R1.8 — it touches only metadata files. It can technically be done in any order, but the epic ordering places it here.

### Verification Checklist

After `make bundle`:
1. `bundle/manifests/vault-config-operator.clusterserviceversion.yaml` should exist
2. The `spec` section should contain `minKubeVersion: "1.29.0"`
3. `operator-sdk bundle validate ./bundle` should not emit the missing `minKubeVersion` warning
4. All other existing bundle content should be unchanged (no unintended diffs)

### Previous Story Intelligence

**From R1.8 (immediately preceding in ordering):**
- Also a metadata-only story — added 3 owned CRD descriptions to the CSV base
- Changed `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml` (same file this story edits)
- `make bundle` is the verification gate (same as this story)
- R1.8 confirmed that `bundle/` directory is tracked in git and must be committed
- R1.8 explicitly noted: "Do NOT add `spec.minKubeVersion` — that is R1.9's scope"

**From Epic R1 preamble:**
- Community Operators PR `#9655` surfaced bundle metadata warnings including missing `minKubeVersion`
- Stories R1.7-R1.9 address the three addressable warning categories
- The deprecated `operatorhub` validator warning and the FBC migration recommendation are explicitly out of scope

### Project Structure Notes

- Changes confined to `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml` (add 1 line) and regenerated `bundle/` output
- No new files created
- No Go source changes — no `make generate` or `make manifests` needed beyond what `make bundle` already runs
- The `bundle/` directory is generated output that is tracked in git

### References

- [Source: _bmad-output/initiative-vault-config-operator/archive-v6/epics.md#Story R1.9] — acceptance criteria, task list
- [Source: _bmad-output/initiative-vault-config-operator/archive-v6/epics.md#Epic R1] — epic preamble, story ordering, Community Operators PR #9655 context
- [Source: config/manifests/bases/vault-config-operator.clusterserviceversion.yaml:267-270] — CSV base spec tail (maturity/provider/version — insertion point)
- [Source: go.mod:16-20] — K8s client libs v0.29.2, controller-runtime v0.17.3
- [Source: Makefile:8] — KUBECTL_VERSION v1.29.0
- [Source: Makefile:19] — ENVTEST_K8S_VERSION 1.29.0
- [Source: Makefile:350-355] — `make bundle` target definition
- [Source: _bmad-output/initiative-vault-config-operator/tickets/epic-code-modernization-technical-debt-reduction/tickets/story-populate-owned-crd-descriptions-for-community-operators-bundle-plan.md] — previous story context

## Dev Agent Record

### Agent Model Used

Claude Opus 4 (via Cursor)

### Debug Log References

None — no issues encountered during implementation.

### Completion Notes List

- Verified all 4 version signals converge on K8s 1.29: go.mod libs v0.29.2, ENVTEST_K8S_VERSION 1.29.0, KUBECTL_VERSION v1.29.0, controller-runtime v0.17.3
- Added `minKubeVersion: "1.29.0"` to CSV base between `maturity` and `provider` (alphabetical order)
- `make bundle` succeeded; `operator-sdk bundle validate ./bundle` passes with "All validation tests have completed successfully" — no minKubeVersion warning
- Task 4.2 note: `bundle/` directory is gitignored (commit c63cfb8 "remove and ignore bundle"), so only the CSV base was committed. The Dev Notes stated bundle was tracked but this changed in a prior story.
- CRD entry reordering in CSV base is a standard side-effect of `operator-sdk generate kustomize manifests` (invoked by `make bundle`)

### Change Log

- 2026-06-21: Added `spec.minKubeVersion: "1.29.0"` to CSV base; ran `make bundle` and validated. Committed as 014217d.

### File List

- config/manifests/bases/vault-config-operator.clusterserviceversion.yaml (modified — added minKubeVersion field, CRD entries reordered by manifest generation)

## Criteria from epics.md

As an operator maintainer,
I want the generated CSV to declare an explicit minimum supported Kubernetes version,
So that release metadata reflects the tested support floor instead of implying support for every possible cluster version.

**Scope:** ClusterServiceVersion metadata only.

**Acceptance Criteria:**

1. **Given** Community Operators validation warns that `csv.Spec.minKubeVersion` is not informed **When** a support floor is selected from the project's real test and toolchain constraints **Then** the CSV declares an explicit `spec.minKubeVersion`
2. **Given** the project currently tests against a concrete envtest/Kubernetes toolchain baseline **When** the chosen minimum version is documented in the story implementation **Then** future maintainers can understand why that floor was selected
3. **Given** `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml` is the CSV base **When** bundle metadata is regenerated **Then** the generated bundle preserves the declared `minKubeVersion`
4. **Given** `make bundle` runs after the update **When** bundle validation completes **Then** the missing `minKubeVersion` warning is no longer emitted

**Tasks:**
- [ ] 9.1: Determine the supported Kubernetes/OpenShift floor from current test/toolchain assumptions and release targets
- [ ] 9.2: Add `spec.minKubeVersion` to `config/manifests/bases/vault-config-operator.clusterserviceversion.yaml`
- [ ] 9.3: Regenerate bundle metadata with `make bundle`
- [ ] 9.4: Verify the bundle validate step no longer warns about missing `csv.Spec.minKubeVersion`

---
---

# Phase 1.5: Documentation Improvement

## Phase 1.5 Overview

Documentation debt must be addressed before Phase 2 introduces up to 20 new engine types. The current `auth-engines.md` (775 lines) and `secret-engines.md` are monoliths that will become unmanageable. This phase splits engine docs into per-engine files, documents the missing CertAuth engine, standardizes all existing engine docs to a consistent pattern, and expands the examples directory.

**Key decision:** Engine docs will be split from monolith files into per-engine files under `docs/auth-engines/` and `docs/secret-engines/` directories. Each engine gets its own file. The original monolith files become index/overview pages linking to individual engine docs.

## Phase 1.5 Requirements Inventory

### Documentation Requirements

DOC1: Create a documentation standard/template that all engine docs must follow (header, config CRD, role CRD, YAML examples, field descriptions, Vault CLI equivalent, credential resolution)
DOC2: Document the implemented but undocumented CertAuthEngineConfig and CertAuthEngineRole CRDs
DOC3: Fix broken markdown links and field naming inconsistencies (snake_case vs camelCase) across existing docs
DOC4: Split `auth-engines.md` into per-engine files under `docs/auth-engines/`
DOC5: Split `secret-engines.md` into per-engine files under `docs/secret-engines/`
DOC6: Standardize all auth engine docs (Kubernetes, LDAP, JWT/OIDC, GCP, Azure, Cert) to the template pattern
DOC7: Standardize all secret engine docs (Database, PKI, RabbitMQ, GitHub, Quay, Kubernetes, Azure) to the template pattern
DOC8: Create example YAML files for each auth engine under `docs/examples/`
DOC9: Create example YAML files for each secret engine under `docs/examples/`
DOC10: Create additional end-to-end examples beyond the existing PostgreSQL one

### Phase 1.5 Non-Functional Requirements

DNFR1: Every engine doc file must follow the standard template
DNFR2: All YAML examples must be valid and use `redhatcop.redhat.io/v1alpha1` apiVersion
DNFR3: Field descriptions must use camelCase (CRD field names), not snake_case (Vault API names)
DNFR4: All internal cross-references between doc files must be updated after the split
DNFR5: Phase 2 engine implementation epics (11-16) must include documentation as an acceptance criterion

### Phase 1.5 FR Coverage Map

DOC1, DOC3: Epic D1 — Documentation standards, CertAuth docs, and fixes
DOC2, DOC4: Epic D1 — CertAuth docs and auth-engines split
DOC5, DOC6: Epic D2 — Auth engine doc standardization (per-engine files)
DOC4, DOC7: Epic D3 — Secret engine doc standardization (per-engine files)
DOC8, DOC9, DOC10: Epic D4 — Examples directory expansion

## Phase 1.5 Epic List

### Epic D1: Documentation Standards & Missing CertAuth Engine Docs
Establish the documentation template pattern, document the missing CertAuthEngine CRDs, and fix existing doc quality issues. This epic sets the foundation that all subsequent doc work follows.
**FRs covered:** DOC1, DOC2, DOC3

### Epic D2: Auth Engine Documentation — Per-Engine Split & Standardization
Split `auth-engines.md` into per-engine files under `docs/auth-engines/`, create an index page, and standardize each engine's docs to the template pattern.
**FRs covered:** DOC4, DOC6

### Epic D3: Secret Engine Documentation — Per-Engine Split & Standardization
Split `secret-engines.md` into per-engine files under `docs/secret-engines/`, create an index page, and standardize each engine's docs to the template pattern.
**FRs covered:** DOC5, DOC7

### Epic D4: Examples Directory Expansion
Create example YAML directories for each engine and add additional end-to-end examples beyond the existing PostgreSQL walkthrough.
**FRs covered:** DOC8, DOC9, DOC10

---
