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

// GroupAliasSpec defines the desired state of GroupAlias
type GroupAliasSpec struct {
	// Connection represents the information needed to connect to Vault. This operator uses the standard Vault environment variables to connect to Vault. If you need to override those settings and for example connect to a different Vault instance, you can do with this section of the CR.
	// +kubebuilder:validation:Optional
	Connection *vaultutils.VaultConnection `json:"connection,omitempty"`

	// Authentication is the kube auth configuration to be used to execute this request
	// +kubebuilder:validation:Optional
	Authentication vaultutils.KubeAuthConfiguration `json:"authentication,omitempty"`

	GroupAliasConfig `json:",inline"`

	retrievedMountAccessor string `json:"-"`

	retrievedCanonicalID string `json:"-"`

	retrievedAliasID string `json:"-"`

	retrievedName string `json:"-"`

	// The name of the object created in Vault. If this is specified it takes precedence over {metadata.name}.
	// This value is sent verbatim to Vault's identity alias API and must match the external IdP's
	// group/role claim value exactly. Unlike metadata.name, it is not subject to Kubernetes naming rules.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	// +kubebuilder:validation:Pattern:=`^[ -~]+$`
	Name string `json:"name,omitempty"`
}

type GroupAliasConfig struct {
	AuthEngineMountPath string `json:"authEngineMountPath,omitempty"`
	GroupName           string `json:"groupName,omitempty"`
}

// GroupAliasStatus defines the observed state of GroupAlias
type GroupAliasStatus struct {
	// +kubebuilder:validation:Optional
	ID string `json:"id,omitempty"`

	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// GroupAlias is the Schema for the groupaliases API
type GroupAlias struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GroupAliasSpec   `json:"spec,omitempty"`
	Status GroupAliasStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// GroupAliasList contains a list of GroupAlias
type GroupAliasList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GroupAlias `json:"items"`
}

func init() {
	SchemeBuilder.Register(&GroupAlias{}, &GroupAliasList{})
}

var _ vaultutils.VaultObject = &GroupAlias{}
var _ vaultutils.ConditionsAware = &GroupAlias{}

func (m *GroupAlias) GetConditions() []metav1.Condition {
	return m.Status.Conditions
}

func (d *GroupAlias) IsDeletable() bool {
	return true
}

func (m *GroupAlias) SetConditions(conditions []metav1.Condition) {
	m.Status.Conditions = conditions
}

func (d *GroupAlias) GetVaultConnection() *vaultutils.VaultConnection {
	return d.Spec.Connection
}

func (d *GroupAlias) GetPath() string {
	return vaultutils.CleansePath("/identity/group-alias/id/" + d.Status.ID)
}

func (d *GroupAlias) GetPayload() map[string]any {
	return d.Spec.toMap()
}

func (i *GroupAliasSpec) toMap() map[string]any {
	payload := vaultutils.StructToVaultPayload(i)
	payload["name"] = i.retrievedName
	payload["id"] = i.retrievedAliasID
	payload["mount_accessor"] = i.retrievedMountAccessor
	payload["canonical_id"] = i.retrievedCanonicalID
	return payload
}

func (d *GroupAlias) PrepareInternalValues(context context.Context, object client.Object) error {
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

	secret, found, err = vaultutils.ReadSecret(context, vaultutils.CleansePath("/identity/group/name/"+d.Spec.GroupName))
	if err != nil {
		log.Error(err, "unable to retrieve group", "name", d.Spec.GroupName)
		return err
	}
	if !found {
		err = errors.New("group not found")
		log.Error(err, "group not found", "name", d.Spec.GroupName)
		return err
	}
	canonicalID := secret.Data["id"].(string)
	name := vaultutils.ResourceName(d.Spec.Name, d.Name)

	if d.Status.ID == "" {
		id, err := d.resolveGroupAliasID(context, secret.Data["alias"], name, mountAccessor, canonicalID)
		if err != nil {
			return err
		}
		if err := persistAliasStatusID(context, d, id, func(aliasID string) {
			d.Status.ID = aliasID
		}, func(fresh client.Object) {
			d.Status.Conditions = fresh.(*GroupAlias).Status.Conditions
		}); err != nil {
			return err
		}
	}

	// Set all retrieved fields after any status update to ensure they're always available
	// Status().Update() overwrites the local object, clearing non-persisted fields
	d.Spec.retrievedMountAccessor = mountAccessor
	d.Spec.retrievedCanonicalID = canonicalID
	d.Spec.retrievedAliasID = d.Status.ID
	d.Spec.retrievedName = name
	return nil
}

func (d *GroupAlias) resolveGroupAliasID(context context.Context, alias any, name, mountAccessor, canonicalID string) (string, error) {
	log := log.FromContext(context)
	if id, ok := existingAliasID(alias, name, mountAccessor, canonicalID); ok {
		log.V(1).Info("reuse existing group alias", "id", id)
		return id, nil
	}

	// Vault identity alias APIs are asymmetric: create happens here, later
	// updates go through identity/group-alias/id/<id>.
	payload := map[string]any{
		"name":           name,
		"mount_accessor": mountAccessor,
		"canonical_id":   canonicalID,
	}
	log.V(1).Info("create group alias", "payload", payload)
	vaultClient := vaultutils.VaultClientFromContext(context)
	result, err := vaultClient.Logical().Write("/identity/group-alias", payload)
	if err != nil {
		if id, ok := d.lookupExistingGroupAliasID(context, name, mountAccessor, canonicalID); ok {
			log.V(1).Info("reuse existing group alias after create error", "id", id)
			return id, nil
		}
		log.Error(err, "unable to create group alias", "group alias", d.Spec)
		return "", err
	}
	id, err := aliasIDFromCreateResult(result, "group alias", name)
	if err != nil {
		if recovered, ok := d.lookupExistingGroupAliasID(context, name, mountAccessor, canonicalID); ok {
			log.V(1).Info("reuse existing group alias after empty create response", "id", recovered)
			return recovered, nil
		}
		log.Error(err, "unable to create group alias", "group alias", d.Spec)
		return "", err
	}
	return id, nil
}

func (d *GroupAlias) lookupExistingGroupAliasID(context context.Context, name, mountAccessor, canonicalID string) (string, bool) {
	secret, found, err := vaultutils.ReadSecret(context, vaultutils.CleansePath("/identity/group/name/"+d.Spec.GroupName))
	if err != nil || !found {
		return "", false
	}
	return existingAliasID(secret.Data["alias"], name, mountAccessor, canonicalID)
}

func (d *GroupAlias) GetKubeAuthConfiguration() *vaultutils.KubeAuthConfiguration {
	return &d.Spec.Authentication
}
