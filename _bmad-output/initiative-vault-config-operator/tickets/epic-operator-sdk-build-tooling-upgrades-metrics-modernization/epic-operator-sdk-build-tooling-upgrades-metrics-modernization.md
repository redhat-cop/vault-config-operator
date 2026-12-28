---
type: epic
title: Operator SDK + Build Tooling Upgrades & Metrics Modernization
parent: initiative-vault-config-operator
covers: [R45, R60, R54, R59, R55, R56, R57]
status: done
refined: true
risk: medium
---

# Operator SDK + Build Tooling Upgrades & Metrics Modernization

## Description

Upgrade Operator SDK, Helm, golangci-lint, OPM, and other build/CI tools that have major version gaps. Also includes migration from kube-rbac-proxy sidecar to controller-runtime's built-in authn/authz for metrics endpoint protection, and kustomize manifest syntax modernization (v3→v5).

## Outcome

Operator SDK + Build Tooling Upgrades & Metrics Modernization is complete for vault-config-operator.

## Requirements

- R1 (parent R45): Upgrade Operator SDK from v1.31.0 to v1.42.x (Makefile, Dockerfile, bundle, project layout)
- R2 (parent R60): Update bundle.Dockerfile labels for new Operator SDK version
- R3 (parent R54): Upgrade Helm from v3.11.0 to v4.x (major version change with breaking changes)
- R4 (parent R59): Upgrade cert-manager in helmchart-test from v1.7.1 to current
- R5 (parent R55): Upgrade golangci-lint from v1.59.1 to v2.x (major version change with config format changes)
- R6 (parent R56): Upgrade OPM from v1.23.0 to v1.65.x
- R7 (parent R57): Upgrade Kustomize from v5.4.3 to v5.8.x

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
- Retrospective: epic-operator-sdk-build-tooling-upgrades-metrics-modernization-retrospective.md
