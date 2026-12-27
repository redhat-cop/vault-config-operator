---
type: epic
title: Foundation Type Integration Tests
parent: initiative-vault-config-operator
covers: [R4, R5, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Foundation Type Integration Tests

## Description

Integration tests for the building-block types that other types depend on. These must be stable before testing engine-specific types.

## Outcome

Foundation Type Integration Tests is complete for vault-config-operator.

## Requirements

- R1 (parent R4): Integration tests for Policy and PasswordPolicy types (create, reconcile success, delete with Vault cleanup)
- R2 (parent R5): Integration tests for SecretEngineMount and AuthEngineMount types (create, reconcile success, delete with Vault cleanup)
- R3 (parent R18): All existing tests must continue to pass — zero regression
- R4 (parent R19): Integration tests must follow existing patterns (Ginkgo v2, `Eventually` polling, controllertestutils decoder)
- R5 (parent R20): New decoder methods must be added to `controllertestutils/decoder.go` for each newly tested type
- R6 (parent R21): Test YAML fixtures in `test/` directory for each new integration test
- R7 (parent R22): Unit tests must run without external dependencies (no Vault, no cluster)
- R8 (parent R23): Build tags: unit tests `//go:build !integration`, integration tests `//go:build integration`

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
- Retrospective: epic-foundation-type-integration-tests-retrospective.md
