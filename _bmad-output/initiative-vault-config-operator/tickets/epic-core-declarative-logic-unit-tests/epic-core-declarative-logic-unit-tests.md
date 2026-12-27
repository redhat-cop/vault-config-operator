---
type: epic
title: Core Declarative Logic Unit Tests
parent: initiative-vault-config-operator
covers: [R1, R2, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Core Declarative Logic Unit Tests

## Description

Verify the correctness of the imperative-to-declarative bridge (`toMap` + `IsEquivalentToDesiredState`) for every CRD type — the most critical untested logic in the operator. These unit tests run without Vault or a cluster and catch field mapping bugs and comparison logic errors.

## Outcome

Core Declarative Logic Unit Tests is complete for vault-config-operator.

## Requirements

- R1 (parent R1): Unit tests for `IsEquivalentToDesiredState` on all 46 applicable CRD types, verifying correct declarative state comparison against Vault API responses
- R2 (parent R2): Unit tests for `toMap()` on all 46 applicable CRD types, verifying correct CRD field-to-Vault-API-key mapping (camelCase → snake_case)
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
- Retrospective: epic-core-declarative-logic-unit-tests-retrospective.md
