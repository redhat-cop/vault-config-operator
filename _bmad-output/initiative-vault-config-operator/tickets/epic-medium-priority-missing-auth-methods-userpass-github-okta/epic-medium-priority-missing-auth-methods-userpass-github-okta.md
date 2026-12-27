---
type: epic
title: Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)
parent: initiative-vault-config-operator
covers: [R73, R74, R75]
status: done
refined: true
risk: medium
---

# Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)

## Description

Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)

## Outcome

Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta) is complete for vault-config-operator.

## Requirements

- R1 (parent R73): Userpass auth engine CRDs (config + user management)
- R2 (parent R74): GitHub auth engine CRDs (config + team/org mapping)
- R3 (parent R75): Okta auth engine CRDs (config + group mapping)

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
- Retrospective: epic-medium-priority-missing-auth-methods-userpass-github-okta-retrospective.md
