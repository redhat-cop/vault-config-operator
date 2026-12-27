---
type: epic
title: High-Priority Missing Secret Engines (AWS, Transit, SSH)
parent: initiative-vault-config-operator
covers: [R61, R62, R63]
status: done
refined: true
risk: medium
---

# High-Priority Missing Secret Engines (AWS, Transit, SSH)

## Description

Implement the three most requested missing secret engines. Each follows the established pattern: types, controller, webhook, tests, test fixtures, decoder.

## Outcome

High-Priority Missing Secret Engines (AWS, Transit, SSH) is complete for vault-config-operator.

## Requirements

- R1 (parent R61): AWS secret engine CRDs (config + role for IAM users, STS assumed roles, federation tokens)
- R2 (parent R62): Transit secret engine CRDs (config + key management + encryption/decryption operations)
- R3 (parent R63): SSH secret engine CRDs (config + role for signed keys and OTP)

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
- Retrospective: epic-high-priority-missing-secret-engines-aws-transit-ssh-retrospective.md
