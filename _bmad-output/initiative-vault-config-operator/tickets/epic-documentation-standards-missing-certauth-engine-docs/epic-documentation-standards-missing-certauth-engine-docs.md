---
type: epic
title: Documentation Standards & Missing CertAuth Engine Docs
parent: initiative-vault-config-operator
covers: [R28, R30, R29, R31]
status: done
refined: true
risk: medium
---

# Documentation Standards & Missing CertAuth Engine Docs

## Description

Establish the documentation template, add the missing CertAuth docs, and fix quality issues. This epic is the foundation — all subsequent doc epics follow the pattern defined here. **Precondition:** None — can start as soon as Phase 1 is substantially complete.

## Outcome

Documentation Standards & Missing CertAuth Engine Docs is complete for vault-config-operator.

## Requirements

- R1 (parent R28): Create a documentation standard/template that all engine docs must follow (header, config CRD, role CRD, YAML examples, field descriptions, Vault CLI equivalent, credential resolution)
- R2 (parent R30): Fix broken markdown links and field naming inconsistencies (snake_case vs camelCase) across existing docs
- R3 (parent R29): Document the implemented but undocumented CertAuthEngineConfig and CertAuthEngineRole CRDs
- R4 (parent R31): Split `auth-engines.md` into per-engine files under `docs/auth-engines/`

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
- Retrospective: epic-documentation-standards-missing-certauth-engine-docs-retrospective.md
