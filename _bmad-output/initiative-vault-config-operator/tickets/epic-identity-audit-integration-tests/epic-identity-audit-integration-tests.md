---
type: epic
title: Identity & Audit Integration Tests
parent: initiative-vault-config-operator
covers: [R12, R13, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Identity & Audit Integration Tests

## Description

Integration test coverage for identity management and audit types.

## Outcome

Identity & Audit Integration Tests is complete for vault-config-operator.

## Requirements

- R1 (parent R12): Integration tests for Identity types — Group, GroupAlias, IdentityOIDCProvider, IdentityOIDCScope, IdentityOIDCClient, IdentityOIDCAssignment, IdentityTokenConfig, IdentityTokenKey, IdentityTokenRole
- R2 (parent R13): Integration tests for Audit types — Audit and AuditRequestHeader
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
- Retrospective: epic-identity-audit-integration-tests-retrospective.md
