---
type: epic
title: Secret Engine Integration Tests
parent: initiative-vault-config-operator
covers: [R6, R10, R11, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Secret Engine Integration Tests

## Description

Full integration test coverage for all secret engine types.

## Outcome

Secret Engine Integration Tests is complete for vault-config-operator.

## Requirements

- R1 (parent R6): Integration tests for DatabaseSecretEngineConfig and DatabaseSecretEngineRole (create, reconcile success, delete, credential resolution)
- R2 (parent R10): Integration tests for RabbitMQ secret engine types — RabbitMQSecretEngineConfig and RabbitMQSecretEngineRole
- R3 (parent R11): Integration tests for remaining secret engines — GitHubSecretEngineConfig/Role, AzureSecretEngineConfig/Role, QuaySecretEngineConfig/Role/StaticRole, KubernetesSecretEngineConfig/Role
- R4 (parent R18): All existing tests must continue to pass — zero regression
- R5 (parent R19): Integration tests must follow existing patterns (Ginkgo v2, `Eventually` polling, controllertestutils decoder)
- R6 (parent R20): New decoder methods must be added to `controllertestutils/decoder.go` for each newly tested type
- R7 (parent R21): Test YAML fixtures in `test/` directory for each new integration test
- R8 (parent R22): Unit tests must run without external dependencies (no Vault, no cluster)
- R9 (parent R23): Build tags: unit tests `//go:build !integration`, integration tests `//go:build integration`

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
- Retrospective: epic-secret-engine-integration-tests-retrospective.md
