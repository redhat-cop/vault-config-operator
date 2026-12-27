---
type: epic
title: Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD)
parent: initiative-vault-config-operator
covers: [R64, R65, R66]
status: done
refined: true
risk: medium
---

# Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD)

## Description

Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD)

## Outcome

Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD) is complete for vault-config-operator.

## Requirements

- R1 (parent R64): Consul secret engine CRDs (config + role for dynamic ACL tokens)
- R2 (parent R65): GCP secret engine CRDs (config + role for service account keys and OAuth tokens)
- R3 (parent R66): LDAP/AD secret engine CRDs (config + static role + dynamic role + library set)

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
- Retrospective: epic-medium-priority-missing-secret-engines-consul-gcp-ldap-ad-retrospective.md
