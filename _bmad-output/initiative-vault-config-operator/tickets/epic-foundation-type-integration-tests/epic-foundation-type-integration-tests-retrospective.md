---
epic: epic-foundation-type-integration-tests
date: 2026-04-20
verdict: accepted
criteria: declared
headless: false
---

# Epic 3 Retrospective — Foundation Type Integration Tests

**Date:** 2026-04-20
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Amelia (Developer Agent)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 3: Foundation Type Integration Tests |
| Stories | 4 of 4 completed (100%) |
| Duration | ~2 days (April 18–19) |
| Scope | Create/delete lifecycle integration tests for 4 foundation types |
| Debug failures | 0 (cleanest epic yet — all 4 stories had clean first-pass implementations) |
| Code review findings | 8 patches across 4 stories (trending down: 2→3→2→1) |
| New infrastructure | 1 decoder method (`GetAuthEngineMountInstance`) |
| New test patterns | VaultEngineResource pattern (mount existence via sys/mounts\|sys/auth, accessor verification, tune config via json.Number) |
| Technical debt documented | 1 new (Policy `ConditionsAware` copy-paste bug), 3 additional types confirmed with extra-field drift (Story 7-4) |
| Regressions | 0 |
| Coverage delta | 38.0% → 38.8% |

### AI Models Used

| Story | Model |
|-------|-------|
| 3.1 — Policy Integration Tests | Claude Opus 4.6 |
| 3.2 — PasswordPolicy Integration Tests | Claude Opus 4.6 |
| 3.3 — SecretEngineMount Integration Tests | Claude Opus 4.6 |
| 3.4 — AuthEngineMount Integration Tests | Claude Opus 4.6 |

---

## Epic 2 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Fix `CreateOrUpdateConfig` dual bug in PKI engine | ❌ Not addressed (needs dedicated story before Epic 5) |
| AC#4 extra-field handling → Story 7-4 | ⏳ In backlog (3 more types confirmed with this pattern in Epic 3) |
| Add story spec rule: verify Go types for fields referenced in tasks | ✅ Applied — no type mismatch issues in Epic 3 |
| Add integration test infrastructure rule to project-context.md | ✅ Applied — no infrastructure surprises in Epic 3 |

Completed 2/4, in progress 1/4, not addressed 1/4. The unaddressed PKI bug remains the most important carry-forward — it must be resolved before Epic 5 (secret engine integration tests).

---

## Successes

1. **Cleanest epic yet** — Zero debug failures across all 4 stories. Every implementation was clean on the first pass. This is a direct result of mature story specs and established patterns.

2. **Pattern compounding across three epics** — Epic 1 established unit test patterns, Epic 2 established integration test patterns, Epic 3 scaled them to new types mechanically. Review patches trended down (2→3→2→1), confirming the dev agent was learning from prior stories within the epic.

3. **Both reconciler variants now covered** — VaultResource (Policy, PasswordPolicy) and VaultEngineResource (SecretEngineMount, AuthEngineMount). This is important because Epic 4's auth engine types build directly on the VaultEngineResource pattern from Stories 3.3–3.4.

4. **Minimal infrastructure churn** — Only 1 decoder method added (`GetAuthEngineMountInstance` in Story 3.4). All other decoder methods, controller registrations, and Vault auth roles already existed. The Epic 2 readiness assessment was accurate.

5. **Consistent model quality** — All 4 stories used Opus 4.6 exclusively. Combined with the Epic 2 retro recommendation to prefer Opus-class models, this produced uniformly clean implementations.

---

## Challenges

1. **Vault client `json.Number` type handling** — Stories 3.3 and 3.4 required `json.Number` type assertions for tune config TTL values (Vault returns integer seconds, not duration strings). This was a Vault Go client quirk that wasn't anticipated in story specs but was handled cleanly.

2. **Review findings concentrated on type safety** — 3 of 4 stories had unsafe `.(string)` type assertions that would panic on test failure instead of producing a helpful Gomega error. This is a recurring pattern the dev agent should internalize: always use checked type assertions in test code.

3. **No real blockers** — Honestly, Epic 3 was straightforward. The challenge shifts to Epic 4 where external service dependencies (LDAP, OIDC) introduce real infrastructure complexity.

---

## Key Insights

1. **When story specs are detailed and patterns are established, implementation becomes mechanical.** Epic 3 validated that the story spec + code review process is now mature for the "simple types" category. The challenge shifts to *new territory* in Epic 4.

2. **Review patch trend (2→3→2→1) suggests in-epic learning.** The dev agent applied lessons from earlier stories to later ones within the same epic. Story 3.4 had only 1 review finding — the lowest in project history.

3. **VaultEngineResource is fundamentally different from VaultResource.** The tune-only comparison, mount existence check via sys/mounts|sys/auth, accessor population in status, and json.Number TTL handling are all patterns that must carry forward to Epic 4's auth engine config/role types.

---

## Action Items

### Technical Debt

1. **Fix `CreateOrUpdateConfig` dual bug in PKI engine** (CARRIED from Epic 2)
   - Owner: Dev Agent (future story)
   - Priority: High — must be resolved before Epic 5
   - Status: Still unaddressed. Adding urgency: Epic 5 is 2 epics away.

2. **AC#4 extra-field handling → Story 7-4** (CARRIED from Epic 1)
   - Owner: Story 7-4 (Epic 7)
   - Priority: Medium — 3 additional types confirmed in Epic 3 (PasswordPolicy, SecretEngineMount tune, AuthEngineMount tune)
   - Status: Growing scope but properly deferred

3. **Policy `ConditionsAware` copy-paste bug** (NEW)
   - Owner: Future cleanup
   - Priority: Low — cosmetic, no functional impact
   - Description: `policy_types.go:37` has `var _ vaultutils.ConditionsAware = &PKISecretEngineRole{}` instead of `&Policy{}`

### Process Improvements

4. **Add checked type assertion rule to project-context.md**
   - Owner: Bob (Scrum Master)
   - Description: In test code, never use bare `.(string)` type assertions — always use the two-value form `val, ok := x.(string)` with `Expect(ok).To(BeTrue())` or Gomega's type assertion matchers
   - Success criteria: Rule added to Testing Rules section

### Team Agreements

- Continue using Opus 4.6 exclusively for integration test stories — validated across 9 consecutive stories (Epic 2 + Epic 3)
- Continue the code review process — 8 patches across 4 stories with zero false positives
- Story specs for types requiring external infrastructure must explicitly flag infrastructure scope (lesson applied from Epic 2, reinforced for Epic 4)

---

## Epic 4 Preparation

### Dependencies on Epic 3

- AuthEngineMount test pattern from Story 3.4 — Epic 4 builds auth engine configs/roles on top of auth mounts
- VaultEngineResource understanding from Stories 3.3–3.4 (tune config, accessor, json.Number TTL)
- Stable integration test infrastructure from Epic 2 Story 2.0

### Readiness Assessment

- Testing & Quality: All tests passing, zero regressions, coverage at 38.8%
- Technical Health: 1 carried bug (PKI), 1 carried debt (AC#4) — neither blocks Epic 4
- Unresolved Blockers: None

### Infrastructure Requirements by Story

| Story | External Dependency | Classification | Infrastructure Scope |
|-------|-------------------|----------------|---------------------|
| 4.1 — KubernetesAuthEngineConfig/Role | Kubernetes API (already in Kind) | Already available | Low — no new infra, but `PrepareInternalValues` does ServiceAccount JWT resolution |
| 4.2 — LDAPAuthEngineConfig/Group | LDAP server | Install in Kind | Medium — deploy OpenLDAP via Helm or manifests to Kind |
| 4.3 — JWTOIDCAuthEngineConfig/Role | OIDC provider | Install in Kind | High — deploy Keycloak via Keycloak Operator to Kind, configure realm/client |

### Epic 4 Infrastructure Decision: Keycloak for JWT/OIDC (Story 4.3)

Per Raffa's direction, Story 4.3 will use **Keycloak as a real OIDC provider** instead of a mock JWKS endpoint:

- Deploy Keycloak to Kind using the [Keycloak Operator](https://www.keycloak.org/operator/installation) (kubectl-based installation without OLM)
- Configure a Keycloak realm and client for Vault JWT/OIDC auth
- This follows the project's "install in Kind" philosophy and tests the actual JWT/OIDC flow end-to-end
- Story 4.3 spec must explicitly flag Keycloak deployment as infrastructure scope (similar to PostgreSQL in Story 2.4)

### Verdict

**Ready to proceed with Epic 4.** Story ordering should be 4.1 (simplest, no new infra) → 4.2 (LDAP infra) → 4.3 (Keycloak infra, most complex).

---

## Team Performance

Epic 3 delivered 4 stories covering create/delete lifecycle tests for all 4 foundation types in 2 days with zero debug failures and zero regressions. The epic confirmed that the story spec + code review + Opus 4.6 combination produces consistently clean implementations for well-understood type patterns. Both reconciler variants (VaultResource and VaultEngineResource) now have dedicated integration test coverage. The team is well-positioned for Epic 4, with the main challenge being the infrastructure complexity of LDAP and Keycloak deployments.
