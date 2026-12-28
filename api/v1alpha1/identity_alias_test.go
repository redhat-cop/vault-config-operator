package v1alpha1

import (
	"testing"

	vault "github.com/hashicorp/vault/api"
)

func TestExistingAliasID(t *testing.T) {
	aliases := []any{
		map[string]any{"id": "other-mount", "name": "alias-res", "mount_accessor": "auth_other", "canonical_id": "entity-1"},
		map[string]any{"id": "other-name", "name": "other", "mount_accessor": "auth_k8s", "canonical_id": "entity-1"},
		map[string]any{"id": "match", "name": "alias-res", "mount_accessor": "auth_k8s", "canonical_id": "entity-1"},
	}

	id, ok := existingAliasID(aliases, "alias-res", "auth_k8s", "entity-1")
	if !ok || id != "match" {
		t.Fatalf("expected matching alias id, got id=%q ok=%v", id, ok)
	}

	if _, ok := existingAliasID(aliases, "alias-res", "auth_k8s", "entity-2"); ok {
		t.Fatal("expected canonical_id mismatch to be rejected")
	}

	groupAlias := map[string]any{"id": "group-alias-id", "name": "group-alias-res", "mount_accessor": "auth_k8s", "canonical_id": "group-1"}
	id, ok = existingAliasID(groupAlias, "group-alias-res", "auth_k8s", "group-1")
	if !ok || id != "group-alias-id" {
		t.Fatalf("expected matching group alias id, got id=%q ok=%v", id, ok)
	}

	if _, ok := existingAliasID(nil, "alias-res", "auth_k8s", "entity-1"); ok {
		t.Fatal("expected nil aliases to miss")
	}
}

func TestAliasIDFromCreateResult(t *testing.T) {
	id, err := aliasIDFromCreateResult(&vault.Secret{Data: map[string]any{"id": "created-id"}}, "entity alias", "alias-res")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "created-id" {
		t.Fatalf("got id %q", id)
	}

	if _, err := aliasIDFromCreateResult(nil, "entity alias", "alias-res"); err == nil {
		t.Fatal("expected error for nil create result")
	}
	if _, err := aliasIDFromCreateResult(&vault.Secret{}, "group alias", "alias-res"); err == nil {
		t.Fatal("expected error for create result with no data")
	}
	if _, err := aliasIDFromCreateResult(&vault.Secret{Data: map[string]any{}}, "group alias", "alias-res"); err == nil {
		t.Fatal("expected error for create result with empty id")
	}
}
