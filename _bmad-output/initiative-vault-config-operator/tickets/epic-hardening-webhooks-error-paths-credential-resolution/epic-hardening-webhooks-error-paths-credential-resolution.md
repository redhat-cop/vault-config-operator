---
type: epic
title: Hardening — Webhooks, Error Paths & Credential Resolution
parent: initiative-vault-config-operator
covers: [R14, R15, R16, R17, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Hardening — Webhooks, Error Paths & Credential Resolution

## Description

Webhook validation tests, error path tests, `PrepareInternalValues` unit tests, and drift detection.

## Outcome

Hardening — Webhooks, Error Paths & Credential Resolution is complete for vault-config-operator.

## Requirements

- R1 (parent R14): Webhook validation tests covering the immutable `spec.path` rule, field validation, and defaulting behavior
- R2 (parent R15): Error path integration tests — bad authentication, Vault unreachable, invalid configuration
- R3 (parent R16): Unit tests for `PrepareInternalValues` on the 15 types with non-trivial credential resolution logic
- R4 (parent R17): Integration tests for drift detection (`ENABLE_DRIFT_DETECTION=true`) verifying periodic reconciliation corrects Vault drift
- R5 (parent R18): All existing tests must continue to pass — zero regression
- R6 (parent R19): Integration tests must follow existing patterns (Ginkgo v2, `Eventually` polling, controllertestutils decoder)
- R7 (parent R20): New decoder methods must be added to `controllertestutils/decoder.go` for each newly tested type
- R8 (parent R21): Test YAML fixtures in `test/` directory for each new integration test
- R9 (parent R22): Unit tests must run without external dependencies (no Vault, no cluster)
- R10 (parent R23): Build tags: unit tests `//go:build !integration`, integration tests `//go:build integration`

## Constraints

- Existing tests continue to pass
- Follow project-context.md patterns

## Done when

- Every story entry in this epic is done
- The epic retrospective is recorded when one was written in v6

## Boundaries

- Sibling epics own their own CRDs, tests, and docs

## References

- parent — _bmad-output/initiative-vault-config-operator/initiative-vault-config-operator.md, section Requirements

## Notes
- Retrospective: epic-hardening-webhooks-error-paths-credential-resolution-retrospective.md
