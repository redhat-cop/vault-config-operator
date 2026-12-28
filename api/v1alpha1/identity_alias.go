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
	"fmt"

	vault "github.com/hashicorp/vault/api"
	vaultutils "github.com/redhat-cop/vault-config-operator/api/v1alpha1/utils"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const aliasStatusUpdateRetries = 5

// existingAliasID returns the id of an alias matching name, mount accessor, and
// canonical ID. aliases may be a list (entity aliases) or a single object (group alias).
func existingAliasID(aliases any, name, mountAccessor, canonicalID string) (string, bool) {
	switch v := aliases.(type) {
	case []any:
		for _, item := range v {
			if id, ok := matchingAliasID(item, name, mountAccessor, canonicalID); ok {
				return id, true
			}
		}
	case map[string]any:
		return matchingAliasID(v, name, mountAccessor, canonicalID)
	}
	return "", false
}

func matchingAliasID(alias any, name, mountAccessor, canonicalID string) (string, bool) {
	item, ok := alias.(map[string]any)
	if !ok {
		return "", false
	}
	if item["name"] != name || item["mount_accessor"] != mountAccessor {
		return "", false
	}
	if cid, ok := item["canonical_id"].(string); ok && cid != "" && canonicalID != "" && cid != canonicalID {
		return "", false
	}
	id, ok := item["id"].(string)
	if !ok || id == "" {
		return "", false
	}
	return id, true
}

func aliasIDFromCreateResult(result *vault.Secret, kind, name string) (string, error) {
	if result == nil || result.Data == nil {
		return "", fmt.Errorf("creating %s %q returned no id", kind, name)
	}
	id, _ := result.Data["id"].(string)
	if id == "" {
		return "", fmt.Errorf("creating %s %q returned no id", kind, name)
	}
	return id, nil
}

func persistAliasStatusID(ctx context.Context, obj client.Object, id string, setID func(string), restoreStatus func(client.Object)) error {
	log := log.FromContext(ctx)
	kubeClient := vaultutils.KubeClientFromContext(ctx)
	var err error
	for attempt := 0; attempt < aliasStatusUpdateRetries; attempt++ {
		setID(id)
		err = kubeClient.Status().Update(ctx, obj, &client.SubResourceUpdateOptions{})
		if err == nil {
			return nil
		}
		if !apierrors.IsConflict(err) {
			log.Error(err, "unable to update alias status, your kube and vault systems may now be inconsistent", "instance", obj)
			return err
		}
		log.V(1).Info("conflict updating alias status, retrying", "attempt", attempt+1, "instance", obj)
		fresh := obj.DeepCopyObject().(client.Object)
		if getErr := kubeClient.Get(ctx, client.ObjectKeyFromObject(obj), fresh); getErr != nil {
			log.Error(getErr, "unable to re-fetch alias for status retry", "instance", obj)
			return getErr
		}
		obj.SetResourceVersion(fresh.GetResourceVersion())
		restoreStatus(fresh)
		setID(id)
	}
	log.Error(err, "exhausted retries updating alias status, your kube and vault systems may now be inconsistent", "instance", obj)
	return err
}
