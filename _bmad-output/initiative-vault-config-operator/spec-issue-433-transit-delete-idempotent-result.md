---
title: "Make TransitSecretEngineKey delete succeed when the Vault key is already gone"
ticket: ""
source: "_bmad-output/initiative-vault-config-operator/spec-issue-433-transit-delete-idempotent.md"
status: built
interactive: true
review: "medium"
baseline_revision: "83a9ef2ef89cbe54710dc19014884e217bbe4383"
---

# Result

`VaultTransitKeyEndpoint.DeleteIfExists` now treats a missing Transit key as success when Vault answers HTTP 404 or HTTP 400 with `could not delete key; not found`. `deletionAllowed=false` and other delete errors still fail. Create-time rollback uses the same delete path. Deleting a reconciled `TransitSecretEngineKey` after the Vault key is already gone removes the CR.

Ruling: Route create-time rollback through `VaultTransitKeyEndpoint.DeleteIfExists` - the shared `deleteIfExists` helper only treats HTTP 404 as already gone, and changing that helper would alter non-Transit deletes - if this ruling is wrong, rollback still fails on Vault's Transit missing-key 400.

Ruling: Remove the unused `deleteIfExists` helper from `api/v1alpha1/utils/vaultutils.go` - rollback was its only caller, and `make lint` failed with `func deleteIfExists is unused` - if this ruling is wrong, restore the helper and keep a caller.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
| --- | --- | --- | --- |
| INV-1 | `api/v1alpha1/utils/vaulttransitkeyobject.go:89` | Live Vault 2.0.4 `DeleteIfExists` of `transit-repro-433/keys/missing-key-433`; integration already-gone spec | Missing-key delete returns success; CR disappears |
| INV-2 | `api/v1alpha1/utils/vaulttransitkeyobject.go:92` | `TestTransitKeyDeleteIfExists_VaultResponses` 403 and 500 cases | Other non-success statuses still return the error |
| INV-3 | `api/v1alpha1/utils/vaulttransitkeyobject.go:109` | Live Vault delete of `nodelete-key-433`; unit case `deletion not allowed stays an error` | HTTP 400 `deletion is not allowed for this key` stays an error; key remains |
| INV-4 | `api/v1alpha1/utils/vaulttransitkeyobject.go:50` | Existing create/update/delete unit tests; Transit integration create, update, and delete specs | Existing successful Transit lifecycle still passes |
| REQ-01 | `api/v1alpha1/utils/vaulttransitkeyobject.go:84` | `TestTransitKeyDeleteIfExists_DeletesKey` | Delete succeeds and the fake Vault store no longer holds the key |
| REQ-02 | `api/v1alpha1/utils/vaulttransitkeyobject.go:106` | `TestTransitKeyDeleteIfExists_VaultResponses/missing_key_404_is_success` | HTTP 404 delete returns nil |
| REQ-03 | `api/v1alpha1/utils/vaulttransitkeyobject.go:113` | Pre-fix HEAD unit test failed; post-fix `missing_key_400_is_success`; live Vault 2.0.4 `DeleteIfExists` | HTTP 400 `could not delete key; not found` returns nil |
| REQ-04 | `api/v1alpha1/utils/vaulttransitkeyobject.go:109` | `deletion not allowed stays an error`; live Vault `deletion_allowed=false` | Error returned; live key still present with `deletion_allowed=false` |
| REQ-05 | `api/v1alpha1/utils/vaulttransitkeyobject.go:92` | 403 and 500 cases in `TestTransitKeyDeleteIfExists_VaultResponses` | Those statuses still return the Vault error |
| REQ-06 | `api/v1alpha1/utils/vaulttransitkeyobject.go:70` | `TestTransitKeyCreateOrUpdate_ConfigFailureAfterCreate_RollbackTreatsMissingKeyAsSuccess` | Rollback 404 and Transit missing-key 400 count as successful rollback delete |
| REQ-07 | `internal/controller/transitsecretenginekey_controller_test.go:195` | `go test ./internal/controller -tags=integration -count=1 -timeout 20m -v -ginkgo.focus="TransitSecretEngineKey"` | 6 of 148 specs passed; already-gone CR deletion finished |
| REQ-08 | `docs/secret-engines/transit.md:68` | Read updated Transit deletion section against `docs/secret-engines/totp.md` | Page states CR delete removes the Vault key when `deletionAllowed` is true, and an already-absent Vault key does not block CR deletion |
| go test ./api/v1alpha1/utils | n/a | `go test ./api/v1alpha1/utils -count=1` | PASS |
| make test | n/a | `make test` | PASS |
| make lint | n/a | `make lint` | PASS, 0 issues |
| OpenBao live DELETE | n/a | none | NOT VERIFIED |

## Review

Level: medium. Independent two-pass reviewer. Verdict: zero findings. Coverage included the Transit delete implementation, unit tests, unused helper removal, generic `VaultEndpoint.DeleteIfExists`, Transit controller caller, deletion skeleton, Transit docs, and the spec. OpenBao live missing-key DELETE was not in the executed verification. No rejected findings.
