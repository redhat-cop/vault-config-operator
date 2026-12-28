---
epic: epic-integration-test-update-scenarios
date: 2026-04-17
verdict: accepted
criteria: declared
headless: false
---

# Epic 2 Retrospective — Integration Test Update Scenarios

**Date:** 2026-04-17
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Amelia (Developer Agent)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 2: Integration Test Update Scenarios |
| Stories | 5 of 5 completed (100%) |
| Duration | ~4 days (April 14–17) |
| Scope | Update scenario integration tests for 7 CRD types across 5 stories |
| Real bugs found & fixed | 2 (hclsimple.Decode filename, vaultAddress stale reference) |
| Pre-existing bugs fixed | 1 (swapped TTL expectations in KubernetesSecretEngineRole) |
| Code review findings | 14 patches across 4 stories, 7 deferred, 2 dismissed |
| New infrastructure | PostgreSQL in Kind, deploy-postgresql Makefile target |
| New test pattern | Get → Update → Poll Vault → Verify ObservedGeneration |
| Technical debt documented | 1 new (CreateOrUpdateConfig URLs→CRL bug), 1 carried (AC#4 deferred to 7-4) |
| Regressions | 0 |

### AI Models Used

| Story | Model |
|-------|-------|
| 2.0 — Stabilize Integration Test Infrastructure | Claude Opus 4.6 |
| 2.1 — VaultSecret Update Tests | Claude Opus 4 |
| 2.2 — RandomSecret Update Tests | Claude Opus 4.6 |
| 2.3 — Entity/EntityAlias Update Tests | Claude Sonnet 4.5 |
| 2.4 — PKI/DatabaseSecretEngineStaticRole Update Tests | Claude Opus 4 |

---

## Epic 1 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Added testing rules to `project-context.md` (payload construction, negative tests) | ✅ Done |
| GroupAlias `fmt.Print` debug statements | ✅ Resolved (before Epic 2) |
| KubernetesSecretEngineRole field mapping swap | ✅ Resolved (before Epic 2) |
| AC#4 extra-field handling → Story 7-4 | ⏳ Properly deferred (still in backlog) |

All 4 commitments from the Epic 1 retro were completed or properly tracked. The testing rules added to `project-context.md` directly guided how update test patterns were built in Epic 2.

---

## Successes

1. **Pattern-first investment paid off again** — Story 2.1 established the update test pattern (Get → Update → Poll Vault → Verify ObservedGeneration), and Stories 2.2–2.4 scaled it across 4 fundamentally different reconcile mechanisms (VaultSecret's `shouldSync`, RandomSecret's refresh guard, Entity's standard `VaultResource`, PKI's `VaultPKIEngineResource`) without reinventing the wheel.

2. **Story 2.0 as a force multiplier** — Investing in idempotent infrastructure before any test stories meant zero flakiness from re-runs across the entire epic. Vendored ingress-nginx, namespace create-or-get, configurable ports — all compound benefits.

3. **Real bugs found through end-to-end coverage** — The `hclsimple.Decode` filename bug (Story 2.2), the `vaultAddress` stale reference bug (Story 2.0), and the pre-existing swapped TTL assertions (Story 2.1) were all latent production defects that no prior testing had caught. The `hclsimple.Decode` bug meant inline password policies were entirely non-functional — the feature was dead code in production.

4. **Code review remained a strong quality backstop** — 14 patches across 4 stories, all substantive (type safety, assertion completeness, verification correctness). Zero nitpicks. Every major issue was caught in review, not at runtime.

5. **Full follow-through on Epic 1 action items** — 4 for 4 on commitments from the previous retrospective.

---

## Challenges

1. **Story 2.4 scope underestimation** — DatabaseSecretEngineStaticRole required new infrastructure (PostgreSQL deployed to Kind via Bitnami Helm chart) that wasn't anticipated in the epic definition. The existing integration test file set up all database engine infrastructure but never actually created a static role. The story was really "build infrastructure + create test + update test," not just "add update scenario."

2. **Model quality variance** — Story 2.3 (Sonnet 4.5) had the highest review finding count (5 patches, 7 deferred) compared to Opus-implemented stories. Bare type assertions that would panic, incomplete assertion coverage, and defensive coding gaps were the main delta.

3. **CreateOrUpdateConfig dual bug in PKI engine** — Discovered during Story 2.4 analysis. Two bugs in `vautlpkiengineobject.go:105-118`: (a) write path hardcoded to `GetConfigCrlPath()` instead of using the `configPath` parameter — URL config writes go to the CRL path; (b) `IsEquivalentToDesiredState` compares URL/CRL config payload against `PKICommon.toMap()` (CA generation payload) — completely different field sets, always returns false, causing unconditional writes every reconcile. Documented and deferred.

4. **Type system surprises in story specs** — Story 2.4's `MaxTTL` was specified as `string` ("4380h") in the tasks but the actual Go type is `metav1.Duration`, causing a build error during implementation.

---

## Key Insights

1. **Update tests are the highest-value integration tests** — They exercise code paths that create/delete tests never touch, and they found 3 real bugs in 5 stories. The `hclsimple.Decode` bug was a complete feature breakage that had shipped to production undetected.

2. **Infrastructure scope must be called out explicitly in planning** — When a "test story" requires deploying a new service to Kind, that's infrastructure work that should be flagged in the story definition, not discovered during implementation.

3. **Model selection matters for complex types** — Identity system types with nested `interface{}` maps and Vault-specific response shapes benefit from stronger models. This should inform story assignment.

---

## Action Items

### Technical Debt

1. **Fix `CreateOrUpdateConfig` dual bug in PKI engine**
   - Owner: Dev Agent (future story)
   - Priority: High — affects any user changing PKI URL config after initial creation
   - Description: Two bugs in `vautlpkiengineobject.go:105-118`: (a) write path hardcoded to CRL instead of using `configPath` parameter, (b) `IsEquivalentToDesiredState` compares URL/CRL config payload against CA generation payload (always returns false)
   - Recommendation: File as a dedicated bug fix story in Epic 7 alongside Story 7-4, or as a standalone fix. Must be resolved before Epic 5 (secret engine types).
   - Success criteria: URL config writes go to `{path}/config/urls`, CRL config writes go to `{path}/config/crl`, equivalence check uses correct per-config comparison

2. **AC#4 extra-field handling inconsistency** (carried from Epic 1)
   - Owner: Story 7-4 (Epic 7)
   - Priority: Medium — causes unnecessary Vault writes on every reconcile for ~38 types
   - Status: Properly deferred, no change needed

### Process Improvements

3. **Add story spec rule: verify Go types for fields referenced in tasks**
   - Owner: Bob (Scrum Master)
   - Description: Story specs that reference specific field updates should include the Go type to prevent build errors during implementation
   - Success criteria: Note added to create-story workflow or project-context.md

4. **Add integration test infrastructure rule to `project-context.md`**
   - Owner: Bob (Scrum Master)
   - Description: Document that stories requiring deployment of new services to Kind must flag this as infrastructure scope in the story definition
   - Success criteria: Rule added to project-context.md under Testing Rules

### Team Agreements

- Prefer Opus-class models for stories involving Vault identity types or complex type assertions
- Continue the code review process as-is — 14 patches across 4 stories with zero false positives validates the approach
- Update test pattern established in Epic 2 (Get → Update → Poll → Verify ObservedGeneration) is the canonical reference for all future update integration tests

---

## Epic 3 Preparation

### Dependencies on Epic 2

- Stable integration test infrastructure from Story 2.0 (idempotent Kind, namespace handling, vendored manifests)
- Established test patterns from Stories 2.1–2.4 (though Epic 3 only needs create/delete, not update)
- Decoder methods and fixtures largely exist for foundation types

### Readiness Assessment

- Testing & Quality: All tests passing, zero regressions
- Technical Health: 1 new bug documented (PKI), 1 carried (AC#4) — neither blocks Epic 3
- Unresolved Blockers: None
- Verdict: **Ready to proceed with Epic 3**

### Notes

- Epic 3 scope is simpler than Epic 2: create/delete lifecycle tests for 4 foundation types (Policy, PasswordPolicy, SecretEngineMount, AuthEngineMount)
- No update scenarios needed
- Story 3.4 (AuthEngineMount) may need a `GetAuthEngineMountInstance` decoder method and new test fixture — verify at story creation time
- PKI CreateOrUpdateConfig bug should be resolved before Epic 5 (secret engine integration tests)

---

## Team Performance

Epic 2 delivered 5 stories covering update scenarios for 7 CRD types in 4 days with zero regressions. The epic found and fixed 3 real production bugs, established the canonical update test pattern for the project, expanded test infrastructure with PostgreSQL in Kind, and maintained 100% follow-through on Epic 1 retrospective commitments. The team is well-positioned for Epic 3.
