---
type: epic
title: Integration Test Update Scenarios
parent: initiative-vault-config-operator
covers: [R24, R3, R18, R19, R20, R21, R22, R23]
status: done
refined: true
risk: medium
---

# Integration Test Update Scenarios

## Description

Add Update scenarios to the 7 types that already have Create/Delete integration tests. This closes the critical gap where the `IsEquivalentToDesiredState` → conditional write flow has never been exercised end-to-end.

## Outcome

Integration Test Update Scenarios is complete for vault-config-operator.

## Requirements

- R1 (parent R24): Epic 2 — Stabilize integration test infrastructure (idempotent kind-setup, namespace handling, vendored ingress, configurable port)
- R2 (parent R3): Integration tests with Update scenarios (change spec field → reconcile → verify Vault state updated) for the 7 types that already have Create/Delete integration tests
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
- Retrospective: epic-integration-test-update-scenarios-retrospective.md
