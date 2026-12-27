---
epic: epic-go-kubernetes-stack-upgrade
date: 2026-07-20
verdict: accepted
criteria: declared
headless: false
---

# Epic 8 Retrospective — Go + Kubernetes Stack Upgrade

**Date:** 2026-07-20
**Facilitator:** Bob (Scrum Master)
**Participants:** Raffa (Project Lead), Alice (Product Owner), Charlie (Senior Dev), Dana (QA Engineer), Elena (Junior Dev), Amelia (Developer Agent), Paige (Technical Writer)

---

## Epic Summary

| Metric | Value |
|--------|-------|
| Epic | 8: Go + Kubernetes Stack Upgrade |
| Stories | 4 of 4 completed (100%) |
| Duration | 4 days (July 16–19, 2026) |
| Story categories | 1 Go upgrade (8.1), 1 CR/K8s migration (8.2), 1 tooling upgrade (8.3), 1 CI verification (8.4) |
| Files modified | 44 webhook files refactored, 49 CRD YAMLs regenerated, RBAC consolidated, Makefile, Dockerfile, CI workflows, project-context.md |
| Code review findings | 8 total (6 patched, 2 deferred as pre-existing) |
| Technical debt created | 0 new (4 pre-existing items identified and tracked) |
| Production incidents | 0 |

### Version Upgrades Delivered

| Component | Before | After |
|-----------|--------|-------|
| Go | 1.22 | 1.26 |
| controller-runtime | v0.17.3 | v0.24.1 |
| K8s libs (api, apimachinery, client-go) | v0.29.2 | v0.36.0 |
| controller-gen | v0.14.0 | v0.21.0 |
| envtest | release-0.19 / K8s 1.29.0 | release-0.24 / K8s 1.36.0 |
| Kind | v0.27.0 | v0.32.0 |
| kubectl | v1.29.0 | v1.36.1 |
| Dockerfile | golang:1.22 + GOARCH=amd64 | golang:1.26 + multi-arch ($BUILDPLATFORM/$TARGETARCH) |

### AI Models Used

| Story | Model |
|-------|-------|
| 8.1 — Upgrade Go from 1.22 to 1.26 | Opus 4.6 |
| 8.2 — Upgrade controller-runtime and K8s libs | Opus 4.6 |
| 8.3 — Upgrade Makefile K8s-coupled tool versions | Opus 4.6 |
| 8.4 — Adapt CI pipeline and Dockerfiles | Opus 4.6 |

---

## Epic D4 Retrospective Follow-Through

| Action Item | Status |
|-------------|--------|
| Document mount path composition convention in project-context.md | ❌ Not addressed — no natural trigger in a dependency upgrade epic |
| Adopt just-in-time version target refresh for dependency upgrade epics | ✅ Applied to Epic 8 during D4 retro session — caught Go 1.24 EOL, retargeted to Go 1.26 / v0.36 generation |

**Completed 1/2.** The version audit practice was a significant win — it prevented targeting an EOL Go version. The mount path documentation was missed because Epic 8 was entirely dependency upgrades with no documentation-touching stories. Remediated as part of this retro's action items.

### Technical Debt Carried from D4

| Item | Status |
|------|--------|
| RabbitMQ vhost/vhostTopic multi-entry serialization bug (`rabbitmqsecretenginerole_types.go:199-231`) | ⏳ Still open — formalized as Story 9.0 (prepended to Epic 9) per Raffa's direction |

---

## Successes

1. **100% story completion on the highest-risk epic attempted.** 4 stories in 4 days, zero production incidents. Upgraded the entire Go + Kubernetes dependency stack spanning 7 minor versions of controller-runtime.

2. **Largest single refactor in project history executed systematically.** 44 webhook files migrated from `webhook.Defaulter`/`webhook.Validator` to `webhook.CustomDefaulter[T]`/`webhook.CustomValidator[T]` using a "start with simplest type, nail the pattern, apply everywhere" strategy. Zero compilation errors at the end.

3. **Phase 1 test stabilization investment paid off.** The test suite (unit + integration) was the safety net for this upgrade — envtest upgraded from K8s 1.29 to 1.36, Kind from v0.27 to v0.32, and all existing tests passed without needing test code changes.

4. **Just-in-time version audit practice proved its value for the 2nd consecutive epic.** During the D4 retro, the team caught that Epic 8's original targets (Go 1.24, CR v0.23, K8s v0.35) were stale — Go 1.24 had reached EOL. Retargeted to Go 1.26 / v0.36 generation before any work began.

5. **Story intelligence chain at peak performance.** Each story's dev notes explicitly documented what was deferred to the next story (Scope Boundary + Previous Story Intelligence sections). Story 8.4's notes referenced exactly what 8.1, 8.2, and 8.3 had each contributed and deferred. No context was lost.

6. **Code review continued as primary quality gate.** 8 findings across all 4 stories — CRD schema issues, RBAC migration gaps, stale binaries, documentation inconsistencies. All caught before merge. 5th consecutive epic with meaningful review findings.

7. **Pre-existing issues properly separated from story scope.** In Story 8.2's review, 2 of 4 findings were tagged as pre-existing and deferred — not mixed with the story's own changes. This discipline keeps stories focused and prevents scope creep.

---

## Challenges

1. **Chicken-and-egg dependency between Stories 8.2 and 8.3.** Story 8.2 couldn't regenerate CRDs because controller-gen v0.14.0 was incompatible with k8s.io/api v0.36.0 — but the controller-gen upgrade was Story 8.3. Had to revert CRDs to HEAD in 8.2 and defer regeneration to 8.3. Managed well via explicit documentation but added complexity.

2. **GOTOOLCHAIN=local friction in Story 8.1.** The system Go refused to download the toolchain automatically. Resolved by switching to `GOTOOLCHAIN=auto`, but consumed debugging time.

3. **Kind cluster flakiness continues.** The Kind cluster container was stopped (USB device stale mapping issues) during Story 8.1, requiring cluster recreation. This is a recurring pre-existing issue, not Epic 8-specific.

4. **Mount path composition documentation missed from D4 retro.** 1 of 2 D4 action items not followed through — the mount path convention was not documented in project-context.md. No natural trigger existed in a dependency upgrade epic. Remediated in this retro.

---

## Key Insights

1. **Sequential dependency chains need explicit "deferred to Story X" documentation.** The 8.1→8.2→8.3→8.4 chain had hard dependencies. Each story's Scope Boundary section listed what was NOT in scope and which future story owned it. This eliminated ambiguity and prevented duplicate or missed work.

2. **Systematic migration strategies are essential for large-scope refactors.** The 44-webhook migration succeeded because of the pattern: migrate the simplest file first (Policy), validate the pattern compiles and works, then apply it across all remaining files. This approach is reusable for future large refactors.

3. **Pre-existing issues should be tagged and deferred, not mixed with story scope.** This practice was confirmed across multiple stories — it prevents scope creep and keeps reviews focused on the story's actual changes.

4. **Small debt items should be remediated immediately during retros.** The mount path documentation slipped from D4 retro through all of Epic 8. This retro remediated it plus 2 other small items (webhook markers, loggers) immediately rather than carrying them further.

5. **Just-in-time version audits are now a 2x-validated practice.** Both Epic 8 and Epic 9 had stale targets when audited. For Epic 9, the audit discovered Vault 1.21 EOL and triggered a retarget to Vault 2.0.3 — a major scope adjustment caught before any work began.

---

## Significant Discovery: Epic 9 Version Targets Stale

During this retrospective, the team performed a just-in-time version audit for Epic 9 and discovered multiple stale targets:

| Component | Epic 9 Original Target | Updated Target (July 2026) | Reason |
|-----------|----------------------|---------------------------|--------|
| ginkgo | v2.28 | **v2.32.0** | 4 minor versions released since April |
| gomega | v1.39 | **v1.42.1** | 3 minor versions released |
| hcl/v2 | v2.21.0 | **v2.24.0** | 3 minor versions released |
| sprig/v3 | v3.2.3 | **v3.3.0** | 1 minor version released |
| Vault server | 1.21.4 | **2.0.3** | Vault 1.21 reached EOL April 13, 2026 |
| Vault Helm chart | 0.30.0 | **0.34.0** | Defaults to Vault 2.0.3 |

**Unchanged targets:** vault/api v1.23.0 (confirmed still current — API module follows independent versioning, no v2.0.0 tag exists), logr v1.4.3 (already current).

**Note on vault/api:** v1.23.0 (tagged March 23, 2026) is the latest release. A CVE fix (CVE-2026-34986 for go-jose) committed April 7 is not yet included in any tagged API release. Monitor for a newer release before starting Story 9.1. Open issue: hashicorp/vault#31938.

**Action taken during retro:** Raffa directed targeting Vault 2.0.3 for integration tests. Story 9.5 scope expanded to include Vault 2.0 breaking change analysis. All version targets will be updated in epics.md.

---

## Action Items

### Immediate Remediation (Before Epic 9)

1. **Fix broken validating webhook markers in Policy and PasswordPolicy**
   - Owner: Bob (Scrum Master) / next story author
   - Files: `api/v1alpha1/policy_webhook.go:50`, `api/v1alpha1/passwordpolicy_webhook.go:50`
   - Success criteria: Webhook markers are correct and `make manifests` regenerates cleanly

2. **Fix copy-pasted `authenginemountlog` logger in 3 webhook files**
   - Owner: Bob (Scrum Master) / next story author
   - Files: `databasesecretenginerole_webhook.go:44`, `kubernetesauthenginerole_webhook.go:44`, `randomsecret_webhook.go:44`
   - Success criteria: Each file uses the correct type-specific logger name

3. **Document mount path composition convention in project-context.md**
   - Owner: Bob (Scrum Master) — overdue from D4 retro
   - Success criteria: `project-context.md` contains a clear explanation that engine mounts compose their Vault path as `{spec.path}/{metadata.name}`

### Epic 9 Preparation

4. **Prepend Story 9.0: Fix RabbitMQ vhost/vhostTopic multi-entry serialization bug**
   - Owner: Bob (Scrum Master)
   - File: `api/v1alpha1/rabbitmqsecretenginerole_types.go:199-231`
   - Success criteria: Story written, added to epics.md as Story 9.0, added to sprint-status.yaml as backlog

5. **Update Epic 9 version targets in epics.md**
   - Owner: Bob (Scrum Master)
   - Success criteria: All story descriptions reflect updated targets from the version audit table

### Technical Debt (Pre-Existing, Tracked)

1. **Kustomize deprecation warnings** (`patchesJson6902`, `bases`, `patchesStrategicMerge`, `vars`)
   - Owner: Tracked for Story 10.0 (project layout migration go/v3 → go/v4)

### Team Agreements

- Just-in-time version audits are an embedded practice — 2nd consecutive validation
- Immediate remediation of small debt items during retros — proven pattern
- Story intelligence chain (dev notes cross-referencing predecessors) — core practice
- Code review remains the primary quality gate — 8 findings across 4 stories
- Pre-existing issues tagged and deferred, not mixed with story scope

---

## Readiness Assessment

| Area | Status |
|------|--------|
| Testing & Quality | ✅ Complete — unit, integration, bundle, and container build all pass |
| Deployment | ⏳ Pending — release planned after retrospective |
| Stakeholder Acceptance | ✅ No issues — internal dependency upgrade |
| Technical Health | ✅ Stable — 3 minor debt items to remediate immediately |
| Unresolved Blockers | ✅ None |

---

## Team Performance

Epic 8 delivered 4 stories in 4 days, upgrading the entire Go + Kubernetes dependency stack: Go 1.22→1.26, controller-runtime v0.17→v0.24 (7 minor versions), K8s libs v0.29→v0.36, controller-gen v0.14→v0.21, and all coupled tooling. The 44-webhook migration was the largest single refactor in project history. Zero production incidents. The retrospective surfaced 5 key insights and 1 significant discovery (Epic 9 version targets stale, Vault 1.21 EOL), which was resolved during the session by updating all targets — including the decision to jump to Vault 2.0.3 for integration tests. The team is well-positioned for Epic 9 (Vault API + Peripheral Dependency Upgrades) with updated version targets and 3 quick remediation items to complete first.
