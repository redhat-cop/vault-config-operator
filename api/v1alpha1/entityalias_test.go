package v1alpha1

import (
	"net/http"
	"strings"
	"testing"

	vaultutils "github.com/redhat-cop/vault-config-operator/api/v1alpha1/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func TestEntityAliasGetPath(t *testing.T) {
	ea := &EntityAlias{
		Status: EntityAliasStatus{
			ID: "abc-123",
		},
	}

	result := ea.GetPath()
	expected := "identity/entity-alias/id/abc-123"
	if result != expected {
		t.Errorf("GetPath() = %v, expected %v", result, expected)
	}
}

func TestEntityAliasGetPathEmptyID(t *testing.T) {
	ea := &EntityAlias{}
	result := ea.GetPath()
	expected := "identity/entity-alias/id"
	if result != expected {
		t.Errorf("GetPath() with empty ID = %v, expected %v", result, expected)
	}
}

func TestEntityAliasToMapWithCustomMetadata(t *testing.T) {
	spec := &EntityAliasSpec{
		retrievedName:          "my-alias",
		retrievedAliasID:       "alias-id-1",
		retrievedMountAccessor: "auth_kubernetes_abc",
		retrievedCanonicalID:   "canonical-id-1",
		EntityAliasConfig: EntityAliasConfig{
			CustomMetadata: map[string]string{"env": "prod", "team": "platform"},
		},
	}

	m := spec.toMap()

	if len(m) != 5 {
		t.Errorf("expected 5 keys (with custom_metadata), got %d", len(m))
	}
	if m["name"] != "my-alias" {
		t.Errorf("expected name 'my-alias', got %v", m["name"])
	}
	if m["id"] != "alias-id-1" {
		t.Errorf("expected id 'alias-id-1', got %v", m["id"])
	}
	if m["mount_accessor"] != "auth_kubernetes_abc" {
		t.Errorf("expected mount_accessor 'auth_kubernetes_abc', got %v", m["mount_accessor"])
	}
	if m["canonical_id"] != "canonical-id-1" {
		t.Errorf("expected canonical_id 'canonical-id-1', got %v", m["canonical_id"])
	}
	cm, ok := m["custom_metadata"].(map[string]string)
	if !ok {
		t.Fatal("expected custom_metadata to be map[string]string")
	}
	if cm["env"] != "prod" {
		t.Errorf("expected custom_metadata[env] = 'prod', got %v", cm["env"])
	}
}

func TestEntityAliasToMapWithoutCustomMetadata(t *testing.T) {
	spec := &EntityAliasSpec{
		retrievedName:          "my-alias",
		retrievedAliasID:       "alias-id-1",
		retrievedMountAccessor: "auth_kubernetes_abc",
		retrievedCanonicalID:   "canonical-id-1",
	}

	m := spec.toMap()

	if len(m) != 4 {
		t.Errorf("expected 4 keys (without custom_metadata), got %d", len(m))
	}
	if _, ok := m["custom_metadata"]; ok {
		t.Error("expected custom_metadata to be absent when CustomMetadata is empty")
	}
}

func TestEntityAliasIsEquivalentMatching(t *testing.T) {
	ea := &EntityAlias{
		Spec: EntityAliasSpec{
			retrievedName:          "my-alias",
			retrievedAliasID:       "alias-id-1",
			retrievedMountAccessor: "auth_kubernetes_abc",
			retrievedCanonicalID:   "canonical-id-1",
		},
	}

	// 8 Vault-only keys are deleted before comparison
	payload := map[string]any{
		"name":                      "my-alias",
		"id":                        "alias-id-1",
		"mount_accessor":            "auth_kubernetes_abc",
		"canonical_id":              "canonical-id-1",
		"creation_time":             "2024-01-01T00:00:00Z",
		"last_update_time":          "2024-01-02T00:00:00Z",
		"merged_from_canonical_ids": nil,
		"metadata":                  nil,
		"mount_path":                "auth/kubernetes/",
		"mount_type":                "kubernetes",
		"local":                     false,
		"namespace_id":              "root",
	}
	if !vaultutils.IsEquivalentToDesiredState(ea, payload) {
		t.Error("expected matching payload (with 8 Vault-only keys) to be equivalent after deletion")
	}
}

func TestEntityAliasIsEquivalentMatchingWithCustomMetadata(t *testing.T) {
	ea := &EntityAlias{
		Spec: EntityAliasSpec{
			retrievedName:          "my-alias",
			retrievedAliasID:       "alias-id-1",
			retrievedMountAccessor: "auth_kubernetes_abc",
			retrievedCanonicalID:   "canonical-id-1",
			EntityAliasConfig: EntityAliasConfig{
				CustomMetadata: map[string]string{"env": "prod"},
			},
		},
	}

	payload := map[string]any{
		"name":            "my-alias",
		"id":              "alias-id-1",
		"mount_accessor":  "auth_kubernetes_abc",
		"canonical_id":    "canonical-id-1",
		"custom_metadata": map[string]string{"env": "prod"},
		"creation_time":   "2024-01-01T00:00:00Z",
		"local":           false,
	}
	if !vaultutils.IsEquivalentToDesiredState(ea, payload) {
		t.Error("expected matching payload with custom_metadata to be equivalent")
	}
}

func TestEntityAliasIsEquivalentNonMatching(t *testing.T) {
	ea := &EntityAlias{
		Spec: EntityAliasSpec{
			retrievedName:          "my-alias",
			retrievedAliasID:       "alias-id-1",
			retrievedMountAccessor: "auth_kubernetes_abc",
			retrievedCanonicalID:   "canonical-id-1",
		},
	}

	payload := map[string]any{
		"name":           "my-alias",
		"id":             "alias-id-1",
		"mount_accessor": "auth_different_accessor",
		"canonical_id":   "canonical-id-1",
	}
	if vaultutils.IsEquivalentToDesiredState(ea, payload) {
		t.Error("expected different mount_accessor to not be equivalent")
	}
}

// Payload keys not present in desiredState are filtered before comparison.
func TestEntityAliasIsEquivalentExtraFields(t *testing.T) {
	ea := &EntityAlias{
		Spec: EntityAliasSpec{
			retrievedName:          "my-alias",
			retrievedAliasID:       "alias-id-1",
			retrievedMountAccessor: "auth_kubernetes_abc",
			retrievedCanonicalID:   "canonical-id-1",
		},
	}

	payload := map[string]any{
		"name":           "my-alias",
		"id":             "alias-id-1",
		"mount_accessor": "auth_kubernetes_abc",
		"canonical_id":   "canonical-id-1",
		"unknown_field":  "unexpected",
	}
	if !vaultutils.IsEquivalentToDesiredState(ea, payload) {
		t.Error("expected true: extra keys not in desiredState are filtered from payload")
	}
}

func TestEntityAliasGetPayload(t *testing.T) {
	ea := &EntityAlias{
		Spec: EntityAliasSpec{
			retrievedName:          "my-alias",
			retrievedAliasID:       "alias-id-1",
			retrievedMountAccessor: "auth_kubernetes_abc",
			retrievedCanonicalID:   "canonical-id-1",
		},
	}

	payload := ea.GetPayload()
	if payload["name"] != "my-alias" {
		t.Errorf("GetPayload() should delegate to Spec.toMap(), got name = %v", payload["name"])
	}
}

func TestEntityAliasIsDeletable(t *testing.T) {
	ea := &EntityAlias{}
	if !ea.IsDeletable() {
		t.Error("expected EntityAlias to be deletable")
	}
}

func TestEntityAliasConditions(t *testing.T) {
	condition := metav1.Condition{
		Type:   "Ready",
		Status: metav1.ConditionTrue,
	}

	ea := &EntityAlias{}
	ea.SetConditions([]metav1.Condition{condition})
	got := ea.GetConditions()
	if len(got) != 1 || got[0].Type != "Ready" {
		t.Error("expected EntityAlias conditions to be set and retrieved")
	}
}

func TestEntityAlias_PrepareInternalValues_SuccessWithPrepopulatedStatusID(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
		Status: EntityAliasStatus{ID: "existing-alias-id"},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
	})
	vc, ts := newFakeVaultClient(t, handler)
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(), vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if ea.Spec.retrievedMountAccessor != "auth_k8s_1234" {
		t.Errorf("retrievedMountAccessor: got %q", ea.Spec.retrievedMountAccessor)
	}
	if ea.Spec.retrievedCanonicalID != "entity-uuid-567" {
		t.Errorf("retrievedCanonicalID: got %q", ea.Spec.retrievedCanonicalID)
	}
	if ea.Spec.retrievedAliasID != "existing-alias-id" {
		t.Errorf("retrievedAliasID: got %q", ea.Spec.retrievedAliasID)
	}
	if ea.Spec.retrievedName != ea.Name {
		t.Errorf("retrievedName: got %q want %q", ea.Spec.retrievedName, ea.Name)
	}
}

func TestEntityAlias_PrepareInternalValues_SpecNameOverride(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "meta-alias", Namespace: "default"},
		Spec: EntityAliasSpec{
			Name: "custom-alias",
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
		Status: EntityAliasStatus{ID: "existing-alias-id"},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
	})
	vc, ts := newFakeVaultClient(t, handler)
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(), vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if ea.Spec.retrievedName != "custom-alias" {
		t.Errorf("retrievedName: got %q want custom-alias", ea.Spec.retrievedName)
	}
}

func TestEntityAlias_PrepareInternalValues_AuthEngineNotFound(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
		Status: EntityAliasStatus{ID: "id"},
	}
	handler := newFakeVaultHandler()
	vc, ts := newFakeVaultClient(t, handler)
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(), vc)

	err := ea.PrepareInternalValues(ctx, ea)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "auth engine not found") {
		t.Fatalf("err: %v", err)
	}
}

func TestEntityAlias_PrepareInternalValues_EntityNotFound(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
		Status: EntityAliasStatus{ID: "id"},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	vc, ts := newFakeVaultClient(t, handler)
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(), vc)

	err := ea.PrepareInternalValues(ctx, ea)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "entity not found") {
		t.Fatalf("err: %v", err)
	}
}

func TestEntityAlias_PrepareInternalValues_ReusesExistingAlias(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
		"aliases": []any{
			map[string]any{"id": "existing-alias-id", "name": "alias-res", "mount_accessor": "auth_k8s_1234", "canonical_id": "entity-uuid-567"},
		},
	})
	handler.setGet("identity/entity-alias", map[string]any{"id": "new-alias-id"})
	counting := &countingVaultHandler{inner: handler}
	vc, ts := newFakeVaultClient(t, counting)
	defer ts.Close()
	kube := newFakeKubeClient(ea)
	ctx := pivContext(kube, vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if ea.Status.ID != "existing-alias-id" {
		t.Errorf("Status.ID: got %q want %q", ea.Status.ID, "existing-alias-id")
	}
	if counting.writes != 0 {
		t.Errorf("expected no Vault create, got %d writes", counting.writes)
	}
	stored := &EntityAlias{}
	if err := kube.Get(ctx, client.ObjectKeyFromObject(ea), stored); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if stored.Status.ID != "existing-alias-id" {
		t.Errorf("persisted Status.ID: got %q", stored.Status.ID)
	}
}

func TestEntityAlias_PrepareInternalValues_CreatesAliasWhenNoneMatches(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
		"aliases": []any{
			map[string]any{"id": "other-mount-alias-id", "name": "alias-res", "mount_accessor": "auth_other_mount", "canonical_id": "entity-uuid-567"},
			map[string]any{"id": "other-name-alias-id", "name": "other-name", "mount_accessor": "auth_k8s_1234", "canonical_id": "entity-uuid-567"},
			map[string]any{"id": "other-canonical-alias-id", "name": "alias-res", "mount_accessor": "auth_k8s_1234", "canonical_id": "other-entity"},
		},
	})
	handler.setGet("identity/entity-alias", map[string]any{"id": "new-alias-id"})
	counting := &countingVaultHandler{inner: handler}
	vc, ts := newFakeVaultClient(t, counting)
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(ea), vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if ea.Status.ID != "new-alias-id" {
		t.Errorf("Status.ID: got %q want %q", ea.Status.ID, "new-alias-id")
	}
	if counting.writes != 1 {
		t.Errorf("expected one Vault create, got %d writes", counting.writes)
	}
	if ea.Spec.retrievedName != "alias-res" || ea.Spec.retrievedMountAccessor != "auth_k8s_1234" || ea.Spec.retrievedCanonicalID != "entity-uuid-567" {
		t.Errorf("retrieved fields were not restored after status update: %+v", ea.Spec)
	}
}

func TestEntityAlias_PrepareInternalValues_EmptyCreateResponse(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
	})
	vc, ts := newFakeVaultClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/identity/entity-alias" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(ea), vc)

	err := ea.PrepareInternalValues(ctx, ea)
	if err == nil || !strings.Contains(err.Error(), "returned no id") {
		t.Fatalf("err: %v", err)
	}
}

func TestEntityAlias_PrepareInternalValues_EmptyCreateResponseReusesExistingAlias(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
	}
	reads := 0
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	vc, ts := newFakeVaultClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/identity/entity/name/my-entity":
			reads++
			data := map[string]any{"id": "entity-uuid-567"}
			if reads > 1 {
				data["aliases"] = []any{
					map[string]any{"id": "existing-alias-id", "name": "alias-res", "mount_accessor": "auth_k8s_1234", "canonical_id": "entity-uuid-567"},
				}
			}
			handler.setGet("identity/entity/name/my-entity", data)
		case r.URL.Path == "/v1/identity/entity-alias":
			w.WriteHeader(http.StatusNoContent)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()
	ctx := pivContext(newFakeKubeClient(ea), vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if ea.Status.ID != "existing-alias-id" {
		t.Errorf("Status.ID: got %q want %q", ea.Status.ID, "existing-alias-id")
	}
}

func TestEntityAlias_PrepareInternalValues_RetriesStatusConflict(t *testing.T) {
	ea := &EntityAlias{
		ObjectMeta: metav1.ObjectMeta{Name: "alias-res", Namespace: "default"},
		Spec: EntityAliasSpec{
			EntityAliasConfig: EntityAliasConfig{
				AuthEngineMountPath: "kubernetes",
				EntityName:          "my-entity",
			},
		},
	}
	handler := newFakeVaultHandler()
	handler.setGet("sys/auth/kubernetes", map[string]any{
		"accessor": "auth_k8s_1234",
		"type":     "kubernetes",
	})
	handler.setGet("identity/entity/name/my-entity", map[string]any{
		"id": "entity-uuid-567",
		"aliases": []any{
			map[string]any{"id": "existing-alias-id", "name": "alias-res", "mount_accessor": "auth_k8s_1234", "canonical_id": "entity-uuid-567"},
		},
	})
	vc, ts := newFakeVaultClient(t, handler)
	defer ts.Close()
	kube := &conflictOnceKubeClient{Client: newFakeKubeClient(ea), conflictsLeft: 1}
	ctx := pivContext(kube, vc)

	if err := ea.PrepareInternalValues(ctx, ea); err != nil {
		t.Fatalf("PrepareInternalValues: %v", err)
	}
	if kube.conflictsLeft != 0 {
		t.Fatal("expected status update conflict to be retried")
	}
	stored := &EntityAlias{}
	if err := kube.Get(ctx, client.ObjectKeyFromObject(ea), stored); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if stored.Status.ID != "existing-alias-id" {
		t.Errorf("persisted Status.ID: got %q", stored.Status.ID)
	}
}
