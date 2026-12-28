---
epic: epic-medium-priority-missing-auth-methods-userpass-github-okta
date: 2026-08-18
verdict: accepted
criteria: declared
headless: false
---

# Epic 15 Retrospective — Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)

**Date:** 2026-08-18
**Epic:** 15 — Medium-Priority Missing Auth Methods (Userpass, GitHub, Okta)
**Stories:** 15.1, 15.2, 15.3

---

## Epic Summary

All three stories delivered 6 new CRDs (UserpassAuthEngineUser; GitHubAuthEngineConfig, TeamMap, UserMap; OktaAuthEngineConfig, Group) at 100% completion. Story 15.1 (Userpass) was the quality high-water mark: clean review, Kind lifecycle tests, `durationToSeconds()`, credential-defaulting that does not overwrite explicit keys. Story 15.2 (GitHub) followed the same TTL pattern but left the story file at `Status: review` with no Code Review Record. Story 15.3 (Okta) avoided the 14.2 credential-defaults bug, then reintroduced raw duration strings in `toMap()` — a pattern Epic 14 had already rejected.

This retrospective executed the prep work in-session (not as a follow-up list). TTL normalization, webhook philosophy, the AWS credential-defaults bug, story-file drift, and Epic 16 implementation notes are done.

## What Went Well

1. **100% delivery:** 3/3 stories done. 6 CRDs, docs, kustomize registration, main.go wiring.
2. **15.1 as the pattern to copy:** AppRole structure + AWS credential resolution + write-only password stripping + Kind install. Clean review (0 findings).
3. **14.2 credential-defaults lesson applied on new types:** Userpass and Okta defaulters set `PasswordKey` only when empty.
4. **GitHub `toMap()` correctness:** Conditional inclusion, `durationToSeconds()`, Team/User maps emit only `{"value": policies}` so Vault's extra `key` field is filtered.
5. **No shared-framework changes:** All work additive. CRD registration checklist followed.
6. **Integration-test classification honored:** Userpass = Install in Kind; GitHub/Okta = Skip (cloud).

## What Could Be Improved

1. **TTL pattern split inside the epic:** 15.1 and 15.2 used `durationToSeconds()`. 15.3 Okta emitted raw strings and deferred the finding as "pre-existing." That is how a known defect becomes a new type.
2. **Phase B story-file finalization still drifting:** 15.2 `Status: review` in the story file vs `done` in sprint-status. Fourth epic with this class of gap. `.cursor` create-story template was also corrupted (git commit text instead of markdown).
3. **Review findings recorded but not fixed (15.3):** The TTL defer was the same class of issue Epic 14 already actioned. Deferring it onto "older types" let it land in a new type.
4. **Epic 14 prep items were not executed last retro:** Three of four open items sat until this session. Mandate for this retro: do the work before closing.

## Key Decisions (Validated)

| # | Decision | Verdict | Rationale |
|---|----------|---------|-----------|
| 1 | No Userpass config CRD | Correct | Userpass has no config endpoint; mount is the config |
| 2 | Password / API token via `RootCredentialConfig` only | Correct | No inline secrets in CR spec |
| 3 | GitHub TeamMap + UserMap (not OrgMap) | Correct | Vault API is `map/teams` and `map/users`; org is a config field |
| 4 | Okta group `toMap()` omits `name` | Correct | Okta group read returns only `policies`; name is in the URL |
| 5 | GitHub/Okta Skip integration tests | Accepted | Cloud providers; unit tests are the quality gate |
| 6 | `durationToSeconds()` is mandatory for duration fields | Confirmed and enforced this session | Vault reads integer seconds as `json.Number` |

## Epic 14 Action Item Follow-Through

| # | Action | Status at start | This session |
|---|--------|-----------------|--------------|
| 1 | Propagate `durationToSeconds()` to older auth engine types | Open | **Done** — Kubernetes (json.Number on int TTLs), JWT/OIDC, GCP (incl. `max_jwt_exp`), LDAP, Azure, Cert, plus Okta 15.3 |
| 2 | Document strict webhook validation philosophy in project-context.md | Open | **Done** |
| 3 | Fix `bmad-epic-dev` epic-branch creation | Done last retro | Held |
| 4 | Address 14.2 credential defaults overwrite | Open | **Done** — `Default()` inspects the admission request and remaps only omitted keys |

## Action Items Completed This Session

These were executed during the retrospective, not queued.

| # | Action | Owner | Result |
|---|--------|-------|--------|
| 1 | Fix Okta 15.3 `toMap()` TTL fields via `durationToSeconds()` | Amelia (Developer) | Done |
| 2 | Propagate TTL normalization to Epic 14 named auth types | Amelia (Developer) | Done |
| 3 | Fix AWS Auth credential-key defaulting (omit vs explicit) | Amelia (Developer) | Done |
| 4 | Document webhook philosophy, duration mandate, credential defaulting in `project-context.md` | Charlie (Senior Dev) | Done |
| 5 | Set story 15.2 `Status: done` and add Code Review Record | Bob (Scrum Master) | Done |
| 6 | Annotate Epic 16 with TTL, Kerberos two-CRD config, credential defaulting, novelty risk | Alice (Product Owner) | Done |
| 7 | Add Novelty Risk + TTL rule to create-story template; restore corrupted `.cursor` template | Charlie (Senior Dev) | Done |
| 8 | `go test ./api/v1alpha1/` after the above | Dana (QA Engineer) | Pass |

## Remaining Open Items

| # | Action | Owner | Priority |
|---|--------|-------|----------|
| 1 | Phase B story-file finalization in the orchestrator — rules exist in `phase-logic.md` but still slip (15.2). Keep the blocking gate; do not mark sprint-status done unless the story file is already done. | Bob (Scrum Master) | P1 |
| 2 | Validation matrix as a formal story-spec requirement for multi-mode types | Amelia (Developer) | P2 |

## Technical Debt

### Closed this session
- Okta duration string vs Vault integer-seconds drift
- Auth-engine TTL string emissions on Kubernetes, JWT/OIDC, GCP, LDAP, Azure, Cert
- AWS Auth webhook overwriting explicit `username`/`password` keys
- Story 15.2 status drift
- Corrupted `.cursor` create-story template

### Still open (pre-existing, not Epic 15)
- Clear-to-default update path (cannot unset optional fields once set) — AppRole 14.1 finding, project-wide
- Secret watch predicates that hardcode credential keys — dismissed as matching GCP pattern; periodic reconcile covers rotation

## Process Issue Discovered

**Prep work from last retro was documented, not done.** Epic 14 closed with three open technical items that this epic then partially re-learned (Okta TTL). This retro's standing rule: if the item is required for the next epic, implement it before marking the retrospective done.

**Story template corruption:** `.cursor/skills/bmad-create-story/template.md` contained a git commit dump instead of the story template. Restored from the Claude/agents copies and aligned all three with Novelty Risk, TTL rule, and Code Review Record.

## Metrics

- **Stories completed:** 3/3 (100%)
- **Total new CRDs:** 6
- **Review:** 15.1 = clean; 15.2 = no record (now backfilled); 15.3 = 1 deferred finding (now fixed)
- **Review cap hits:** 0/3
- **Integration tests:** 1 story (Userpass Kind lifecycle), 2 skipped (GitHub, Okta)
- **Prep items executed in-session:** 8
- **Unit tests after prep:** `go test ./api/v1alpha1/` pass

## Next Epic Preview

**Epic 16:** Lower-Priority Missing Auth Methods (RADIUS, AliCloud, OCI, Kerberos, CF)

- 5 stories. Notes are now in `epics.md`.
- **Kerberos (16.4) is the novelty:** two Vault config paths (`config` + `config/ldap`) plus groups. That is **three** CRDs under the 1:1 VaultObject contract, not two. Story text originally listed Config + LDAPGroup only — corrected in the epic notes.
- RADIUS: classify Kind vs Skip before coding; credentials follow Userpass/Okta.
- AliCloud, OCI, CF: Skip integration tests; copy GitHub/Okta unit-test gate.
- TTL, webhook, and credential-defaulting rules are in `project-context.md` and the story template. No remaining blocking prep.

## Readiness Assessment

- **Testing & quality:** Userpass has Kind lifecycle coverage. GitHub/Okta rely on unit tests by policy. TTL comparison tests updated for the normalized types.
- **Deployment:** Not a production release epic; CRDs are additive on the epic branch.
- **Stakeholder acceptance:** Docs exist at `docs/auth-engines/{userpass,github,okta}.md`.
- **Technical health:** TTL split inside the epic is closed. AWS credential defaulting closed. Codebase is ready for Epic 16.
- **Unresolved blockers:** None for Epic 16 kickoff. Phase B story-file atomicity remains a process watch item.
