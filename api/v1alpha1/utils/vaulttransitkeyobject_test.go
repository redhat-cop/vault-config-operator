package utils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	vault "github.com/hashicorp/vault/api"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
)

// mockTransitKeyObject implements VaultTransitKeyObject for testing.
type mockTransitKeyObject struct {
	path          string
	payload       map[string]any
	configPath    string
	configPayload map[string]any
	equivalent    bool
}

func (m *mockTransitKeyObject) GetPath() string                  { return m.path }
func (m *mockTransitKeyObject) GetPayload() map[string]any       { return m.payload }
func (m *mockTransitKeyObject) GetConfigPath() string            { return m.configPath }
func (m *mockTransitKeyObject) GetConfigPayload() map[string]any { return m.configPayload }
func (m *mockTransitKeyObject) IsEquivalentToDesiredState(_ map[string]any) bool {
	return m.equivalent
}
func (m *mockTransitKeyObject) IsDeletable() bool                                { return true }
func (m *mockTransitKeyObject) GetKubeAuthConfiguration() *KubeAuthConfiguration { return nil }
func (m *mockTransitKeyObject) GetVaultConnection() *VaultConnection             { return nil }

func TestTransitKeyCreateOrUpdate_CreatesKeyAndAppliesConfig(t *testing.T) {
	store := newFakeVaultStore()
	vaultClient, ts := newTestClient(t, store)
	defer ts.Close()

	obj := &mockTransitKeyObject{
		path:       "transit/keys/mykey",
		payload:    map[string]any{"type": "aes256-gcm96"},
		configPath: "transit/keys/mykey/config",
		configPayload: map[string]any{
			"min_decryption_version": 1,
			"min_encryption_version": 1,
			"deletion_allowed":       true,
		},
		equivalent: false,
	}
	ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}
	ctx := newTestContext(vaultClient)

	err := ve.CreateOrUpdate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	created, ok := store.get("transit/keys/mykey")
	if !ok {
		t.Fatal("expected key to be created at transit/keys/mykey")
	}
	if created["type"] != "aes256-gcm96" {
		t.Errorf("expected type=aes256-gcm96, got %v", created["type"])
	}

	config, ok := store.get("transit/keys/mykey/config")
	if !ok {
		t.Fatal("expected config to be written at transit/keys/mykey/config")
	}
	if config["deletion_allowed"] != true {
		t.Errorf("expected deletion_allowed=true, got %v", config["deletion_allowed"])
	}
	if config["min_decryption_version"] != float64(1) {
		t.Errorf("expected min_decryption_version=1, got %v", config["min_decryption_version"])
	}
	if config["min_encryption_version"] != float64(1) {
		t.Errorf("expected min_encryption_version=1, got %v", config["min_encryption_version"])
	}
}

func TestTransitKeyCreateOrUpdate_UpdatesConfigWhenDrifted(t *testing.T) {
	store := newFakeVaultStore()
	store.set("transit/keys/mykey", map[string]any{"type": "aes256-gcm96"})
	vaultClient, ts := newTestClient(t, store)
	defer ts.Close()

	obj := &mockTransitKeyObject{
		path:       "transit/keys/mykey",
		payload:    map[string]any{"type": "aes256-gcm96"},
		configPath: "transit/keys/mykey/config",
		configPayload: map[string]any{
			"min_decryption_version": 2,
			"deletion_allowed":       true,
		},
		equivalent: false,
	}
	ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}
	ctx := newTestContext(vaultClient)

	err := ve.CreateOrUpdate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	config, ok := store.get("transit/keys/mykey/config")
	if !ok {
		t.Fatal("expected config to be written at transit/keys/mykey/config")
	}
	if config["min_decryption_version"] != float64(2) {
		t.Errorf("expected min_decryption_version=2, got %v", config["min_decryption_version"])
	}
	if config["deletion_allowed"] != true {
		t.Errorf("expected deletion_allowed=true, got %v", config["deletion_allowed"])
	}
}

func TestTransitKeyCreateOrUpdate_NoOpWhenEquivalent(t *testing.T) {
	store := newFakeVaultStore()
	store.set("transit/keys/mykey", map[string]any{"type": "aes256-gcm96"})
	vaultClient, ts := newTestClient(t, store)
	defer ts.Close()

	obj := &mockTransitKeyObject{
		path:          "transit/keys/mykey",
		payload:       map[string]any{"type": "aes256-gcm96"},
		configPath:    "transit/keys/mykey/config",
		configPayload: map[string]any{"deletion_allowed": false},
		equivalent:    true,
	}
	ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}
	ctx := newTestContext(vaultClient)

	err := ve.CreateOrUpdate(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok := store.get("transit/keys/mykey/config")
	if ok {
		t.Error("expected no config write when state is equivalent")
	}
}

func TestTransitKeyDeleteIfExists_DeletesKey(t *testing.T) {
	store := newFakeVaultStore()
	store.set("transit/keys/mykey", map[string]any{"type": "aes256-gcm96"})
	vaultClient, ts := newTestClient(t, store)
	defer ts.Close()

	obj := &mockTransitKeyObject{
		path:       "transit/keys/mykey",
		configPath: "transit/keys/mykey/config",
	}
	ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}
	ctx := newTestContext(vaultClient)

	err := ve.DeleteIfExists(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := store.get("transit/keys/mykey"); ok {
		t.Fatal("expected key to be gone from Vault after delete")
	}
}

func TestTransitKeyDeleteIfExists_VaultResponses(t *testing.T) {
	// Independent Vault 2.0.4 error strings captured from live DELETE /v1/transit/keys/<name>.
	const missingKey400 = "error deleting policy mykey: could not delete key; not found"
	const deletionNotAllowed400 = "error deleting policy mykey: deletion is not allowed for this key"

	tests := []struct {
		name        string
		status      int
		vaultErrors []string
		wantErr     bool
		errContains string
	}{
		{
			name:    "missing key 404 is success",
			status:  http.StatusNotFound,
			wantErr: false,
		},
		{
			name:        "missing key 400 is success",
			status:      http.StatusBadRequest,
			vaultErrors: []string{missingKey400},
			wantErr:     false,
		},
		{
			name:        "deletion not allowed stays an error",
			status:      http.StatusBadRequest,
			vaultErrors: []string{deletionNotAllowed400},
			wantErr:     true,
			errContains: "deletion is not allowed for this key",
		},
		{
			name:        "other client error stays an error",
			status:      http.StatusForbidden,
			vaultErrors: []string{"permission denied"},
			wantErr:     true,
			errContains: "permission denied",
		},
		{
			name:        "server error stays an error",
			status:      http.StatusInternalServerError,
			vaultErrors: []string{"internal error"},
			wantErr:     true,
			errContains: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vaultClient, ts := newVaultDeleteStatusClient(t, tt.status, tt.vaultErrors)
			defer ts.Close()

			obj := &mockTransitKeyObject{
				path:       "transit/keys/mykey",
				configPath: "transit/keys/mykey/config",
			}
			ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}

			err := ve.DeleteIfExists(newTestContext(vaultClient))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for HTTP %d, got nil", tt.status)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("expected error containing %q, got %v", tt.errContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func newVaultDeleteStatusClient(t *testing.T, status int, vaultErrors []string) (*vault.Client, *httptest.Server) {
	t.Helper()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if len(vaultErrors) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"errors": vaultErrors})
			return
		}
		w.WriteHeader(status)
	})
	ts := httptest.NewServer(handler)
	cfg := vault.DefaultConfig()
	cfg.Address = ts.URL
	vaultClient, err := vault.NewClient(cfg)
	if err != nil {
		t.Fatalf("failed to create vault client: %v", err)
	}
	return vaultClient, ts
}

func TestTransitKeyCreateOrUpdate_ConfigFailureAfterCreate_RollsBackKey(t *testing.T) {
	var mu sync.Mutex
	data := map[string]map[string]any{}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path[len("/v1/"):]
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			v, ok := data[path]
			mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			resp := map[string]any{"data": v}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		case http.MethodPut, http.MethodPost:
			if path == "transit/keys/mykey/config" {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]any{"errors": []string{"permission denied"}})
				return
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			mu.Lock()
			data[path] = body
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case http.MethodDelete:
			mu.Lock()
			delete(data, path)
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	ts := httptest.NewServer(handler)
	defer ts.Close()

	cfg := vault.DefaultConfig()
	cfg.Address = ts.URL
	vaultClient, err := vault.NewClient(cfg)
	if err != nil {
		t.Fatalf("failed to create vault client: %v", err)
	}

	obj := &mockTransitKeyObject{
		path:       "transit/keys/mykey",
		payload:    map[string]any{"type": "aes256-gcm96"},
		configPath: "transit/keys/mykey/config",
		configPayload: map[string]any{
			"min_decryption_version": 1,
			"deletion_allowed":       true,
		},
		equivalent: false,
	}
	ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}
	ctx := newTestContext(vaultClient)

	err = ve.CreateOrUpdate(ctx)
	if err == nil {
		t.Fatal("expected error when config write fails after create, got nil")
	}

	mu.Lock()
	_, keyExists := data["transit/keys/mykey"]
	mu.Unlock()
	if keyExists {
		t.Fatal("expected key to be rolled back (deleted) after config failure, but it still exists")
	}
}

func TestTransitKeyCreateOrUpdate_ConfigFailureAfterCreate_RollbackTreatsMissingKeyAsSuccess(t *testing.T) {
	// Independent Vault 2.0.4 error string captured from live DELETE of a missing Transit key.
	const missingKey400 = "error deleting policy mykey: could not delete key; not found"

	tests := []struct {
		name         string
		deleteStatus int
		vaultErrors  []string
	}{
		{name: "rollback missing key 404", deleteStatus: http.StatusNotFound},
		{name: "rollback missing key 400", deleteStatus: http.StatusBadRequest, vaultErrors: []string{missingKey400}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var mu sync.Mutex
			data := map[string]map[string]any{}
			deleteCalled := false

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := r.URL.Path[len("/v1/"):]
				switch r.Method {
				case http.MethodGet:
					mu.Lock()
					v, ok := data[path]
					mu.Unlock()
					if !ok {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					resp := map[string]any{"data": v}
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(resp)
				case http.MethodPut, http.MethodPost:
					if path == "transit/keys/mykey/config" {
						w.WriteHeader(http.StatusInternalServerError)
						_ = json.NewEncoder(w).Encode(map[string]any{"errors": []string{"permission denied"}})
						return
					}
					var body map[string]any
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					mu.Lock()
					data[path] = body
					mu.Unlock()
					w.WriteHeader(http.StatusNoContent)
				case http.MethodDelete:
					mu.Lock()
					deleteCalled = true
					delete(data, path)
					mu.Unlock()
					if len(tt.vaultErrors) > 0 {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(tt.deleteStatus)
						_ = json.NewEncoder(w).Encode(map[string]any{"errors": tt.vaultErrors})
						return
					}
					w.WriteHeader(tt.deleteStatus)
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			})

			ts := httptest.NewServer(handler)
			defer ts.Close()

			cfg := vault.DefaultConfig()
			cfg.Address = ts.URL
			vaultClient, err := vault.NewClient(cfg)
			if err != nil {
				t.Fatalf("failed to create vault client: %v", err)
			}

			obj := &mockTransitKeyObject{
				path:       "transit/keys/mykey",
				payload:    map[string]any{"type": "aes256-gcm96"},
				configPath: "transit/keys/mykey/config",
				configPayload: map[string]any{
					"min_decryption_version": 1,
					"deletion_allowed":       true,
				},
				equivalent: false,
			}
			ve := &VaultTransitKeyEndpoint{transitKeyObject: obj}

			var logBuf bytes.Buffer
			ctx := log.IntoContext(newTestContext(vaultClient), zap.New(zap.WriteTo(&logBuf), zap.UseDevMode(true)))

			err = ve.CreateOrUpdate(ctx)
			if err == nil {
				t.Fatal("expected error when config write fails after create, got nil")
			}

			mu.Lock()
			called := deleteCalled
			mu.Unlock()
			if !called {
				t.Fatal("expected create-time rollback to attempt Transit key delete")
			}
			if strings.Contains(logBuf.String(), "best-effort rollback failed") {
				t.Fatalf("expected missing-key rollback delete to count as success, logs:\n%s", logBuf.String())
			}
		})
	}
}
