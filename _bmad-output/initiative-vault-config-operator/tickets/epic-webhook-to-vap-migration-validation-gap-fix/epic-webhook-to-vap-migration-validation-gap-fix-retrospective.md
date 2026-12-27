---
epic: epic-webhook-to-vap-migration-validation-gap-fix
date: 2026-11-03
verdict: accepted-with-open-items
criteria: declared
headless: false
---

# Epic 18 Retrospective — Webhook-to-VAP Migration + Validation Gap Fix

**Date:** 2026-11-03
**Epic:** 18 — Webhook-to-VAP Migration + Validation Gap Fix
**Stories:** 18.1, 18.1.1, 18.2, 18.3, 18.4, 18.5, 18.6

---

## Epic Summary

All Epic 18 stories delivered at 100% completion. Validating admission moved from per-type Go webhooks to Kubernetes ValidatingAdmissionPolicies under `config/vap/`, organized in three tiers (universal shared, credential-source shared, CRD-specific). The migration fixed 35 pre-existing immutability gaps (4 `spec.path` + 31 `spec.name`), deleted the bulk of validation-only webhook files, retained mutating defaulters plus RabbitMQ cross-resource validation and 16 not-yet-migrated Go validators, raised CSV `minKubeVersion` to 1.30.0 / OCP 4.17, and shipped `docs/admission-control.md` plus agent-facing `project-context.md` updates.

This retrospective closes tracking only — no leftover code patches were executed in-session. Follow-ups are tracked as sprint-status `action_items`.

## What Went Well

1. **100% delivery:** 18.1–18.6 (including 18.1.1) done. Shared-policy strategy avoided ~one-VAP-per-CRD sprawl.
2. **Shared Tier 1 VAPs paid off:** One CEL expression per universal rule covers dozens of CRDs; the 35 gap CRDs were fixed by resource-list membership, not per-file Go edits.
3. **Parameterized target-namespace guard worked:** `vco-vap-params` ConfigMap + CEL `params` replicated `ValidateTargetNamespaceUpdate` without keeping Go code.
4. **envtest + Kind coverage landed:** Story 18.4 delivered comprehensive envtest specs and Kind integration smoke for VAP enforcement; leftover Kind VAP pollution was identified and cleaned up in-story.
5. **Documentation gate met:** `docs/admission-control.md` covers three-tier architecture, bindings/params, residual webhooks, and version requirements. Contributing guide and project-context now describe VAP-first new-type workflow.
6. **Residual inventory stayed honest:** Story 18.5 corrected UserpassAuthEngineUser story-doc drift (webhook removed in 18.3) against live `*_webhook.go` files.

## What Could Be Improved

1. **Story specs drifted from shipped inventory.** Early stories listed UserpassAuthEngineUser as a residual mutator and used approximate Tier 2/3 counts; final docs had to re-verify against `config/vap/` and remaining webhooks.
2. **Published bundle lagged bases.** Bases/config have `minKubeVersion: 1.30.0` and `com.redhat.openshift.versions: v4.17`, but the published bundle still shows CSV `1.29.0` and annotations `v4.16` until regeneration — easy to miss without an explicit regenerate step in the story.
3. **16 Go validators remain.** Migration prioritized shared + high-value CRD-specific CEL; leftover type-specific validators are intentional debt, not accidental omissions — but they blur the "VAP-first" story if not called out.
4. **CEL `omitempty` / absent-field pitfalls.** Several Tier 3 policies needed `has()` guards after envtest failures; complexity grows quickly for conditional field rules.

## Key Decisions (This Session)

| # | Decision | Verdict | Rationale |
|---|----------|---------|-----------|
| 1 | Epic 18 retrospective | Done | Decision A — write full retro and set `epic-18-retrospective: done` |
| 2 | Do not invent unfinished Epic 18 blockers | Confirmed | Follow-ups tracked as open `action_items`, not incomplete stories |
| 3 | Prefer `docs/admission-control.md` residual inventory over stale story text | Confirmed | Userpass not a residual webhook; keep project-context accurate |
| 4 | Bundle `minKubeVersion` + OpenShift versions drift | Action item | Out of scope for 18.6 code changes; regenerate bundle so CSV and annotations match bases |

## Epic 17 / Prior Action Item Follow-Through

No Epic 17 action items were assigned as Epic 18 entry criteria. Epic 16 open item (`token_type` read-shape propagate) remains open and is unrelated to VAP migration.

## Action Items Completed This Session

| # | Action | Owner | Result |
|---|--------|-------|--------|
| 1 | Close project-context gaps (Core min-version, `config/vap/` org + build note, Tier labels, credential-source checklist step, VAP anti-patterns) | Amelia (Developer) | Done — Story 18.6 |
| 2 | Annotate Epic 18 complete in `epics.md`; finalize sprint-status (stories, epic, retrospective, changelog) | Amelia (Developer) | Done — Story 18.6 |
| 3 | Write `epic-18-retro-2026-11-03.md` | Bob (Scrum Master) | Done — this file |

## Remaining Open Items

| # | Action | Owner | Priority |
|---|--------|-------|----------|
| 1 | Keep shared VAP policy resource lists updated whenever future epics add CRDs | Amelia (Developer) | P1 — ongoing process |
| 2 | Consider migrating remaining ~16 Go validators to Tier 3 VAPs where CEL-feasible | Charlie (Senior Dev) | P2 — follow-up epic candidate |
| 3 | Regenerate OLM bundle so CSV `minKubeVersion` and `bundle/metadata/annotations.yaml` `com.redhat.openshift.versions` match bases/config (`1.30.0` / `v4.17`; bundle still `1.29.0` / `v4.16`) | Amelia (Developer) | P1 — release hygiene |
| 4 | Monitor CEL complexity on CRD-specific VAPs; split policies that become hard to reason about | Charlie (Senior Dev) | P2 — ongoing |

## Technical Debt

### Closed this epic
- 35 missing path/name immutability checks
- Thousands of lines of repetitive Go `ValidateUpdate` path/name/target-namespace logic
- Missing operator admission-control documentation

### Explicitly not fixing in this epic
- 16 retained Go webhook validators (type-specific / not yet CEL-migrated)
- Mutating credential-key remappers (VAPs cannot mutate)
- RabbitMQ `validateUniquePath` (requires `client.List()`)

### Still open (pre-existing / discovered)
- Bundle CSV `minKubeVersion` still `1.29.0` and annotations `com.redhat.openshift.versions` still `v4.16` vs bases/config `1.30.0` / `v4.17`
- Story-doc residual inventory can drift from live webhook files without a verification checklist step

## Process Issue Discovered

**Planning inventory must be re-verified at documentation time.** Story 18.6's source story still listed UserpassAuthEngineUser as a residual mutator after 18.3 deleted it. Story 18.5 caught this against the filesystem; future migration epics should treat residual inventories as verify-against-tree, not copy-from-prior-story.

## Metrics

- **Stories completed:** 7/7 tracking entries (18.1, 18.1.1, 18.2–18.6) — 100%
- **VAP resources:** 33 ValidatingAdmissionPolicies + 33 Bindings + 1 ConfigMap (per `docs/admission-control.md`)
- **Tier 1 coverage:** path 72 / name 65 / target-namespace-guard 96 CRDs
- **Webhook files remaining:** 24 of 96 types (7 defaulter-only, 1 cross-resource validator, 16 retained validators); 72 types have no webhook file
- **Gaps fixed:** 35 (4 path + 31 name)
- **User-facing docs:** `docs/admission-control.md` + contributing guide VAP steps

## Next Epic Preview

No Epic 19 is queued in `epics.md` from this retro. Natural follow-ons if planned later: migrate residual Go validators to CEL where feasible; bundle regenerate for `minKubeVersion` + OpenShift versions annotations; optional `+kubebuilder:default` evaluation for simple credential-key remappers.

## Readiness Assessment

- **Testing & quality:** envtest VAP suite + Kind integration coverage from 18.4; residual Go webhook tests retained where webhooks remain.
- **Deployment:** Requires Kubernetes 1.30+ / OpenShift 4.17+. Confirm published bundle CSV `minKubeVersion` and OpenShift versions annotations match bases before release.
- **Stakeholder acceptance:** Admission-control guide exists; DNFR5 satisfied for Epic 18's user-facing capability (admission architecture).
- **Technical health:** VAP-first rules are in `project-context.md` for future CRD work.
- **Unresolved blockers:** None for closing this epic. Open items above are follow-ups, not close blockers.

## Commitments and Next Steps

1. Review this summary: `_bmad-output/initiative-vault-config-operator/archive-v6/epic-18-retro-2026-11-03.md`
2. Track open action items in `sprint-status.yaml`
3. Before the next release cut, regenerate the OLM bundle so `minKubeVersion` and `com.redhat.openshift.versions` match bases/config
4. When adding CRDs, follow the updated new-type checklist VAP steps — do not skip shared policy resource lists
