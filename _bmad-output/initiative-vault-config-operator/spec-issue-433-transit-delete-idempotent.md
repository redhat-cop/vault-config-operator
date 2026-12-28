---
title: Make TransitSecretEngineKey delete succeed when the Vault key is already gone
source: https://github.com/redhat-cop/vault-config-operator/issues/433
references:
  - _bmad-output/project-context.md
  - docs/secret-engines/transit.md
  - docs/secret-engines/totp.md
---

# Make TransitSecretEngineKey delete succeed when the Vault key is already gone

## Intent & Invariants

Deleting a `TransitSecretEngineKey` must finish even when the Transit key is already absent from Vault. Vault and OpenBao answer `DELETE transit/keys/<name>` for a missing key with HTTP 400 and `could not delete key; not found`. The operator currently treats only HTTP 404 as already deleted, so the CR keeps its finalizer and stays `Terminating`.

INV-1: WHEN Vault reports that the Transit key is already gone, THEN the operator shall treat the delete as success and remove the CR finalizer.

INV-2: WHEN Vault rejects a Transit key delete for any other reason, THEN the operator shall keep the failure and leave the CR in place.

INV-3: The operator shall keep `deletionAllowed=false` as a hard delete failure. Vault answers that case with HTTP 400 and `deletion is not allowed for this key`.

INV-4: Existing successful Transit key create, update, and delete behavior shall stay the same.

Out of scope:
- Changing generic `VaultEndpoint.DeleteIfExists` 404 handling for non-Transit objects
- Retrying Kubernetes finalizer updates after a 409 conflict
- Changing `ReconcileSuccessful` / `ReconcileFailed` condition bookkeeping
- Changing the default of `spec.deletionAllowed`
- Changing Vault or OpenBao server behavior

Must not change:
- Transit key create and config-update paths, except that create-time rollback delete uses the same already-gone success rule
- Other secret-engine and auth-engine delete semantics
- CRD schema, RBAC, and admission policies

## Requirements

REQ-01: WHEN `VaultTransitKeyEndpoint.DeleteIfExists` deletes a Transit key that still exists and has `deletion_allowed=true`, THEN the call shall succeed and the key shall be gone from Vault.

REQ-02: WHEN `VaultTransitKeyEndpoint.DeleteIfExists` deletes a Transit key that Vault reports as missing with HTTP 404, THEN the call shall succeed.

REQ-03: WHEN `VaultTransitKeyEndpoint.DeleteIfExists` deletes a Transit key that Vault reports as missing with HTTP 400 and an error containing `could not delete key; not found`, THEN the call shall succeed.

REQ-04: IF Vault answers a Transit key delete with HTTP 400 and `deletion is not allowed for this key`, THEN `DeleteIfExists` shall return that error.

REQ-05: IF Vault answers a Transit key delete with another non-success status, THEN `DeleteIfExists` shall return that error.

REQ-06: WHEN create-time rollback deletes a Transit key after a failed config write, THEN a missing-key 404 or Transit 400 `could not delete key; not found` shall count as a successful rollback delete.

REQ-07: WHEN a reconciled `TransitSecretEngineKey` is deleted after its Vault key is already gone, THEN the CR shall disappear and shall not remain `Terminating`.

REQ-08: WHEN a user reads `docs/secret-engines/transit.md`, THEN the page shall state that deleting the CR deletes the Vault key when `deletionAllowed` is true, and that an already-absent Vault key does not block CR deletion.

| Vault delete response | Operator result |
| --- | --- |
| 204, key existed | success, key gone |
| 404 | success |
| 400, `could not delete key; not found` | success |
| 400, `deletion is not allowed for this key` | error, CR stays |
| other 4xx/5xx | error, CR stays |

## Verification

Reproduce the current defect on HEAD before the fix: against Vault 2.0.4, `DELETE /v1/transit/keys/<missing>` returns HTTP 400 and `error deleting policy <name>: could not delete key; not found`. `VaultTransitKeyEndpoint.DeleteIfExists` currently returns that error. A second delete of a just-removed key returns the same 400. A delete of a key with `deletion_allowed=false` returns HTTP 400 and `deletion is not allowed for this key`.

Prove REQ-01 through REQ-05 with unit tests in `api/v1alpha1/utils/vaulttransitkeyobject_test.go`. Drive `DeleteIfExists` against an HTTP mock that returns Vault-shaped bodies. Keep the existing `TestTransitKeyDeleteIfExists_DeletesKey` success case. Use independent Vault error strings from the live API, not strings copied from the implementation. Confirm the new missing-key 400 test fails on current HEAD.

Prove REQ-06 with a unit test of the create-time rollback delete path, using the same Vault missing-key 400 body.

Prove REQ-07 with the existing integration suite `internal/controller/transitsecretenginekey_controller_test.go`: create a deletable Transit key, delete the key in Vault, delete the CR, and wait until the CR is gone. The suite already uses a live Kind cluster and Vault.

Prove REQ-08 by reading the updated `docs/secret-engines/transit.md` deletion section against the TOTP deletion note in `docs/secret-engines/totp.md`.

Also run `go test ./api/v1alpha1/utils` so unrelated unit tests stay green. Run the Transit integration spec when the Kind and Vault test environment is available.
