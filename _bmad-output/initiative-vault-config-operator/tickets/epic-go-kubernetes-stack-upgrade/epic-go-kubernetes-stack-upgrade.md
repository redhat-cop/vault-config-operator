---
type: epic
title: Go + Kubernetes Stack Upgrade
parent: initiative-vault-config-operator
covers: [R43, R52, R53, R44, R51]
status: done
refined: true
risk: medium
---

# Go + Kubernetes Stack Upgrade

## Description

Upgrade the core Go + Kubernetes dependency stack. This is the highest-risk upgrade — controller-runtime, K8s client libs, and Go must move together. Requires adaptation of every controller, webhook, envtest suite, CI pipeline, and Dockerfile. **Precondition:** Phase 1 test stabilization must be substantially complete — the test suite is the safety net for this upgrade.

## Outcome

Go + Kubernetes Stack Upgrade is complete for vault-config-operator.

## Requirements

- R1 (parent R43): Upgrade Go from 1.22 to 1.26 (required by controller-runtime v0.24; Go 1.24 is EOL as of 2026-07)
- R2 (parent R52): Upgrade Dockerfile builder image from golang:1.22 to golang:1.26; add multi-arch support
- R3 (parent R53): Update CI workflow version references (GO_VERSION, OPERATOR_SDK_VERSION, reusable workflow pin)
- R4 (parent R44): Upgrade controller-runtime from v0.17.3 to v0.24.x in lockstep with K8s client libraries (api, apimachinery, client-go, apiextensions-apiserver) from v0.29.2 to v0.36.x
- R5 (parent R51): Upgrade Makefile K8s-coupled tools: controller-gen v0.14→v0.21, envtest release-0.17→release-0.24, ENVTEST_K8S_VERSION 1.29→1.36, kubectl v1.29→v1.36, Kind v0.27→v0.32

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
- Retrospective: epic-go-kubernetes-stack-upgrade-retrospective.md
