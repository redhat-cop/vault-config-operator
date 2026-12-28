---
type: epic
title: Vault API + Peripheral Dependency Upgrades
parent: initiative-vault-config-operator
covers: [R46, R47, R48, R49, R50, R58]
status: done
refined: true
risk: medium
---

# Vault API + Peripheral Dependency Upgrades

## Description

Upgrade vault/api, test dependencies, peripheral libraries, and security-sensitive indirect dependencies. These are lower-risk than the K8s stack upgrade and can be done independently. Prepended with a RabbitMQ serialization bug fix from the Epic 8 retrospective. (Targets updated 2026-07-20 during Epic 8 retrospective. Vault 1.21 reached EOL April 13, 2026 — retargeted to Vault 2.0.3. Test deps and peripheral deps refreshed to latest stable versions.)

## Outcome

Vault API + Peripheral Dependency Upgrades is complete for vault-config-operator.

## Requirements

- R1 (parent R46): Upgrade hashicorp/vault/api from v1.14.0 to v1.23.x
- R2 (parent R47): Upgrade test dependencies (ginkgo v2.19→v2.28, gomega v1.33→v1.39)
- R3 (parent R48): Upgrade peripheral dependencies (hcl/v2 v2.21→v2.24, sprig/v3 v3.2→v3.3, logr v1.4.2→v1.4.4)
- R4 (parent R49): Upgrade security-sensitive indirect dependencies (golang.org/x/crypto, golang.org/x/net)
- R5 (parent R50): Evaluate migration from archived `pkg/errors` to Go standard `fmt.Errorf` with `%w` wrapping
- R6 (parent R58): Upgrade Vault integration test infrastructure (Vault 1.19→1.21, chart version, vault-values.yaml images)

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
- Retrospective: epic-vault-api-peripheral-dependency-upgrades-retrospective.md
