---
epic: epic-operator-sdk-build-tooling-upgrades-metrics-modernization
date: 2026-08-04
verdict: accepted
criteria: declared
headless: false
---

# Epic 10 Retrospective — Operator SDK + Build Tooling Upgrades & Metrics Modernization

**Date:** 2026-08-04
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Elena (Junior Dev), Amelia (Developer Agent), Paige (Technical Writer)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 10: Operator SDK + Build Tooling Upgrades & Metrics Modernization |
| Stories | 9 of 9 completed (100%) |
| Story categories | 1 layout migration (10.0), 1 syntax migration (10.0a), 4 tool upgrades (10.1–10.4), 2 architecture changes (10.5–10.6), 1 validation (10.7) |
| Code review findings | 14 total (12 patched, 2 accepted as decisions) |
| Technical debt created | 2 new (1 resolved during retro, 1 auto-resolving upstream) |
| Production incidents | 0 |

### Version Upgrades Delivered

| Component | Before | After |
|-----------|--------|-------|
| Kubebuilder layout | go/v3 | go/v4 |
| Operator SDK | v1.31.0 | v1.42.3 |
| Helm | v3.11.0 | v4.2.3 |
| golangci-lint | v1.64.8 | v2.12.2 |
| OPM | v1.23.0 | v1.73.0 |
| Kustomize (syntax) | v3 | v5 |
| Kustomize (tool) | v5.4.3 | v5.8.1 |
| cert-manager (helmchart-test) | v1.7.1 | v1.21.1 |
| kube-rbac-proxy | present (sidecar) | **removed** |

### Also Delivered

- First-ever committed `.golangci.yml` configuration for the project
- Controller-runtime native metrics authn/authz replacing kube-rbac-proxy sidecar
- Helm chart `metricsSecure` conditional support (secure/insecure metrics toggle)
- Podman/Kind `helmchart-test` fix — conditional `kind load` by container runtime
- `OPM_VERSION` variable (was previously hardcoded in curl URL)

### AI Models Used

| Story | Dev Model | Review Model |
|-------|-----------|--------------|
| 10.0 — Migrate project layout go/v3 → go/v4 | Opus 4.6 | gpt-5.4-medium |
| 10.0a — Kustomize v3 → v5 syntax migration | Opus 4.6 | gpt-5.4-medium |
| 10.1 — Upgrade Operator SDK v1.31 → v1.42.3 | Opus 4.6 | gpt-5.4-medium |
| 10.2 — Upgrade Helm v3.11 → v4.2.3 | Opus 4.6 | gpt-5.4-medium |
| 10.3 — Upgrade golangci-lint v1.64 → v2.12.2 | Opus 4.6 | gpt-5.4-medium |
| 10.4 — Upgrade OPM v1.23 → v1.73.0, Kustomize v5.4.3 → v5.8.1 | Opus 4.6 | gpt-5.4-medium |
| 10.5 — Remove kube-rbac-proxy, enable authn/authz | Opus 4.6 | gpt-5.4-medium |
| 10.6 — Helm chart kube-rbac-proxy removal + metrics rearchitecture | Opus 4.6 | gpt-5.4-medium |
| 10.7 — CI pipeline adaptation and end-to-end validation | Opus 4.6 | gpt-5.4-medium |

---

## Epic 9 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Clean up `deferred-work.md` — remove resolved items | ✅ Completed (during this retro — 4 items verified as resolved, marked with timestamps) |
| Verify epic definitions match reality before story creation | ✅ Ongoing — no stale premises encountered in Epic 10 |
| Just-in-time version audits are a formal requirement | ✅ Applied — all version targets refreshed before first story |
| Legacy test anti-pattern audit | ✅ Completed (during this retro — full sweep of 39 test files, zero remaining instances of self-derived expectations) |
| Document Vault Helm in-place upgrade note | ✅ Completed (during this retro — warning comment added to `integration/vault-values.yaml`) |

**Completed 5/5.** Perfect follow-through for second consecutive epic. Items 1, 4, and 5 were resolved during this retrospective session rather than between epics, but all are now verified complete.

---

## Successes

1. **100% story completion with zero production incidents — second consecutive epic.** 9 stories completing 6 major tool upgrades plus a full metrics architecture change. The toolchain is now fully modernized.

2. **kube-rbac-proxy removal achieved cleanly.** Stories 10.5 and 10.6 removed a long-standing external dependency (kube-rbac-proxy sidecar) and replaced it with controller-runtime's built-in `WithAuthenticationAndAuthorization`. This is a significant architectural improvement — fewer moving parts, native integration, and the sidecar pattern is eliminated.

3. **Code review quality remained high with the new gpt-5.4-medium reviewer.** 14 findings across 9 stories. Notable catches: 107 broken fixture paths in 10.0 (import depth change), 4 missed `patchesJson6902` files in 10.0a, `metricsSecure` end-to-end wiring gap in 10.6. All real issues, all caught before merge.

4. **Kustomize v3→v5 syntax migration was the most technically complex story and executed flawlessly.** The `vars:` → `replacements:` migration for ServiceMonitor and Certificate manifests required deep understanding of delimiter-based field path selectors. Zero deprecated-syntax warnings achieved.

5. **Just-in-time version audit validated for 5th consecutive epic.** All version targets were refreshed before work began. No stale targets encountered. This practice is now deeply embedded.

6. **Anti-pattern prevention sections continued to prevent scope creep.** Every story had explicit "DO NOT" lists. Zero scope creep incidents. Combined with the story intelligence chain (dev notes cross-referencing predecessors), this is a proven methodology.

7. **Perfect Epic 9 retro follow-through (5/5).** Second consecutive epic with complete action item completion, reinforcing the accountability culture.

8. **golangci-lint v2 migration produced lasting infrastructure.** Created the project's first committed `.golangci.yml`, triaged all 55 findings, and established a clean lint baseline. This investment pays forward to all future development.

---

## Challenges

1. **Podman/Kind incompatibility blocked `make helmchart-test`.** Story 10.2 discovered that `kind load docker-image` requires the Docker daemon, which Podman doesn't provide. The failure was pre-existing (confirmed identical behavior on unmodified code) but was first surfaced when Story 10.2 tried to run helmchart-test with Helm 4. **Resolved during this retro** — added conditional logic to use `kind load image-archive` with Podman.

2. **GOTOOLCHAIN workaround needed for golangci-lint v2.** Upstream staticcheck is incompatible with Go 1.27rc2, requiring `GOTOOLCHAIN=go1.26.4` pinning in the `make lint` target. This is a known upstream issue that will auto-resolve when staticcheck releases a Go 1.27-compatible version. **No action needed** — monitoring for upstream fix.

3. **Story 10.0's import-path migration broke 107 integration test fixture paths.** The `internal/controller/` depth change meant `../test/` fixture references needed `../../test/`. This was caught in review but highlights the fragility of relative path references in Go test fixtures.

4. **Story 10.0a required two review cycles.** The initial submission missed 4 `patchesJson6902:` files in `config/` that also needed v5 syntax migration. The reviewer caught them, but the pattern suggests that Kustomize deprecation sweeps need an explicit discovery step (grep for all deprecated keywords) rather than relying on manual file enumeration.

5. **Story 10.5 uncovered a latent namespace-transformation bug.** `config/rbac/kustomization.yaml` had `service_account.yaml` commented out, which silently prevented kustomize from transforming `namespace: system` in role bindings. This pre-existing issue only surfaced when the metrics RBAC files were added. Fixed as part of the migration.

6. **Integration test environment shows Vault auth token staleness.** `make integration` showed 6 failures — all "permission denied" timeouts from Vault kubernetes auth. These are pre-existing (documented in Story 10.0's dev notes) and caused by stale auth tokens in long-running Kind clusters. Not an Epic 10 regression.

---

## Key Insights

1. **Tool upgrade epics benefit from strict ordering: layout → syntax → tools → architecture → validation.** Epic 10's story sequence (10.0 layout, 10.0a syntax, 10.1-10.4 tools, 10.5-10.6 architecture, 10.7 validation) ensured each change built on a stable foundation. Attempting the kube-rbac-proxy removal before the kustomize syntax migration would have created conflicts.

2. **Architecture changes (10.5, 10.6) are fundamentally different from version bumps.** The tool upgrade stories (10.1-10.4) followed a repeatable pattern (version variable + download + verify). The architecture stories required understanding component interactions end-to-end. Review findings concentrated in these stories (3 of 14 findings in 10.5-10.6).

3. **Deprecated-syntax discovery should be grep-driven, not file-enumeration-driven.** Story 10.0a's review caught missed files because the developer enumerated known files instead of grepping for deprecated keywords. Future migration stories should include a "grep for all deprecated patterns" step.

4. **The dual-model approach (Opus 4.6 dev / gpt-5.4-medium review) continues to work well.** Review model caught substantive issues in 7 of 9 stories. The cross-model review provides genuine independent verification rather than rubber-stamping.

5. **Pre-existing infrastructure issues surface during migration stories.** Both the Podman/Kind incompatibility (10.2) and the kustomize namespace-transformation bug (10.5) were latent issues that only appeared because the migration changed the code path. Migration epics are effective at flushing out hidden technical debt.

---

## Action Items

### Process Improvements

1. **Continue just-in-time version audits — 5th consecutive validation**
   - Owner: Bob (Scrum Master) — embedded in story creation workflow
   - Deadline: Ongoing — mandatory for every dependency upgrade epic
   - Success criteria: Version audit performed and documented before first story

2. **Add grep-based deprecated-syntax discovery step to migration stories**
   - Owner: Bob (Scrum Master) — add to story template for migration-type stories
   - Deadline: Before next migration epic
   - Success criteria: Migration stories include explicit "grep for deprecated patterns" task

### Technical Debt (Tracked, Not Blocking)

1. **~~Podman/Kind `helmchart-test` failure~~** — ✅ RESOLVED during this retro
   - Fix: Conditional `kind load` command based on `CONTAINER_RUNTIME` variable in Makefile

2. **GOTOOLCHAIN=go1.26.4 workaround in `make lint`** — AUTO-RESOLVING
   - Status: Upstream staticcheck incompatibility with Go 1.27. Will resolve with next staticcheck release.
   - Action: None needed. Remove `GOTOOLCHAIN` override when upstream fix ships.

3. **`opm index add` deprecated in OPM v1.73.0**
   - Status: Still functional but emits deprecation warning. FBC (File-Based Catalog) migration is a separate future story.
   - Priority: Low — functional, no breakage risk
   - Owner: Future epic (when FBC migration is planned)

4. **Tilt overlay depends on gitignored `replace-image.yaml`**
   - Status: Pre-existing, noted in Story 10.0a. Out of scope for any current epic.
   - Priority: Low — only affects Tilt local development workflow

### Team Agreements

- Just-in-time version audits are a **formal requirement** — 5th consecutive validation
- Anti-pattern prevention sections — proven practice, continue in all stories
- Story intelligence chain (dev notes cross-referencing predecessors) — core practice
- Code review remains the primary quality gate — 14 findings across 9 stories
- Dual-model dev/review approach (Opus 4.6 / gpt-5.4-medium) — validated, continue
- Stale artifact cleanup is part of retro closeout — `deferred-work.md` updated
- Migration stories must include grep-based discovery of deprecated patterns

---

## Epic 11 Preparation Tasks

### Dependencies on Epic 10

Epic 11 (High-Priority Missing Secret Engines: AWS, Transit, SSH) builds on Epic 10's upgraded toolchain:
- **Upgraded CI pipeline** — `make test`, `make lint`, `make integration` all validated with new tool versions
- **golangci-lint v2 baseline** — new CRD types will be linted against the committed `.golangci.yml`
- **Kustomize v5 syntax** — new RBAC and CRD kustomization files must use v5 syntax
- **Controller-runtime metrics** — new controllers inherit the `WithAuthenticationAndAuthorization` pattern (no kube-rbac-proxy)
- **Helm chart** — new CRDs do not require Helm chart changes (CRDs are deployed via kustomize, not Helm)

### Critical Preparation (Must complete before epic starts)

- [ ] **Version audit for Vault AWS/Transit/SSH API docs** — verify API paths and field schemas match current Vault 2.0.3
  Owner: Charlie (Senior Dev) — during first story creation

### No Blocking Issues

Epic 11 is feature development (new CRDs), not infrastructure. All toolchain prerequisites are complete. No critical preparation tasks are blocking.

---

## Readiness Assessment

| Area | Status |
|------|--------|
| Testing & Quality | ✅ Complete — unit tests pass, integration test failures are pre-existing environment issues (Vault auth token staleness) |
| Deployment | ✅ N/A — ships with next release tag |
| Stakeholder Acceptance | ✅ Internal toolchain upgrade — no external gate |
| Technical Health | ✅ Improved — kube-rbac-proxy removed, all tools modernized, lint baseline established |
| Unresolved Blockers | ✅ None blocking — GOTOOLCHAIN auto-resolving, `opm index add` deprecation is cosmetic |

---

## Team Performance

Epic 10 delivered 9 stories completing 6 major tool upgrades (Operator SDK, Helm, golangci-lint, OPM, Kustomize syntax+tool) plus a full metrics architecture change (kube-rbac-proxy removal). 14 code review findings, 12 patched. Perfect follow-through on Epic 9 retro commitments (5/5) for second consecutive epic. The retrospective surfaced 5 key insights and 0 significant discoveries requiring epic updates. The operator's entire build toolchain is now modernized, establishing a solid foundation for Epic 11's feature development (AWS, Transit, SSH secret engines).
