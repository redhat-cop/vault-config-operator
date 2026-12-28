---
type: epic
title: CRD Field Annotation Refactor
parent: initiative-vault-config-operator
covers: [R25, R26, R27]
status: done
refined: true
risk: medium
---

# CRD Field Annotation Refactor

## Description

Refactor all CRD `*_types.go` files to comply with the CRD Field Default & Validation Rules codified in `project-context.md`. This epic addresses ~170 field annotation violations across 31 files, ensuring consistent defaulting semantics and stronger admission-time validation. **Precondition:** Phase 1 test stabilization (Epics 1-7) should be substantially complete, providing a safety net for CRD schema changes. **Key principles:** 1. Remove redundant `kubebuilder:default` for zero-value defaults

## Outcome

CRD Field Annotation Refactor is complete for vault-config-operator.

## Requirements

- R1 (parent R25): Epic 7.5 — Remove redundant zero-value `kubebuilder:default` markers; ensure `omitempty` on zero-default fields
- R2 (parent R26): Epic 7.5 — Remove `omitempty` from non-zero `kubebuilder:default` fields
- R3 (parent R27): Epic 7.5 — Add `Enum`, `Pattern`, `MinLength`/`MaxLength`, `Required` validation markers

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
