---
type: epic
title: Lower-Priority Missing Auth Methods (RADIUS, AliCloud, OCI, Kerberos, CF)
parent: initiative-vault-config-operator
covers: [R76, R77, R78, R79, R80]
status: done
refined: true
risk: medium
---

# Lower-Priority Missing Auth Methods (RADIUS, AliCloud, OCI, Kerberos, CF)

## Description

**Epic 15 retrospective — mandatory implementation notes for every story in this epic:** - **TTL/`toMap()`:** All duration fields Vault returns as integer seconds MUST use `durationToSeconds()` (string specs) or `json.Number` (integer specs). Do not copy Okta's original raw-string pattern — that was a defect, corrected during the Epic 15 retro. - **Credential key defaulting:** If a type remaps `RootCredentialConfig` keys, default only keys omitted from the admission request. Preserve explicit `u

## Outcome

Lower-Priority Missing Auth Methods (RADIUS, AliCloud, OCI, Kerberos, CF) is complete for vault-config-operator.

## Requirements

- R1 (parent R76): RADIUS auth engine CRDs (config + user mapping)
- R2 (parent R77): AliCloud auth engine CRDs (config + role)
- R3 (parent R78): OCI auth engine CRDs (config + role)
- R4 (parent R79): Kerberos auth engine CRDs (config + SPNEGO setup)
- R5 (parent R80): Cloud Foundry auth engine CRDs (config + role)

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
- Retrospective: epic-lower-priority-missing-auth-methods-radius-alicloud-oci-kerberos-cf-retrospective.md
