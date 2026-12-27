---
epic: epic-hardening-webhooks-error-paths-credential-resolution
date: 2026-05-08
verdict: accepted
criteria: declared
headless: false
---

# Epic 7 Retrospective — Hardening: Webhooks, Error Paths & Credential Resolution

**Date:** 2026-05-08
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Amelia (Developer Agent)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 7: Hardening — Webhooks, Error Paths & Credential Resolution |
| Stories | 6 of 6 completed (100%) |
| Duration | ~3 days (May 6 – May 8, 2026) |
| Scope | Test refactoring, webhook validation, credential resolution unit tests, error paths, IsEquivalentToDesiredState audit, drift detection |
| Types hardened | 41 (IsEquivalentToDesiredState filter pattern) |
| Production code fixes | 2 (filterPayloadToDesiredKeys, PeriodicReconcilePredicate) |
| Debug failures | 6 total |
| Code review findings | 15 total |
| Lines refactored | ~1680 removed (Story 7.0 test dedup) |
| Coverage delta | api/v1alpha1: 16.9% → 25.5% (+8.6 pp); overall 53.7% → 54%+ |
| Integration test specs | 83 → 90 (+7 new specs) |

### AI Models Used

| Story | Model |
|-------|-------|
| 7.0 — Refactor RandomSecret Test Shared Fixtures | Claude Opus 4.6 |
| 7.1 — Webhook Validation Tests | Claude Opus 4.6 |
| 7.2 — PrepareInternalValues Unit Tests | Claude Opus 4.6 |
| 7.3 — Error Path Integration Tests | Claude Opus 4 |
| 7.4 — Audit & Harden IsEquivalentToDesiredState | Claude Opus 4.6 |
| 7.5 — Drift Detection Integration Tests | Claude Opus 4.6 |

---

## Epic 6 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Continue detailed dev notes in story specs | ✅ All 6 stories had comprehensive dev notes |
| PKI `CreateOrUpdateConfig` dual bug (CARRIED from Epic 2) | ❌ Not addressed — confirmed non-blocking |
| AC#4 extra-field handling → Story 7-4 (CARRIED from Epic 1) | ✅ **COMPLETED!** Story 7.4 fixed all 41 types with `filterPayloadToDesiredKeys` |
| Story 4.2 `omitempty` workaround revert | ⏳ In Epic 7.5 backlog (Story 7.5.1) |
| Continue Opus-class models | ✅ All 6 stories used Opus 4/4.6 |
| Continue code review process | ✅ Reviews on all 6 stories, 15 findings caught |
| Three-tier infrastructure classification | N/A — Epic 7 is hardening, not infrastructure tests |
| Story ordering by complexity/dependency | ✅ Followed exactly: 7.0→7.1→7.2→7.3→7.4→7.5 |

Completed 5/8, N/A 1/8, in-progress 1/8, not addressed 1/8.

---

## Successes

1. **Two genuine production bugs found and fixed.** Story 7.4's `filterPayloadToDesiredKeys` resolved a systemic bug where 41 types could enter unnecessary write loops when Vault returned extra metadata fields. Story 7.5 fixed `PeriodicReconcilePredicate.Update()` reading a stale cached `ReconcileInterval` instead of the dynamic `SyncPeriod`. Both bugs were latent — only discovered because of thorough integration testing.

2. **Longest-carried debt item resolved.** The AC#4 extra-field handling issue, tracked since Epic 1 (5 epics ago), was finally completed in Story 7.4. The fix is elegant — a 6-line helper function applied consistently to all types.

3. **Story 7.0 refactoring paid immediate dividends.** Extracting shared test helpers first (1680 lines removed, 52% reduction) provided `waitForReconcileSuccess`, `SetupKVv2Stack`, and fixture constants reused in Stories 7.3 and 7.5.

4. **Story 7.1: perfect execution.** Zero debug failures, zero review findings across 54 test cases covering 27 types. Table-driven webhook validation is a solved pattern.

5. **Coverage gains in api/v1alpha1.** The unit-test-focused stories (7.1, 7.2) grew api/v1alpha1 coverage by 8.6 percentage points (16.9% → 25.5%), covering webhook validation and credential resolution paths that had zero prior coverage.

6. **Phase 1 test stabilization complete.** With 90 integration specs, comprehensive unit coverage for all 46 types' `IsEquivalentToDesiredState`, webhook validation, credential resolution, error paths, and drift detection — the project has a robust safety net for all future changes.

---

## Challenges

1. **Review findings tripled (4 → 15).** The jump correlates with epic novelty — Epic 7 introduced new testing patterns (unit tests, error paths, production code fixes, drift detection) versus Epic 6's repetitive integration test pattern. Findings were concentrated in assertions that proved *something happened* rather than *the right thing happened*.

2. **Story 7.4 scope was massive.** 45 files modified, 41 types fixed, 48 existing tests updated. Compilation errors from incorrect struct field names required grepping actual type definitions. Integration test timeout required longer await.

3. **Assertion rigor gap.** Stories 7.3–7.5 shared a pattern: initial implementations used weak assertions (non-empty strings, ContainSubstring) rather than exact match or negative proofs. All caught in review and fixed, but the pattern suggests story specs should be more explicit about proof requirements.

4. **PKI dual bug still unaddressed.** Carried through 6 consecutive epics (2–7). Confirmed non-blocking but represents accumulated minor debt.

---

## Key Insights

1. **"Hardening" epics find real production bugs.** The test safety net investment pays for itself — two genuine bugs found that would have caused operator users unnecessary Vault writes and broken runtime drift detection interval changes.

2. **Review finding rate tracks novelty and complexity, not quality regression.** Epic 6 (repetitive pattern, 4 findings) vs Epic 7 (novel patterns + production fixes, 15 findings) confirms this. High finding count in complex epics is expected and healthy.

3. **Refactoring stories placed first in an epic deliver immediate reuse.** Story 7.0's shared helpers were used in 2 subsequent stories within the same epic, amplifying the refactoring's value.

4. **The `filterPayloadToDesiredKeys` pattern is the canonical approach.** Should be documented in project-context.md so new types follow it automatically without re-discovering the problem.

---

## Action Items

### Process Improvements

1. **Strengthen assertion rigor in story specs**
   - Owner: Bob (Scrum Master)
   - Description: Story specs should explicitly require exact match assertions and negative proofs (prove something did NOT happen). 10/15 review findings were assertion weakness.
   - Success criteria: Epic 7.5 review findings for assertion weakness ≤2

2. **Continue detailed dev notes in story specs**
   - Owner: Bob (Scrum Master)
   - Description: Maintained from Epic 6 — still the primary driver behind story execution quality
   - Success criteria: Maintained in all Epic 7.5 stories

### Technical Debt (Carried)

3. **PKI `CreateOrUpdateConfig` dual bug** (CARRIED from Epic 2)
   - Owner: Future epic (post-7.5)
   - Priority: Low — confirmed non-blocking through 7 epics

### Documentation

4. **Update project-context.md with `filterPayloadToDesiredKeys` as canonical pattern**
   - Owner: Amelia (Developer Agent)
   - Description: Reference the concrete helper function location in Vault API Gotchas section
   - Success criteria: New types follow the documented pattern

### Dismissed

- ~~Three-tier infrastructure classification~~ — Retired until expansion epics (8+)
- ~~AC#4 extra-field handling~~ — COMPLETED in Story 7.4. Retired.
- ~~ObservedGeneration baseline assertion~~ — Retired in Epic 6 retro, still retired

### Team Agreements

- Continue using Opus 4.6 for all stories — validated across 25 consecutive stories (Epics 2–7)
- Continue the code review process — finding rate reflects story complexity
- Story ordering by complexity/dependency remains effective
- Refactoring stories should be placed first in an epic

---

## Epic 7.5 Preparation

### Dependencies on Epic 7

None directly — but Epic 7's comprehensive test safety net (90 integration specs + unit coverage) makes CRD schema changes safe.

### Infrastructure Requirements

None. All stories modify `*_types.go` files and run `make manifests generate`.

### Key Differences from Epic 7

- Every story produces CRD schema changes (OpenAPI validation diff)
- `make manifests generate` required after each story
- Risk: changing field defaults could affect existing CRs in the wild
- Mitigation: 90 integration specs + unit tests catch reconciliation breakage

### Suggested Story Ordering

| Order | Story | Scope | Complexity |
|-------|-------|-------|------------|
| 1 | 7.5.1 | LDAP Auth Engine types (34 fields) | Medium — largest file, includes 4.2 revert |
| 2 | 7.5.2 | JWT/OIDC Auth Engine types (31 fields) | Medium — second-largest |
| 3 | 7.5.3 | Kubernetes Auth + Secret Engine types | Medium |
| 4 | 7.5.4 | Azure + GCP Auth/Secret Engine types | Medium |
| 5 | 7.5.5 | PKI Secret Engine types | Medium |
| 6 | 7.5.6 | Identity + remaining types | Medium |
| 7 | 7.5.7 | Validation marker sweep (Enum, Pattern, MinLength, MaxLength) | Low — additive only |

### Readiness Assessment

- Testing & Quality: 90 integration specs passing, api/v1alpha1 at 25.5% coverage
- Technical Health: Codebase stable, two production fixes shipped cleanly
- Infrastructure: None needed
- Unresolved Blockers: None

### Verdict

**Ready to proceed with Epic 7.5.** No prep work needed. Story ordering: 7.5.1 → 7.5.2 → ... → 7.5.7. Monitor Story 7.5.1 carefully as it includes the 4.2 `omitempty` revert.

---

## Team Performance

Epic 7 delivered 6 stories covering test refactoring (1680 lines removed), webhook validation (26 types), credential resolution unit tests (15 types, 37 test cases), error path integration (3 scenarios), production hardening (41 types fixed with `filterPayloadToDesiredKeys`), and drift detection validation (4 specs) — in ~3 days. Two genuine production bugs were discovered and fixed. The longest-carried debt item (AC#4, since Epic 1) was resolved. Phase 1 test stabilization is complete with 90 integration specs and comprehensive unit coverage. The team is well-positioned for Epic 7.5's CRD annotation refactor.
