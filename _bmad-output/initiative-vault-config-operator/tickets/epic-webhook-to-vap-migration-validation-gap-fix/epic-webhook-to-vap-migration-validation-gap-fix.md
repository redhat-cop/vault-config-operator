---
type: epic
title: Webhook-to-VAP Migration + Validation Gap Fix
parent: initiative-vault-config-operator
covers: [R88]
status: done
refined: true
risk: medium
---

# Webhook-to-VAP Migration + Validation Gap Fix

## Description

**Status:** done (2026-11-03) — Stories 18.1, 18.1.1, 18.2–18.6 complete. Retrospective: `_bmad-output/initiative-vault-config-operator/archive-v6/epic-18-retro-2026-11-03.md`. **Scope:** Migrate validating admission webhooks to Kubernetes ValidatingAdmissionPolicies (VAPs) using a shared-policy strategy. Fix 35 existing validation gaps discovered during analysis (4 missing `spec.path` immutability checks, 31 missing `spec.name` immutability checks). Retain residual mutating webhooks and the RabbitMQ cross-resourc

## Outcome

Webhook-to-VAP Migration + Validation Gap Fix is complete for vault-config-operator.

## Requirements

- R1 (parent R88): Migrate validating admission webhooks to shared ValidatingAdmissionPolicies and fix existing immutability gaps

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
- Retrospective: epic-webhook-to-vap-migration-validation-gap-fix-retrospective.md
