---
epic: epic-medium-priority-missing-secret-engines-consul-gcp-ldap-ad
date: 2026-08-10
verdict: accepted
criteria: declared
headless: false
---

# Epic 12 Retrospective — Medium-Priority Missing Secret Engines (Consul, GCP, LDAP/AD)

**Date:** 2026-08-10
**Epic:** 12 — Consul, GCP, and LDAP/AD Secret Engine CRDs
**Stories:** 12.1, 12.2, 12.3

---

## Epic Summary

All three stories delivered successfully. The Consul story (12.1) sailed through with a clean review. The GCP story (12.2) required 3 review iterations due to format-mismatch complexities (HCL/JSON bindings, token scope ordering). The LDAP story (12.3) implemented a full integration test with OpenLDAP deployed in the Kind cluster.

## What Went Well

1. **Epic 11 retro action items were all applied:** Shared framework protection, CRD registration checklist, spec.name immutability rule, and json.Number rule all held throughout Epic 12.
2. **Clean review for 12.1 (Consul):** Demonstrates that the patterns are well-established — routine CRD types pass review on first try.
3. **Git worktrees used for isolation:** All three stories were developed in dedicated worktrees, preventing cross-contamination.
4. **Integration test for LDAP:** Successfully deployed OpenLDAP in the Kind cluster and validated the full lifecycle (config, static-role, dynamic-role creation/update/deletion).
5. **`make manifests` properly handled:** Unlike Epic 11, all generated files were correctly produced and committed without global side-effects.

## What Could Be Improved

1. **Story file status not updated to "done":** Stories 12.2 and 12.3 had their story files left in "review"/"in-progress" state while sprint-status.yaml correctly showed "done." This is exactly the drift the new blocking gate prevents.
2. **Review findings marked open but code already fixed:** The normalizeBindingsForComparison, sortAnyStringSlice, and durationToSeconds fixes were all implemented in the code but the review checkboxes in story files weren't ticked. Creates confusion during retrospective.
3. **HCL bindings remain a graceful-fallback edge case:** If bindings are written in HCL format and the HCL parsing fails, the field is excluded from comparison entirely. This means HCL bindings changes won't propagate until manually reconciled. Acceptable trade-off for now.

## Key Decisions

- **PasswordKey default:** Leave the current webhook-based approach (GCP overrides "password" → "credentials") rather than refactoring the shared RootCredentialConfig struct. The global default affects too many CRDs to change safely.
- **Normalization in toMap():** Adopted as the standard approach for Vault format mismatches — convert CRD data to Vault's read format so IsEquivalentToDesiredState gets apples-to-apples comparison.

## Action Items Applied This Session

| # | Action | Owner | Status |
|---|--------|-------|--------|
| 1 | Add `toMap()` normalization rule to project-context.md | Amelia | Done |
| 2 | 5-iteration review cap → halt & escalate to user | Bob (Workflow) | Done |
| 3 | Sprint-status/story-file atomicity guard | Bob (Workflow) | Done |
| 4 | Final consistency check as blocking gate | Bob (Workflow) | Done |
| 5 | Update story 12.2 and 12.3 file statuses to "done" | Amelia | Done |

## Technical Debt Resolved

- **GCP bindings normalization** — `normalizeBindingsForComparison()` handles JSON→map and HCL→map parsing with sorted role arrays (already in code)
- **GCP token_scopes ordering** — `sortAnyStringSlice()` applied to both desired and payload (already in code)
- **LDAP dynamic role TTL** — `durationToSeconds()` used for default_ttl and max_ttl (already in code)

## Metrics

- **Stories completed:** 3/3
- **Total review iterations:** 1 (Consul) + 3 (GCP) + 2 (LDAP) = 6
- **Integration tests added:** 1 (LDAP full lifecycle)
- **Worktrees used:** Yes, all stories

## Next Epic Preview

**Epic 13:** Lower-Priority Missing Secret Engines (Nomad, TOTP, MongoDB Atlas, Terraform Cloud)
- 4 stories, all following the established CRD pattern
- Nomad and MongoDB Atlas have well-documented Vault APIs
- TOTP is simpler (single key CRD, no roles)
- Terraform Cloud may need special handling for workspace tokens

**Preparation needed:** Review Vault API docs for each engine; verify if any require special auth or mount options beyond the standard pattern.
