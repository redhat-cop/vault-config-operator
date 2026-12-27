---
type: epic
title: Examples Directory Expansion
parent: initiative-vault-config-operator
covers: [R35, R36, R37]
status: done
refined: true
risk: medium
---

# Examples Directory Expansion

## Description

Create example YAML directories for each engine and additional end-to-end examples. The `docs/examples/` directory currently only has PostgreSQL examples. **Precondition:** Epics D2 and D3 should be complete (docs standardized, so examples align with docs).

## Outcome

Examples Directory Expansion is complete for vault-config-operator.

## Requirements

- R1 (parent R35): Create example YAML files for each auth engine under `docs/examples/`
- R2 (parent R36): Create example YAML files for each secret engine under `docs/examples/`
- R3 (parent R37): Create additional end-to-end examples beyond the existing PostgreSQL one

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
- Retrospective: epic-examples-directory-expansion-retrospective.md
