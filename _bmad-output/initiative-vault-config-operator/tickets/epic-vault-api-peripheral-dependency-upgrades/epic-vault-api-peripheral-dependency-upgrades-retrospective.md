---
epic: epic-vault-api-peripheral-dependency-upgrades
date: 2026-08-01
verdict: accepted
criteria: declared
headless: false
---

# Epic 9 Retrospective — Vault API + Peripheral Dependency Upgrades

**Date:** 2026-08-01
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Elena (Junior Dev), Amelia (Developer Agent), Paige (Technical Writer)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 9: Vault API + Peripheral Dependency Upgrades |
| Stories | 6 of 6 completed (100%) |
| Duration | 11 days (July 21 – August 1, 2026) |
| Story categories | 1 bug fix (9.0), 3 dependency upgrades (9.1, 9.2, 9.3), 1 evaluation + migration (9.4), 1 infrastructure upgrade (9.5) |
| Code review findings | 11 total (10 patched, 1 deferred) |
| Technical debt created | 0 new (1 pre-existing identified and tracked) |
| Production incidents | 0 |

### Version Upgrades Delivered

| Component | Before | After |
|-----------|--------|-------|
| vault/api | v1.14.0 | v1.23.0 |
| ginkgo | v2.27.4 | v2.32.0 |
| gomega | v1.39.0 | v1.42.1 |
| hcl/v2 | v2.21.0 | v2.24.0 |
| sprig/v3 | v3.2.3 | v3.3.0 |
| logr | v1.4.3 | v1.4.4 |
| Vault server (test infra) | 1.19.0 | 2.0.3 |
| Vault Helm chart | 0.30.0 | 0.34.0 |
| go-multierror | direct dep | removed (indirect-only via vault/api) |

### Also Fixed

- RabbitMQ vhost/vhostTopic multi-entry serialization bug (tracked since D3 retro)
- Makefile vault binary download now uses versioned path + symlink + `unzip -o`

### AI Models Used

| Story | Model |
|-------|-------|
| 9.0 — Fix RabbitMQ serialization bug | Opus 4.6 |
| 9.1 — Upgrade vault/api v1.14 → v1.23 | Opus 4.6 |
| 9.2 — Upgrade ginkgo/gomega | Opus 4.6 |
| 9.3 — Upgrade peripheral and security deps | Opus 4.6 |
| 9.4 — Evaluate and plan pkg/errors migration | Opus 4.6 |
| 9.5 — Upgrade Vault version in integration test infrastructure | Opus 4.6 |

---

## Epic 8 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Fix broken validating webhook markers in Policy and PasswordPolicy | ✅ Completed (during Epic 8 retro session) |
| Fix copy-pasted `authenginemountlog` logger in 3 webhook files | ✅ Completed (during Epic 8 retro session) |
| Document mount path composition convention in project-context.md | ✅ Completed (during Epic 8 retro session) |
| Prepend Story 9.0: Fix RabbitMQ serialization bug | ✅ Completed — Story 9.0 done |
| Update Epic 9 version targets in epics.md | ✅ Completed — all targets refreshed |

**Completed 5/5.** Perfect follow-through on Epic 8 retro commitments. Note: Items 1-3 were remediated immediately during the Epic 8 retro session but `deferred-work.md` was not updated to reflect the fixes — verified by source code inspection during this retro.

---

## Successes

1. **100% story completion with zero production incidents.** 6 stories in 11 days, upgrading 8 dependencies including a Vault major version jump (1.19→2.0.3), fixing a production bug, and removing an unmaintained dependency.

2. **Risk assessments consistently accurate.** Stories 9.1, 9.2, and 9.3 all predicted "no Go source code changes needed" — all three were correct. Zero false predictions across the dependency upgrade stories. The upfront analysis of transitive dependencies, behavioral changes, and API surface compatibility made execution trivial.

3. **Story intelligence chain at peak performance.** Every story explicitly referenced predecessor learnings. Story 9.5 cited 9.4, 9.3, 9.1, and Epic 8 lessons. Zero context was lost across the 11-day execution window.

4. **Just-in-time version audit validated for 4th consecutive epic.** Version targets were stale when audited in Epic 8's retro (Go 1.24 EOL, Vault 1.21 EOL). All Epic 9 targets were refreshed before work began. This practice is now a proven requirement.

5. **Smart scope correction in Story 9.4.** The epic described evaluating `pkg/errors` migration, but the story author discovered R1.3 had already removed it. Pivoted to evaluate `go-multierror` → `errors.Join` migration instead. Decision: migrate now (1 call site, 7 lines, 2 dependencies removed). Exemplary adaptive execution.

6. **Phase 1 test stabilization investment continued to pay off.** The Vault 2.0.3 major version jump in Story 9.5 required zero test code changes. The integration suite validated the entire operator against a major Vault release without modification.

7. **Anti-pattern prevention sections proved highly effective.** Every story had explicit "DO NOT" lists that prevented scope creep. No story accidentally upgraded something that was another story's responsibility.

8. **Perfect follow-through on Epic 8 retro (5/5 action items completed).** Demonstrates improving accountability and commitment tracking across epics.

9. **Code review continued as primary quality gate.** 11 findings across 6 stories — doc accuracy issues, scope decisions, test pattern corrections, and Makefile improvements. All caught before merge.

---

## Challenges

1. **RabbitMQ bug survived in production due to legacy test anti-pattern.** Story 9.0 exposed that the original RabbitMQ tests used the buggy `convertVhostsToJson()` to build expected values — literally testing `x == x`. Additionally, all test fixtures used single-entry configurations, so the multi-entry map reassignment bug was never exercised. The project rule ("never derive expected payloads from the code under test") existed since Epic 1 but was never retroactively enforced on pre-existing tests.

2. **Epic definitions drift from reality.** Story 9.4's premise was outdated — the epic described evaluating `pkg/errors` migration, but R1.3 had already removed it months earlier. Nobody refreshed the epic text when R1.3 completed. The story author caught it and pivoted gracefully, but this is a fragile safety net. Version targets were also stale (caught during Epic 8 retro) — 4th consecutive epic with drift.

3. **Helm in-place upgrade from Vault 1.x to 2.0 not supported.** Story 9.5's initial attempt to upgrade Vault via Helm chart upgrade with `--atomic` timed out and rolled back. Required clean uninstall + PVC deletion + fresh install. This is expected for integration test environments but not documented.

4. **Tracking artifacts drift from reality.** `deferred-work.md` still listed the webhook markers and logger fixes as open even though they were completed during the Epic 8 retro. Led to incorrect follow-through analysis until verified against source code during this retro.

5. **Pre-existing Makefile hygiene issue surfaced.** Story 9.5 hit a pre-existing bug where `LICENSE.txt` from the old Vault zip blocked re-extraction. Fixed in 9.5's review by switching to `unzip -o` and versioned binary path.

---

## Key Insights

1. **Dependency upgrade epics benefit from tight scoping, anti-pattern prevention sections, and batched execution.** Stories 9.1-9.3 followed identical patterns (go get + go mod tidy + go build + make test + make integration). This is a repeatable playbook for future dependency upgrade epics.

2. **Just-in-time version audits are now a 4x-validated formal requirement.** Every dependency upgrade epic since Epic 7.5 has had stale targets when audited. The practice works, but the underlying issue — planning artifacts drifting faster than they're updated — persists.

3. **Legacy test anti-patterns are silent until actively discovered.** The "no self-derived expectations" rule was effective for all new code, but pre-existing tests written before the rule were never swept. The RabbitMQ bug proves these silent violations can hide real production bugs.

4. **"Evaluate and decide" stories should have their premises re-verified at story creation time.** Story 9.4's success despite the stale premise was due to the story author's diligence, not the process. Building premise verification into the story creation workflow would make this systemic.

5. **Anti-pattern prevention sections in stories are a proven scope management tool.** Every Epic 9 story had explicit "DO NOT" lists. Zero scope creep incidents. Continue in all future stories.

---

## Action Items

### Process Improvements

1. **Clean up `deferred-work.md` — remove resolved items**
   - Owner: Bob (Scrum Master)
   - Deadline: Before Epic 10 kickoff
   - Success criteria: Items from "Deferred from: code review of 8-2" (webhook markers, copy-pasted loggers) removed since both were fixed during Epic 8 retro. All remaining items verified as still open.

2. **Verify epic definitions match reality before story creation**
   - Owner: Bob (Scrum Master) — embedded in story creation workflow
   - Deadline: Ongoing
   - Success criteria: Story creation process includes a step to re-verify the epic's premise against the current codebase. Prevents stale-premise issues like Story 9.4.

3. **Just-in-time version audits are a formal requirement**
   - Owner: Bob (Scrum Master)
   - Deadline: Ongoing — mandatory for every dependency upgrade epic
   - Success criteria: Version audit explicitly performed and documented before first story starts. 4th consecutive validation — no longer optional.

### Technical Debt (Tracked, Not Blocking)

1. **Legacy test anti-pattern audit — tests that derive expected values from code under test**
   - Owner: Dana (QA Engineer) / future story
   - Priority: Medium
   - Note: Not blocking Epic 10. Track as a candidate for a future test hardening pass. The project rule exists and is enforced for all new code; risk is limited to pre-Epic-1 test files.

### Documentation

1. **Document that Vault Helm in-place upgrade from 1.x to 2.0 is not supported in integration test environments**
   - Owner: Paige (Technical Writer)
   - Deadline: Before Epic 10
   - Success criteria: Comment added to `integration/vault-values.yaml` explaining that major Vault version upgrades require clean install (uninstall + delete PVC + fresh install)

### Team Agreements

- Just-in-time version audits are a **formal requirement** — 4th consecutive validation
- Anti-pattern prevention sections — proven practice, continue in all stories
- Story intelligence chain (dev notes cross-referencing predecessors) — core practice
- Code review remains the primary quality gate — 11 findings across 6 stories
- Stale artifact cleanup is part of retro closeout — `deferred-work.md`, epic definitions
- "Evaluate and decide" stories must re-verify premises at story creation time

---

## Epic 10 Preparation Tasks

### Critical Preparation (Must complete before epic starts)

- [ ] **Full version audit for Epic 10 tool targets** — Operator SDK (currently v1.42), Helm (currently v4), golangci-lint (currently v2), OPM (unspecified), kustomize (v5.4.3). All targets set April-July 2026 — refresh to latest stable.
  Owner: Bob (Scrum Master) — during first story creation

- [ ] **Review Kubebuilder go/v3 → go/v4 migration guide for updates** — check for changes since April 2026.
  Owner: Charlie (Senior Dev) / Winston (Architect)

- [ ] **Verify controller-runtime v0.24 metrics authn/authz capabilities** — validate Story 10.5 scope against actual API.
  Owner: Charlie (Senior Dev)

### Parallel Preparation (Can happen during early stories)

- [ ] **Clean up `deferred-work.md`** — remove resolved items, verify remaining.
  Owner: Bob (Scrum Master)

- [ ] **Add Vault upgrade note to integration docs** — comment in vault-values.yaml.
  Owner: Paige (Technical Writer)

---

## Readiness Assessment

| Area | Status |
|------|--------|
| Testing & Quality | ✅ Complete — all unit + integration tests pass against Vault 2.0.3 |
| Deployment | ✅ N/A — ships with next release tag |
| Stakeholder Acceptance | ✅ Internal dependency upgrade — no external gate |
| Technical Health | ✅ Improved — 1 bug fixed, 1 dependency removed, all deps current |
| Unresolved Blockers | ✅ None blocking |

---

## Team Performance

Epic 9 delivered 6 stories in 11 days, upgrading 8 dependencies including a Vault major version jump (1.19→2.0.3), fixing a production serialization bug (RabbitMQ multi-entry vhosts), and removing an unmaintained dependency (go-multierror). Zero production incidents. 11 code review findings, 10 patched. Perfect follow-through on Epic 8 retro commitments (5/5). The retrospective surfaced 5 key insights and 0 significant discoveries requiring epic updates. The team is well-positioned for Epic 10 (Operator SDK + Build Tooling Upgrades & Metrics Modernization) with a clean baseline and clear preparation plan.
