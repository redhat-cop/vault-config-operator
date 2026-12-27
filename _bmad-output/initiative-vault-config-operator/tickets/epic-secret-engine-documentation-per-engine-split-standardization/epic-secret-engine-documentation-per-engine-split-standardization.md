---
type: epic
title: Secret Engine Documentation — Per-Engine Split & Standardization
parent: initiative-vault-config-operator
covers: [R31, R34]
status: done
refined: true
risk: medium
---

# Secret Engine Documentation — Per-Engine Split & Standardization

## Description

Split `secret-engines.md` into per-engine files under `docs/secret-engines/`, create an index page, and standardize each engine doc to the template pattern. **Precondition:** Epic D1 must be complete (template defined).

## Outcome

Secret Engine Documentation — Per-Engine Split & Standardization is complete for vault-config-operator.

## Requirements

- R1 (parent R31): Split `auth-engines.md` into per-engine files under `docs/auth-engines/`
- R2 (parent R34): Standardize all secret engine docs (Database, PKI, RabbitMQ, GitHub, Quay, Kubernetes, Azure) to the template pattern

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
- Retrospective: epic-secret-engine-documentation-per-engine-split-standardization-retrospective.md
