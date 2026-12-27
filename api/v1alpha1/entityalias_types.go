/*
Copyright 2021.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"context"
	"errors"

	vaultutils "github.com/redhat-cop/vault-config-operator/api/v1alpha1/utils"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// EntityAliasSpec defines the desired state of EntityAlias
type EntityAliasSpec struct {
	// Connection represents the information needed to connect to Vault. This operator uses the standard Vault environment variables to connect to Vault. If you need to override those settings and for example connect to a different Vault instance, you can do with this section of the CR.
	// +kubebuilder:validation:Optional
	Connection *vaultutils.VaultConnection `json:"connection,omitempty"`

	// Authentication is the kube auth configuration to be used to execute this request
	// +kubebuilder:validation:Optional
	Authentication vaultutils.KubeAuthConfiguration `json:"authentication,omitempty"`

	EntityAliasConfig `json:",inline" vault:",inline"`

	retrievedMountAccessor string `json:"-"`

	retrievedCanonicalID string `json:"-"`

	retrievedAliasID string `json:"-"`

	retrievedName string `json:"-"`

	// The name of the object created in Vault. If this is specified it takes precedence over {metadata.name}.
	// This value is sent verbatim to Vault's identity alias API and must match the external IdP's
	// claim value exactly. Unlike metadata.name, it is not subject to Kubernetes naming rules.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	// +kubebuilder:validation:Pattern:=`^[ -~]+$`
	Name string `json:"name,omitempty"`
}

type EntityAliasConfig struct {
	// AuthEngineMountPath is the path where the auth engine is mounted
	// +kubebuilder:validation:Optional
	AuthEngineMountPath string `json:"authEngineMountPath,omitempty" vault:"-"`

	// EntityName is the name of the entity to which this alias belongs
	// +kubebuilder:validation:Optional
	EntityName string `json:"entityName,omitempty" vault:"-"`

	// CustomMetadata is a map of arbitrary string to string valued user-provided metadata meant to describe the alias.
	// +kubebuilder:validation:Optional
	// +mapType=granular
	CustomMetadata map[string]string `json:"customMetadata,omitempty" vault:"custom_metadata,omitempty"`
}

// EntityAliasStatus defines the observed state of EntityAlias
type EntityAliasStatus struct {
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty" vault:"-"`

	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// EntityAlias is the Schema for the entityaliases API
type EntityAlias struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EntityAliasSpec   `json:"spec,omitempty"`
	Status EntityAliasStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// EntityAliasList contains a list of EntityAlias
type EntityAliasList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EntityAlias `json:"items"`
}

func init() {
	SchemeBuilder.Register(&EntityAlias{}, &EntityAliasList{})
}

var _ vaultutils.VaultObject = &EntityAlias{}
var _ vaultutils.ConditionsAware = &EntityAlias{}

func (m *EntityAlias) GetConditions() []metav1.Condition {
	return m.Status.Conditions
}

func (d *EntityAlias) IsDeletable() bool {
	return true
}

func (m *EntityAlias) SetConditions(conditions []metav1.Condition) {
	m.Status.Conditions = conditions
}

func (d *EntityAlias) GetVaultConnection() *vaultutils.VaultConnection {
	return d.Spec.Connection
}

func (d *EntityAlias) GetPath() string {
	return vaultutils.CleansePath("/identity/entity-alias/id/" + d.Status.ID)
}

func (d *EntityAlias) GetPayload() map[string]any {
	return d.Spec.toMap()
}

func (i *EntityAliasSpec) toMap() map[string]any {
	payload := vaultutils.StructToVaultPayload(i)
	payload["name"] = i.retrievedName
	payload["id"] = i.retrievedAliasID
	payload["mount_accessor"] = i.retrievedMountAccessor
	payload["canonical_id"] = i.retrievedCanonicalID
	return payload
}

func (d *EntityAlias) PrepareInternalValues(context context.Context, object client.Object) error {
	log := log.FromContext(context)
	// let find the auth engine mount accessor
	secret, found, err := vaultutils.ReadSecret(context, vaultutils.CleansePath("sys/auth/"+d.Spec.AuthEngineMountPath))
	if err != nil {
		log.Error(err, "unable to retrieve authEngineMount", "path", d.Spec.AuthEngineMountPath)
		return err
	}
	if !found {
		err = errors.New("auth engine not found")
		log.Error(err, "authEngineMount not found at path", "path", d.Spec.AuthEngineMountPath)
		return err
	}
	mountAccessor := secret.Data["accessor"].(string)

	secret, found, err = vaultutils.ReadSecret(context, vaultutils.CleansePath("/identity/entity/name/"+d.Spec.EntityName))
	if err != nil {
		log.Error(err, "unable to retrieve entity", "name", d.Spec.EntityName)
		return err
	}
	if !found {
		err = errors.New("entity not found")
		log.Error(err, "entity not found", "name", d.Spec.EntityName)
		return err
	}
	canonicalID := secret.Data["id"].(string)
	name := vaultutils.ResourceName(d.Spec.Name, d.Name)

	if d.Status.ID == "" {
		id, err := d.resolveEntityAliasID(context, secret.Data["aliases"], name, mountAccessor, canonicalID)
		if err != nil {
			return err
		}
		if err := persistAliasStatusID(context, d, id, func(aliasID string) {
			d.Status.ID = aliasID
		}, func(fresh client.Object) {
			d.Status.Conditions = fresh.(*EntityAlias).Status.Conditions
		}); err != nil {
			return err
		}
	}

	// Status().Update() overwrites the local object, clearing non-persisted fields
	d.Spec.retrievedMountAccessor = mountAccessor
	d.Spec.retrievedCanonicalID = canonicalID
	d.Spec.retrievedAliasID = d.Status.ID
	d.Spec.retrievedName = name
	return nil
}

func (d *EntityAlias) resolveEntityAliasID(context context.Context, aliases any, name, mountAccessor, canonicalID string) (string, error) {
	log := log.FromContext(context)
	if id, ok := existingAliasID(aliases, name, mountAccessor, canonicalID); ok {
		log.V(1).Info("reuse existing entity alias", "id", id)
		return id, nil
	}

	// Vault identity alias APIs are asymmetric: create happens here, later
	// updates go through identity/entity-alias/id/<id>.
	payload := map[string]any{
		"name":           name,
		"mount_accessor": mountAccessor,
		"canonical_id":   canonicalID,
	}
	if len(d.Spec.CustomMetadata) > 0 {
		payload["custom_metadata"] = d.Spec.CustomMetadata
	}
	log.V(1).Info("create entity alias", "payload", payload)
	vaultClient := vaultutils.VaultClientFromContext(context)
	result, err := vaultClient.Logical().Write("/identity/entity-alias", payload)
	if err != nil {
		if id, ok := d.lookupExistingEntityAliasID(context, name, mountAccessor, canonicalID); ok {
			log.V(1).Info("reuse existing entity alias after create error", "id", id)
			return id, nil
		}
		log.Error(err, "unable to create entity alias", "entity alias", d.Spec)
		return "", err
	}
	id, err := aliasIDFromCreateResult(result, "entity alias", name)
	if err != nil {
		// Vault returns 204 with an empty body when the same alias already exists.
		if recovered, ok := d.lookupExistingEntityAliasID(context, name, mountAccessor, canonicalID); ok {
			log.V(1).Info("reuse existing entity alias after empty create response", "id", recovered)
			return recovered, nil
		}
		log.Error(err, "unable to create entity alias", "entity alias", d.Spec)
		return "", err
	}
	return id, nil
}

func (d *EntityAlias) lookupExistingEntityAliasID(context context.Context, name, mountAccessor, canonicalID string) (string, bool) {
	secret, found, err := vaultutils.ReadSecret(context, vaultutils.CleansePath("/identity/entity/name/"+d.Spec.EntityName))
	if err != nil || !found {
		return "", false
	}
	return existingAliasID(secret.Data["aliases"], name, mountAccessor, canonicalID)
}

func (d *EntityAlias) GetKubeAuthConfiguration() *vaultutils.KubeAuthConfiguration {
	return &d.Spec.Authentication
}
