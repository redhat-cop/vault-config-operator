---
type: epic
title: System Backend Configuration CRDs
parent: initiative-vault-config-operator
covers: [R87]
status: done
refined: true
risk: medium
---

# System Backend Configuration CRDs

## Description

**Scope:** 8 new CRDs covering configurable `/sys/` endpoints in OSS Vault, plus foundational observability for all Vault API traffic. Enterprise-only APIs are excluded. Plugin APIs (`/sys/plugins/*`) are excluded (operator cannot verify server-side binaries). **Framework:** All new CRDs use the existing `VaultObject` + `VaultEndpoint` + `VaultResource` generic reconciler. No framework changes needed for CRD stories. Story 17.0 adds metrics instrumentation to the shared Vault HTTP client layer. 

## Outcome

System Backend Configuration CRDs is complete for vault-config-operator.

## Requirements

- R1 (parent R87): System backend configuration CRDs covering configurable OSS Vault /sys/ endpoints, plus Vault API observability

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
