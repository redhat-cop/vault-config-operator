---
type: epic
title: High-Priority Missing Auth Methods (AppRole, AWS)
parent: initiative-vault-config-operator
covers: [R71, R72]
status: done
refined: true
risk: medium
---

# High-Priority Missing Auth Methods (AppRole, AWS)

## Description

High-Priority Missing Auth Methods (AppRole, AWS)

## Outcome

High-Priority Missing Auth Methods (AppRole, AWS) is complete for vault-config-operator.

## Requirements

- R1 (parent R71): AppRole auth engine CRDs (config + role + secret-id management)
- R2 (parent R72): AWS auth engine CRDs (config + role for IAM and EC2 auth types)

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
- Retrospective: epic-high-priority-missing-auth-methods-approle-aws-retrospective.md
