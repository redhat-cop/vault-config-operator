package v1alpha1

import (
	"encoding/json"
	"reflect"
	"testing"

	vaultutils "github.com/redhat-cop/vault-config-operator/api/v1alpha1/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestKubernetesAuthEngineRoleGetPath(t *testing.T) {
	tests := []struct {
		name         string
		role         *KubernetesAuthEngineRole
		expectedPath string
	}{
		{
			name: "with spec.name specified",
			role: &KubernetesAuthEngineRole{
				ObjectMeta: metav1.ObjectMeta{Name: "meta-name"},
				Spec: KubernetesAuthEngineRoleSpec{
					Path: "kubernetes",
					Name: "custom-name",
				},
			},
			expectedPath: "auth/kubernetes/role/custom-name",
		},
		{
			name: "without spec.name falls back to metadata.name",
			role: &KubernetesAuthEngineRole{
				ObjectMeta: metav1.ObjectMeta{Name: "meta-name"},
				Spec: KubernetesAuthEngineRoleSpec{
					Path: "kubernetes",
				},
			},
			expectedPath: "auth/kubernetes/role/meta-name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.role.GetPath()
			if result != tt.expectedPath {
				t.Errorf("GetPath() = %v, expected %v", result, tt.expectedPath)
			}
		})
	}
}

func TestVRoleToMap(t *testing.T) {
	aud := "my-audience"
	role := VRole{
		TargetServiceAccounts: []string{"sa1", "sa2"},
		Audience:              &aud,
		AliasNameSource:       "serviceaccount_uid",
		TokenTTL:              3600,
		TokenMaxTTL:           86400,
		Policies:              []string{"policy1", "policy2"},
		TokenBoundCIDRs:       []string{"10.0.0.0/8"},
		TokenExplicitMaxTTL:   0,
		TokenNoDefaultPolicy:  false,
		TokenNumUses:          0,
		TokenPeriod:           0,
		TokenType:             "default",
	}

	result := role.toMap()

	if len(result) != 12 {
		t.Errorf("expected 12 keys in map (with audience), got %d", len(result))
	}

	expected := map[string]any{
		"bound_service_account_names": []any{"sa1", "sa2"},
		"alias_name_source":           "serviceaccount_uid",
		"audience":                    aud,
		"token_ttl":                   json.Number("3600"),
		"token_max_ttl":               json.Number("86400"),
		"token_policies":              []any{"policy1", "policy2"},
		"token_bound_cidrs":           []any{"10.0.0.0/8"},
		"token_explicit_max_ttl":      json.Number("0"),
		"token_no_default_policy":     false,
		"token_num_uses":              0,
		"token_period":                json.Number("0"),
		"token_type":                  "default",
	}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("toMap() mismatch:\n  got  %v\n  want %v", result, expected)
	}
}

func TestVRoleToMapAudienceNil(t *testing.T) {
	role := VRole{
		TargetServiceAccounts: []string{"default"},
		Policies:              []string{"reader"},
	}

	result := role.toMap()

	if _, exists := result["audience"]; exists {
		t.Error("expected no 'audience' key when Audience is nil")
	}

	if len(result) != 11 {
		t.Errorf("expected 11 keys in map (without audience), got %d", len(result))
	}
}

func TestVRoleToMapAudienceSet(t *testing.T) {
	aud := "my-aud"
	role := VRole{
		TargetServiceAccounts: []string{"default"},
		Audience:              &aud,
		Policies:              []string{"reader"},
	}

	result := role.toMap()

	audVal, exists := result["audience"]
	if !exists {
		t.Fatal("expected 'audience' key when Audience is non-nil")
	}

	audStr, ok := audVal.(string)
	if !ok {
		t.Fatalf("expected audience value to be string, got %T", audVal)
	}
	if audStr != "my-aud" {
		t.Errorf("expected audience value 'my-aud', got '%s'", audStr)
	}

	if len(result) != 12 {
		t.Errorf("expected 12 keys in map (with audience), got %d", len(result))
	}
}

func TestKubernetesAuthEngineRoleGetPayloadStaticNamespaces(t *testing.T) {
	role := baseKubernetesAuthEngineRole()
	role.Spec.TargetNamespaces = vaultutils.TargetNamespaceConfig{
		TargetNamespaces: []string{"ns-a", "ns-b"},
	}

	result := role.GetPayload()

	expectedNamespaces := []any{"ns-a", "ns-b"}
	if !reflect.DeepEqual(result["bound_service_account_namespaces"], expectedNamespaces) {
		t.Errorf("bound_service_account_namespaces = %v, want %v", result["bound_service_account_namespaces"], expectedNamespaces)
	}
	if result["bound_service_account_namespace_selector"] != "" {
		t.Errorf("bound_service_account_namespace_selector = %v, want empty string", result["bound_service_account_namespace_selector"])
	}
}

func TestKubernetesAuthEngineRoleGetPayloadMatchLabelsSelector(t *testing.T) {
	role := baseKubernetesAuthEngineRole()
	role.Spec.TargetNamespaces = vaultutils.TargetNamespaceConfig{
		TargetNamespaceSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{"env": "prod"},
		},
	}

	result := role.GetPayload()

	if !reflect.DeepEqual(result["bound_service_account_namespaces"], []any{}) {
		t.Errorf("bound_service_account_namespaces = %v, want empty list", result["bound_service_account_namespaces"])
	}

	selector, ok := result["bound_service_account_namespace_selector"].(string)
	if !ok {
		t.Fatalf("bound_service_account_namespace_selector type = %T, want string", result["bound_service_account_namespace_selector"])
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(selector), &decoded); err != nil {
		t.Fatalf("selector is not JSON: %v (%q)", err, selector)
	}

	expected := map[string]any{
		"matchLabels": map[string]any{"env": "prod"},
	}
	if !reflect.DeepEqual(decoded, expected) {
		t.Errorf("selector JSON = %v, want %v", decoded, expected)
	}
	if selector == "" {
		t.Error("expected non-empty selector JSON")
	}
}

func TestKubernetesAuthEngineRoleGetPayloadEmptySelector(t *testing.T) {
	role := baseKubernetesAuthEngineRole()
	role.Spec.TargetNamespaces = vaultutils.TargetNamespaceConfig{
		TargetNamespaceSelector: &metav1.LabelSelector{},
	}

	result := role.GetPayload()

	if !reflect.DeepEqual(result["bound_service_account_namespaces"], []any{}) {
		t.Errorf("bound_service_account_namespaces = %v, want empty list", result["bound_service_account_namespaces"])
	}

	selector, ok := result["bound_service_account_namespace_selector"].(string)
	if !ok {
		t.Fatalf("bound_service_account_namespace_selector type = %T, want string", result["bound_service_account_namespace_selector"])
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(selector), &decoded); err != nil {
		t.Fatalf("selector is not JSON: %v (%q)", err, selector)
	}
	if !reflect.DeepEqual(decoded, map[string]any{}) {
		t.Errorf("selector JSON = %v, want empty object", decoded)
	}
}

func TestKubernetesAuthEngineRoleGetPayloadSelectorDoesNotWritePlaceholder(t *testing.T) {
	role := baseKubernetesAuthEngineRole()
	role.Spec.TargetNamespaces = vaultutils.TargetNamespaceConfig{
		TargetNamespaceSelector: &metav1.LabelSelector{
			MatchLabels: map[string]string{"env": "staging"},
		},
	}

	result := role.GetPayload()

	namespaces, ok := result["bound_service_account_namespaces"].([]any)
	if !ok {
		t.Fatalf("bound_service_account_namespaces type = %T, want []any", result["bound_service_account_namespaces"])
	}
	for _, ns := range namespaces {
		if ns == "__no_namespace__" {
			t.Fatal("selector payload must not write the __no_namespace__ placeholder")
		}
	}
	if len(namespaces) != 0 {
		t.Errorf("selector payload namespaces = %v, want empty list", namespaces)
	}
}

func kubernetesAuthEngineRoleVaultPayload(namespaces []any, selector string) map[string]any {
	return map[string]any{
		"bound_service_account_names":              []any{"sa1"},
		"bound_service_account_namespaces":         namespaces,
		"bound_service_account_namespace_selector": selector,
		"alias_name_source":                        "serviceaccount_uid",
		"token_ttl":                                json.Number("0"),
		"token_max_ttl":                            json.Number("0"),
		"token_policies":                           []any{"policy1"},
		"token_bound_cidrs":                        []any{},
		"token_explicit_max_ttl":                   json.Number("0"),
		"token_no_default_policy":                  false,
		"token_num_uses":                           0,
		"token_period":                             json.Number("0"),
		"token_type":                               "default",
	}
}

func TestKubernetesAuthEngineRoleIsEquivalentMatching(t *testing.T) {
	role := &KubernetesAuthEngineRole{
		Spec: KubernetesAuthEngineRoleSpec{
			VRole: VRole{
				TargetServiceAccounts: []string{"sa1"},
				AliasNameSource:       "serviceaccount_uid",
				Policies:              []string{"policy1"},
				TokenType:             "default",
			},
			TargetNamespaces: vaultutils.TargetNamespaceConfig{
				TargetNamespaces: []string{"default"},
			},
		},
	}

	payload := kubernetesAuthEngineRoleVaultPayload([]any{"default"}, "")

	if !vaultutils.IsEquivalentToDesiredState(role, payload) {
		t.Error("expected matching payload to be equivalent")
	}
}

func TestKubernetesAuthEngineRoleIsEquivalentNonMatching(t *testing.T) {
	role := &KubernetesAuthEngineRole{
		Spec: KubernetesAuthEngineRoleSpec{
			VRole: VRole{
				TargetServiceAccounts: []string{"sa1"},
				AliasNameSource:       "serviceaccount_uid",
				Policies:              []string{"policy1"},
				TokenType:             "default",
			},
			TargetNamespaces: vaultutils.TargetNamespaceConfig{
				TargetNamespaces: []string{"default"},
			},
		},
	}

	payload := kubernetesAuthEngineRoleVaultPayload([]any{"default"}, "")
	payload["alias_name_source"] = "serviceaccount_name"

	if vaultutils.IsEquivalentToDesiredState(role, payload) {
		t.Error("expected non-matching payload (different alias_name_source) to NOT be equivalent")
	}
}

func TestKubernetesAuthEngineRoleIsEquivalentExtraFields(t *testing.T) {
	role := &KubernetesAuthEngineRole{
		Spec: KubernetesAuthEngineRoleSpec{
			VRole: VRole{
				TargetServiceAccounts: []string{"sa1"},
				AliasNameSource:       "serviceaccount_uid",
				Policies:              []string{"policy1"},
				TokenType:             "default",
			},
			TargetNamespaces: vaultutils.TargetNamespaceConfig{
				TargetNamespaces: []string{"default"},
			},
		},
	}

	payload := kubernetesAuthEngineRoleVaultPayload([]any{"default"}, "")
	payload["extra_vault_field"] = "unexpected"

	if !vaultutils.IsEquivalentToDesiredState(role, payload) {
		t.Error("expected extra fields to be ignored by filterPayloadToDesiredKeys")
	}
}

func TestKubernetesAuthEngineRoleIsDeletable(t *testing.T) {
	role := &KubernetesAuthEngineRole{}
	if !role.IsDeletable() {
		t.Error("expected KubernetesAuthEngineRole to be deletable")
	}
}

func TestKubernetesAuthEngineRoleConditions(t *testing.T) {
	role := &KubernetesAuthEngineRole{}

	conditions := []metav1.Condition{
		{
			Type:   "ReconcileSuccessful",
			Status: metav1.ConditionTrue,
		},
	}

	role.SetConditions(conditions)
	got := role.GetConditions()

	if len(got) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(got))
	}
	if got[0].Type != "ReconcileSuccessful" {
		t.Errorf("expected condition type 'ReconcileSuccessful', got %v", got[0].Type)
	}
	if got[0].Status != metav1.ConditionTrue {
		t.Errorf("expected condition status True, got %v", got[0].Status)
	}
}

func baseKubernetesAuthEngineRole() *KubernetesAuthEngineRole {
	return &KubernetesAuthEngineRole{
		ObjectMeta: metav1.ObjectMeta{Name: "kar", Namespace: "default"},
		Spec: KubernetesAuthEngineRoleSpec{
			Path: "kubernetes",
			VRole: VRole{
				TargetServiceAccounts: []string{"default"},
				Policies:              []string{"p1"},
			},
		},
	}
}
