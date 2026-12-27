---
type: epic
title: Auth Engine Documentation — Per-Engine Split & Standardization
parent: initiative-vault-config-operator
covers: [R32, R33]
status: done
refined: true
risk: medium
---

# Auth Engine Documentation — Per-Engine Split & Standardization

## Description

Split `auth-engines.md` into per-engine files under `docs/auth-engines/`, create an index page, and standardize each engine doc to the template pattern from D1.1. **Precondition:** Epic D1 must be complete (template defined, CertAuth documented).

## Outcome

Auth Engine Documentation — Per-Engine Split & Standardization is complete for vault-config-operator.

## Requirements

- R1 (parent R32): Split `secret-engines.md` into per-engine files under `docs/secret-engines/`
- R2 (parent R33): Standardize all auth engine docs (Kubernetes, LDAP, JWT/OIDC, GCP, Azure, Cert) to the template pattern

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
- Retrospective: epic-auth-engine-documentation-per-engine-split-standardization-retrospective.md
