KUBECTL_WAIT_TIMEOUT ?= 5m
CHART_REPO_URL ?= http://example.com
HELM_REPO_DEST ?= /tmp/gh-pages
OPERATOR_NAME ?=$(shell basename -z `pwd`)
HELM_VERSION ?= v4.3.1
KIND_VERSION ?= v0.33.0
KIND_CLUSTER_NAME ?= vault-config-operator
KUBECTL_VERSION ?= v1.37.1
KIND_NODE_VERSION ?= v1.37.0
KUSTOMIZE_VERSION ?= v5.8.3
# --- Per-target Kind cluster settings ---
# `make integration` and `make helmchart-test` each get their own Kind cluster
# so they can run independently or in parallel.
INT_CLUSTER_NAME  ?= vco-integration
HELM_CLUSTER_NAME ?= vco-helmchart

CLOUD_PROVIDER_KIND_VERSION ?= v0.12.0

KUBE_CONTEXT ?= kind-$(KIND_CLUSTER_NAME)
KUBE_CONFIG_FILE ?= /tmp/$(KIND_CLUSTER_NAME)-kubeconfig
# Container runtime: use docker in CI (GitHub Actions), podman on local dev machines.
CONTAINER_RUNTIME ?= $(shell if [ -n "$$GITHUB_ACTIONS" ]; then echo docker; else echo podman; fi)
# Platform for single-arch docker save/pull. Required on Docker 29+ (ubuntu-26.04 /
# containerd image store) so kind's ctr import does not look for missing multi-arch blobs.
# See https://github.com/kubernetes-sigs/kind/issues/3795
# Derived from the host arch (Kind nodes are always linux/*).
KIND_LOAD_PLATFORM ?= linux/$(shell go env GOARCH 2>/dev/null || uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
# Optional extra flags for `$(CONTAINER_RUNTIME) build` (e.g. --provenance=false).
CONTAINER_BUILD_OPTS ?=
# Note changes to the vault version should also match image tags within the integration/vault-values.yaml and config/local-development/vault-values.yaml files
VAULT_VERSION ?= 2.0.4
# The vault version should also match the appVersion in the vault helm chart
VAULT_CHART_VERSION ?= 0.34.1
# Set the Operator SDK version to use. By default, what is installed on the system is used.
# This is useful for CI or a project to utilize a specific version of the operator-sdk toolkit.
OPERATOR_SDK_VERSION ?= v1.42.3
OPM_VERSION ?= v1.74.0
# ENVTEST_K8S_VERSION refers to the version of kubebuilder assets to be downloaded by envtest binary.
ENVTEST_K8S_VERSION ?= 1.37.0

CONTROLLER_TOOLS_VERSION ?= v0.23.0
ENVTEST_VERSION ?= release-0.25
GOLANGCI_LINT_VERSION ?= v2.15.0

# VERSION defines the project version for the bundle.
# Update this value when you upgrade the version of your project.
# To re-generate a bundle for another specific version without changing the standard setup, you can:
# - use the VERSION as arg of the bundle target (e.g make bundle VERSION=0.0.2)
# - use environment variables to overwrite this value (e.g export VERSION=0.0.2)
VERSION ?= 0.0.1

# CHANNELS define the bundle channels used in the bundle.
# Add a new line here if you would like to change its default config. (E.g CHANNELS = "candidate,fast,stable")
# To re-generate a bundle for other specific channels without changing the standard setup, you can:
# - use the CHANNELS as arg of the bundle target (e.g make bundle CHANNELS=candidate,fast,stable)
# - use environment variables to overwrite this value (e.g export CHANNELS="candidate,fast,stable")
ifneq ($(origin CHANNELS), undefined)
BUNDLE_CHANNELS := --channels=$(CHANNELS)
endif

# DEFAULT_CHANNEL defines the default channel used in the bundle.
# Add a new line here if you would like to change its default config. (E.g DEFAULT_CHANNEL = "stable")
# To re-generate a bundle for any other default channel without changing the default setup, you can:
# - use the DEFAULT_CHANNEL as arg of the bundle target (e.g make bundle DEFAULT_CHANNEL=stable)
# - use environment variables to overwrite this value (e.g export DEFAULT_CHANNEL="stable")
ifneq ($(origin DEFAULT_CHANNEL), undefined)
BUNDLE_DEFAULT_CHANNEL := --default-channel=$(DEFAULT_CHANNEL)
endif
BUNDLE_METADATA_OPTS ?= $(BUNDLE_CHANNELS) $(BUNDLE_DEFAULT_CHANNEL)

# IMAGE_TAG_BASE defines the docker.io namespace and part of the image name for remote images.
# This variable is used to construct full image tags for bundle and catalog images.
#
# For example, running 'make bundle-build bundle-push catalog-build catalog-push' will build and push both
# redhat.io/vault-config-operator-bundle:$VERSION and redhat.io/vault-config-operator-catalog:$VERSION.
IMAGE_TAG_BASE ?= quay.io/redhat-cop/$(OPERATOR_NAME)

# BUNDLE_GEN_FLAGS are the flags passed to the operator-sdk generate bundle command
BUNDLE_GEN_FLAGS ?= -q --overwrite --version $(VERSION) $(BUNDLE_METADATA_OPTS)

# Extra bundle annotations merged after generate bundle. operator-sdk --overwrite
# regenerates bundle/metadata/annotations.yaml without these keys.
BUNDLE_EXTRA_ANNOTATIONS ?= config/manifests/annotations.yaml

# USE_IMAGE_DIGESTS defines if images are resolved via tags or digests
# You can enable this value if you would like to use SHA Based Digests
# To enable set flag to true
USE_IMAGE_DIGESTS ?= false
ifeq ($(USE_IMAGE_DIGESTS), true)
	BUNDLE_GEN_FLAGS += --use-image-digests
endif

# BUNDLE_IMG defines the image:tag used for the bundle.
# You can use it as an arg. (E.g make bundle-build BUNDLE_IMG=<some-registry>/<project-name-bundle>:<tag>)
BUNDLE_IMG ?= $(IMAGE_TAG_BASE)-bundle:v$(VERSION)

# Image URL to use all building/pushing image targets
IMG ?= controller:latest

# Parse image components from IMG (e.g., quay.io/org/repo:tag)
IMG_NO_TAG = $(firstword $(subst :, ,${IMG}))
IMG_PARTS = $(subst /, ,$(IMG_NO_TAG))
IMG_PARTS_COUNT = $(words $(IMG_PARTS))
# If 3+ parts (registry/org/repo), first part is registry; otherwise empty
IMAGE_REGISTRY = $(if $(filter 3,$(IMG_PARTS_COUNT))$(filter 4,$(IMG_PARTS_COUNT))$(filter 5,$(IMG_PARTS_COUNT)),$(firstword $(IMG_PARTS)),)
# Repository is everything after registry (or full path if no registry)
IMAGE_REPO = $(if $(IMAGE_REGISTRY),$(subst $(IMAGE_REGISTRY)/,,$(IMG_NO_TAG)),$(IMG_NO_TAG))
# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

# Setting SHELL to bash allows bash commands to be executed by recipes.
# This is a requirement for 'setup-envtest.sh' in the test target.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk commands is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration, ClusterRole and CustomResourceDefinition objects.
	# maxDescLen=120 keeps OpenAPI descriptions useful for kubectl explain while
	# keeping the OLM registry ConfigMap under etcd's 1.5MiB request limit.
	$(CONTROLLER_GEN) rbac:roleName=manager-role crd:maxDescLen=120 webhook paths="./..." output:crd:artifacts:config=config/crd/bases

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: lint
lint: golangci-lint ## Run golangci-lint against code.
	GOTOOLCHAIN=go1.27.2 $(GOLANGCI_LINT) run ./...

.PHONY: test
test: manifests generate fmt vet envtest ## Run tests.
	KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" go test ./... -coverprofile cover.out

# note: envtest requires a container runtime (docker or podman)
# Target-specific overrides: each top-level target gets its own Kind cluster.
# These propagate to all prerequisite targets (kind-setup, deploy-vault, …).
integration: KIND_CLUSTER_NAME = $(INT_CLUSTER_NAME)
.PHONY: integration
integration: kind-setup deploy-vault start-cloud-provider deploy-postgresql deploy-rabbitmq deploy-ldap deploy-keycloak deploy-nomad vault manifests generate fmt vet envtest ## Run tests.
	@echo "Cleaning up leftover resources from previous runs..."
	@CRD_TYPES=$$(KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) api-resources --api-group=redhatcop.redhat.io -o name 2>/dev/null | tr '\n' ',' | sed 's/,$$//') ;\
	if [ -n "$$CRD_TYPES" ]; then \
		for ns in vault-admin test-vault-config-operator; do \
			for item in $$(KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) get $$CRD_TYPES -n $$ns -o name 2>/dev/null); do \
				KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) patch $$item -n $$ns -p '{"metadata":{"finalizers":null}}' --type=merge 2>/dev/null || true ;\
			done ;\
			KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) delete $$CRD_TYPES -n $$ns --all --ignore-not-found --wait=false 2>/dev/null || true ;\
		done ;\
	fi
	@echo "Cleaning up leftover test secrets..."
	@for secret in dummy-error-path-creds test-userpass-password; do \
		KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) delete secret $$secret -n vault-admin --ignore-not-found 2>/dev/null || true ;\
	done
	@echo "Cleaning up orphaned Vault mounts from previous runs..."
	@VAULT_TOKEN=$$(KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) get secret vault-init -n vault -o jsonpath='{.data.root_token}' 2>/dev/null | base64 -d 2>/dev/null) ;\
	if [ -n "$$VAULT_TOKEN" ]; then \
		KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) exec -n vault vault-0 -c vault -- sh -c " \
			export VAULT_TOKEN=$$VAULT_TOKEN; \
			KEEP='cubbyhole/ identity/ secret/ sys/'; \
			for mount in \$$(vault secrets list -format=json 2>/dev/null | python3 -c 'import sys,json; [print(k.rstrip(\"/\")) for k in json.load(sys.stdin).keys()]' 2>/dev/null); do \
				case \" \$$KEEP \" in *\" \$$mount/ \"*) continue ;; esac; \
				echo \"  Disabling orphaned secret engine: \$$mount\"; \
				vault secrets disable \$$mount/ 2>/dev/null || true; \
			done; \
			AUTH_KEEP='token/ kubernetes/'; \
			for auth in \$$(vault auth list -format=json 2>/dev/null | python3 -c 'import sys,json; [print(k.rstrip(\"/\")) for k in json.load(sys.stdin).keys()]' 2>/dev/null); do \
				case \" \$$AUTH_KEEP \" in *\" \$$auth/ \"*) continue ;; esac; \
				echo \"  Disabling orphaned auth engine: \$$auth\"; \
				vault auth disable \$$auth/ 2>/dev/null || true; \
			done; \
			echo '  Cleaning up orphaned policies...'; \
			for policy in \$$(vault policy list 2>/dev/null | grep -v -E '^(default|root)$$'); do \
				echo \"  Deleting orphaned policy: \$$policy\"; \
				vault policy delete \$$policy 2>/dev/null || true; \
			done; \
		" 2>/dev/null || true ;\
	fi
	@echo "Waiting for Vault LoadBalancer container..."
	@cleanup_cloud_provider() { \
		if [ -f /tmp/cloud-provider-kind.pid ]; then \
			echo "Stopping cloud-provider-kind (PID $$(cat /tmp/cloud-provider-kind.pid))..."; \
			kill $$(cat /tmp/cloud-provider-kind.pid) 2>/dev/null || true; \
			rm -f /tmp/cloud-provider-kind.pid; \
		fi; \
	}; \
	trap cleanup_cloud_provider EXIT; \
	LB_CONTAINER=""; \
	for i in $$(seq 1 60); do \
		LB_CONTAINER=$$($(CONTAINER_RUNTIME) ps -q --filter 'label=io.x-k8s.cloud-provider-kind.loadbalancer.name=$(KIND_CLUSTER_NAME)/vault/vault' 2>/dev/null | head -1) ;\
		if [ -n "$$LB_CONTAINER" ]; then break; fi ;\
		echo "  attempt $$i/60: LB container not yet created, retrying in 5s..." ;\
		sleep 5 ;\
	done ;\
	if [ -z "$$LB_CONTAINER" ]; then \
		echo "ERROR: Vault LoadBalancer container was not created after 60 attempts." ;\
		KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) get svc vault -n vault -o yaml ;\
		cat /tmp/cloud-provider-kind.log 2>/dev/null ;\
		exit 1 ;\
	fi ;\
	VAULT_HOST_PORT=$$($(CONTAINER_RUNTIME) port $$LB_CONTAINER 8200/tcp 2>/dev/null | head -1 | sed 's/.*://') ;\
	if [ -z "$$VAULT_HOST_PORT" ]; then \
		echo "ERROR: Could not determine Vault LoadBalancer mapped port." ;\
		$(CONTAINER_RUNTIME) port $$LB_CONTAINER ;\
		exit 1 ;\
	fi ;\
	echo "Vault LoadBalancer accessible at 127.0.0.1:$$VAULT_HOST_PORT" ;\
	export VAULT_TOKEN=$$(KUBECONFIG=$(KUBE_CONFIG_FILE) $(KUBECTL) --context $(KUBE_CONTEXT) get secret vault-init -n vault -o jsonpath='{.data.root_token}' | base64 -d) ;\
	export VAULT_ADDR="http://127.0.0.1:$$VAULT_HOST_PORT" ;\
	KUBECONFIG=$(KUBE_CONFIG_FILE) KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" go test $$(go list --tags=integration ./... | grep -v '/internal/controller$$') -v -coverprofile cover-unit.out --tags=integration -timeout 10m ;\
	UNIT_RC=$$? ;\
	KUBECONFIG=$(KUBE_CONFIG_FILE) KUBEBUILDER_ASSETS="$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) -p path)" go test ./internal/controller -v -coverprofile cover-integration.out --tags=integration -timeout 30m ;\
	INT_RC=$$? ;\
	if [ -f cover-unit.out ] && [ -f cover-integration.out ]; then \
		head -1 cover-unit.out > cover.out ;\
		tail -n +2 cover-unit.out >> cover.out ;\
		tail -n +2 cover-integration.out >> cover.out ;\
	fi ;\
	if [ $$UNIT_RC -ne 0 ]; then exit $$UNIT_RC; fi ;\
	exit $$INT_RC

.PHONY: deploy-vault
deploy-vault: kubectl helm
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace vault --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/rolebinding-admin.yaml -n vault
	$(HELM) --kube-context $(KUBE_CONTEXT) repo add hashicorp https://helm.releases.hashicorp.com --force-update
	$(HELM) --kube-context $(KUBE_CONTEXT) show chart hashicorp/vault --version $(VAULT_CHART_VERSION)
	$(HELM) --kube-context $(KUBE_CONTEXT) upgrade vault hashicorp/vault --version $(VAULT_CHART_VERSION) -i --create-namespace -n vault --rollback-on-failure --force-conflicts -f ./integration/vault-values.yaml
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready pod/vault-0 -n vault --timeout=${KUBECTL_WAIT_TIMEOUT}

.PHONY: kind-setup
kind-setup: kind
	@if $(KIND) get clusters 2>/dev/null | grep -q "^$(KIND_CLUSTER_NAME)$$"; then \
	  CURRENT_IMAGE=$$($(CONTAINER_RUNTIME) inspect $(KIND_CLUSTER_NAME)-control-plane --format='{{.Config.Image}}' 2>/dev/null || echo ""); \
	  if [ "$$CURRENT_IMAGE" = "docker.io/kindest/node:$(KIND_NODE_VERSION)" ]; then \
	    echo "Kind cluster '$(KIND_CLUSTER_NAME)' already exists with correct image, skipping recreation"; \
	  else \
	    echo "Kind cluster '$(KIND_CLUSTER_NAME)' exists but image mismatch (image=$$CURRENT_IMAGE), recreating..."; \
	    $(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
	    $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --image docker.io/kindest/node:$(KIND_NODE_VERSION) --config=./integration/cluster-kind.yaml; \
	  fi \
	else \
	  echo "Creating Kind cluster '$(KIND_CLUSTER_NAME)'..."; \
	  $(KIND) create cluster --name $(KIND_CLUSTER_NAME) --image docker.io/kindest/node:$(KIND_NODE_VERSION) --config=./integration/cluster-kind.yaml; \
	fi
	$(KIND) export kubeconfig --name $(KIND_CLUSTER_NAME) --kubeconfig $(KUBE_CONFIG_FILE)
	@echo "Switching Kind node to iptables-nft (required for nftables-only hosts)..."
	@$(CONTAINER_RUNTIME) exec $(KIND_CLUSTER_NAME)-control-plane update-alternatives --set iptables /usr/sbin/iptables-nft >/dev/null 2>&1 || true
	@$(CONTAINER_RUNTIME) exec $(KIND_CLUSTER_NAME)-control-plane update-alternatives --set ip6tables /usr/sbin/ip6tables-nft >/dev/null 2>&1 || true

.PHONY: kind-teardown
kind-teardown: kind ## Delete the Kind cluster and its kubeconfig.
	@if $(KIND) get clusters 2>/dev/null | grep -q "^$(KIND_CLUSTER_NAME)$$"; then \
	  echo "Deleting Kind cluster '$(KIND_CLUSTER_NAME)'..."; \
	  $(KIND) delete cluster --name $(KIND_CLUSTER_NAME); \
	else \
	  echo "Kind cluster '$(KIND_CLUSTER_NAME)' does not exist, nothing to delete"; \
	fi
	@rm -f $(KUBE_CONFIG_FILE)

.PHONY: integration-teardown
integration-teardown: KIND_CLUSTER_NAME = $(INT_CLUSTER_NAME)
integration-teardown: ## Delete the integration Kind cluster and stop cloud-provider-kind.
	@if [ -f /tmp/cloud-provider-kind.pid ]; then \
	  echo "Stopping cloud-provider-kind (PID $$(cat /tmp/cloud-provider-kind.pid))..."; \
	  kill $$(cat /tmp/cloud-provider-kind.pid) 2>/dev/null || true; \
	  rm -f /tmp/cloud-provider-kind.pid; \
	fi
	$(MAKE) kind-teardown KIND_CLUSTER_NAME=$(INT_CLUSTER_NAME)

.PHONY: helmchart-teardown
helmchart-teardown: KIND_CLUSTER_NAME = $(HELM_CLUSTER_NAME)
helmchart-teardown: kind-teardown ## Delete the helmchart-test Kind cluster.

.PHONY: deploy-postgresql
deploy-postgresql: kubectl
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace test-vault-config-operator --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/postgresql -n test-vault-config-operator
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready pod -l app=postgresql \
		-n test-vault-config-operator --timeout=$(KUBECTL_WAIT_TIMEOUT)

.PHONY: deploy-rabbitmq
deploy-rabbitmq: kubectl
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace test-vault-config-operator --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/rabbitmq -n test-vault-config-operator
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n test-vault-config-operator pod -l app=rabbitmq --timeout=$(KUBECTL_WAIT_TIMEOUT)

.PHONY: deploy-ldap
deploy-ldap: kubectl
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace ldap --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/ldap -n ldap
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n ldap pod -l app=ldap --timeout=$(KUBECTL_WAIT_TIMEOUT)

.PHONY: deploy-nomad
deploy-nomad: kubectl
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace nomad --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/nomad -n nomad
	@echo "=== Waiting for Nomad pod readiness (timeout=$(KUBECTL_WAIT_TIMEOUT)) ==="
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n nomad pod -l app=nomad --timeout=$(KUBECTL_WAIT_TIMEOUT) || { \
		echo "=== Nomad pod failed to become ready ===" ;\
		$(KUBECTL) --context $(KUBE_CONTEXT) get pods -n nomad -o wide ;\
		echo "=== Nomad pod describe ===" ;\
		$(KUBECTL) --context $(KUBE_CONTEXT) describe pod -n nomad -l app=nomad ;\
		echo "=== Nomad container logs ===" ;\
		$(KUBECTL) --context $(KUBE_CONTEXT) logs -n nomad -l app=nomad --tail=100 ;\
		exit 1 ;\
	}
	@echo "Bootstrapping Nomad ACLs..."
	@NOMAD_POD=$$($(KUBECTL) --context $(KUBE_CONTEXT) get pods -n nomad -l app=nomad -o jsonpath='{.items[0].metadata.name}') ;\
	NOMAD_TOKEN="" ;\
	for i in 1 2 3 4 5 6 7 8 9 10; do \
		NOMAD_TOKEN=$$($(KUBECTL) --context $(KUBE_CONTEXT) exec -n nomad $$NOMAD_POD -- sh -c 'nomad acl bootstrap -json 2>/dev/null | grep -o "\"SecretID\":\"[^\"]*\"" | cut -d\" -f4' 2>/dev/null || echo "") ;\
		if [ -n "$$NOMAD_TOKEN" ]; then break; fi ;\
		echo "Waiting for Nomad ACL system to be ready (attempt $$i/10)..." ;\
		sleep 2 ;\
	done ;\
	if [ -z "$$NOMAD_TOKEN" ]; then \
		echo "Nomad ACL already bootstrapped or bootstrap failed, trying to read existing secret..." ;\
		NOMAD_TOKEN=$$($(KUBECTL) --context $(KUBE_CONTEXT) get secret nomad-token-secret -n vault-admin -o jsonpath='{.data.token}' 2>/dev/null | base64 -d 2>/dev/null || true) ;\
	fi ;\
	if [ -z "$$NOMAD_TOKEN" ]; then \
		echo "Nomad bootstrap stale — recycling pod to reset ACL state..." ;\
		$(KUBECTL) --context $(KUBE_CONTEXT) delete pod -n nomad -l app=nomad --wait=true ;\
		$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n nomad pod -l app=nomad --timeout=$(KUBECTL_WAIT_TIMEOUT) ;\
		NOMAD_POD=$$($(KUBECTL) --context $(KUBE_CONTEXT) get pods -n nomad -l app=nomad -o jsonpath='{.items[0].metadata.name}') ;\
		for i in 1 2 3 4 5 6 7 8 9 10; do \
			NOMAD_TOKEN=$$($(KUBECTL) --context $(KUBE_CONTEXT) exec -n nomad $$NOMAD_POD -- sh -c 'nomad acl bootstrap -json 2>/dev/null | grep -o "\"SecretID\":\"[^\"]*\"" | cut -d\" -f4' 2>/dev/null || echo "") ;\
			if [ -n "$$NOMAD_TOKEN" ]; then break; fi ;\
			echo "Waiting for Nomad ACL system after pod recycle (attempt $$i/10)..." ;\
			sleep 2 ;\
		done ;\
	fi ;\
	if [ -z "$$NOMAD_TOKEN" ]; then \
		echo "ERROR: Could not obtain Nomad management token." ;\
		exit 1 ;\
	fi ;\
	echo "Creating readonly ACL policy in Nomad..." ;\
	echo 'namespace "default" { policy = "read" }' | $(KUBECTL) --context $(KUBE_CONTEXT) exec -i -n nomad $$NOMAD_POD -- sh -c "NOMAD_TOKEN=$$NOMAD_TOKEN nomad acl policy apply readonly -" ;\
	echo "Creating Nomad token K8s secret..." ;\
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace vault-admin --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f - ;\
	$(KUBECTL) --context $(KUBE_CONTEXT) create secret generic nomad-token-secret --from-literal=token=$$NOMAD_TOKEN -n vault-admin --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f - ;\
	echo "Nomad ACL bootstrapped successfully."

.PHONY: deploy-keycloak
deploy-keycloak: kubectl
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace keycloak --dry-run=client -o yaml | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/keycloak -n keycloak
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n keycloak pod -l app=keycloak --timeout=$(KUBECTL_WAIT_TIMEOUT) || { echo "=== Keycloak pod failed to become ready ==="; $(KUBECTL) --context $(KUBE_CONTEXT) describe pod -n keycloak -l app=keycloak; echo "=== Keycloak logs ==="; $(KUBECTL) --context $(KUBE_CONTEXT) logs -n keycloak -l app=keycloak --tail=100; exit 1; }

.PHONY: ldap-setup
ldap-setup: kind-setup vault
## Deploy LDAP Instance in ldap namespace
	$(KUBECTL) --context $(KUBE_CONTEXT) create namespace ldap
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./integration/ldap -n ldap
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --for=condition=ready -n ldap pod $$($(KUBECTL) --context $(KUBE_CONTEXT) get pods -n ldap -l=app=ldap -o json | jq '.items[].metadata.name') --timeout=${KUBECTL_WAIT_TIMEOUT}
	$(KUBECTL) --context $(KUBE_CONTEXT) port-forward -n vault vault-0 8201:8200
	$(KUBECTL) --context $(KUBE_CONTEXT) port-forward $$($(KUBECTL) --context $(KUBE_CONTEXT) get pods -n ldap -l=app=ldap -o json | jq '.items[].metadata.name') 8555:389 -n ldap
	export VAULT_ADDR=http://localhost:8201
	export VAULT_SKIP_VERIFY=true
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./test/ldapauthengine/ldap-auth-engine-mount.yaml
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./test/ldapauthengine/ldap-auth-engine-config.yaml
## Create new Group in Vault LDAP Auth Engine (admins-group is pre-seeded in configmap LDIF)
	$(KUBECTL) --context $(KUBE_CONTEXT) apply -f ./test/ldapauthengine/ldap-auth-engine-group.yaml
## Login with LDAP user (check database.ldiff for its membership)
	$(VAULT) login -method=ldap -path=ldap/test/ username=trevor password=admin

##@ Build

.PHONY: build
build: manifests generate fmt vet ## Build manager binary.
	go build -o bin/manager ./cmd/

.PHONY: run
run: manifests generate fmt vet ## Run a controller from your host.
	go run ./cmd/

# Disable BuildKit attestations so kind load does not hit missing OCI digest
# errors from attestation/manifest-list exports (seen on newer Docker BuildKit).
ifeq ($(CONTAINER_RUNTIME),docker)
DOCKER_BUILD_EXTRA_ARGS ?= --provenance=false --sbom=false
else
DOCKER_BUILD_EXTRA_ARGS ?=
endif

.PHONY: docker-build
docker-build: test ## Build docker image with the manager.
	$(CONTAINER_RUNTIME) build $(CONTAINER_BUILD_OPTS) $(DOCKER_BUILD_EXTRA_ARGS) -t ${IMG} .

.PHONY: docker-push
docker-push: ## Push docker image with the manager.
	$(CONTAINER_RUNTIME) push ${IMG}

.PHONY: build-installer
build-installer: manifests generate kustomize ## Generate a consolidated YAML with CRDs and deployment.
	mkdir -p dist
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/default > dist/install.yaml

##@ Deployment

ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: manifests kustomize kubectl ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crd | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -

.PHONY: uninstall
uninstall: manifests kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/crd | $(KUBECTL) --context $(KUBE_CONTEXT) delete --ignore-not-found=$(ignore-not-found) -f -

.PHONY: deploy
deploy: manifests kustomize kubectl ## Deploy controller to the K8s cluster specified in ~/.kube/config.
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/default | $(KUBECTL) --context $(KUBE_CONTEXT) apply -f -

.PHONY: undeploy
undeploy: ## Undeploy controller from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/default | $(KUBECTL) --context $(KUBE_CONTEXT) delete --ignore-not-found=$(ignore-not-found) -f -

##@ Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

## Tool Binaries
# KUBECTL ?= kubectl
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint

## Tool Versions
# above

.PHONY: kustomize
kustomize: $(KUSTOMIZE) ## Download kustomize locally if necessary.
$(KUSTOMIZE): $(LOCALBIN)
	$(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5,$(KUSTOMIZE_VERSION))

.PHONY: controller-gen
controller-gen: $(CONTROLLER_GEN) ## Download controller-gen locally if necessary.
$(CONTROLLER_GEN): $(LOCALBIN)
	$(call go-install-tool,$(CONTROLLER_GEN),sigs.k8s.io/controller-tools/cmd/controller-gen,$(CONTROLLER_TOOLS_VERSION))

.PHONY: envtest
envtest: $(ENVTEST) ## Download setup-envtest locally if necessary.
$(ENVTEST): $(LOCALBIN)
	$(call go-install-tool,$(ENVTEST),sigs.k8s.io/controller-runtime/tools/setup-envtest,$(ENVTEST_VERSION))

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
@[ -f "$(1)-$(3)" ] || { \
set -e; \
package=$(2)@$(3) ;\
echo "Downloading $${package}" ;\
rm -f $(1) || true ;\
GOBIN=$(LOCALBIN) go install $${package} ;\
mv $(1) $(1)-$(3) ;\
} ;\
ln -sf $(1)-$(3) $(1)
endef


.PHONY: operator-sdk
OPERATOR_SDK ?= $(LOCALBIN)/operator-sdk
ifeq ($(OPERATOR_SDK),$(LOCALBIN)/operator-sdk)
operator-sdk: ## Download operator-sdk locally if necessary.
	@[ -f "$(OPERATOR_SDK)-$(OPERATOR_SDK_VERSION)" ] || { \
	set -e ;\
	echo "Downloading operator-sdk $(OPERATOR_SDK_VERSION) to $(OPERATOR_SDK)..." ;\
	mkdir -p $(dir $(OPERATOR_SDK)) ;\
	OS=$(shell go env GOOS) && ARCH=$(shell go env GOARCH) && \
	curl -sSLo $(OPERATOR_SDK)-$(OPERATOR_SDK_VERSION) https://github.com/operator-framework/operator-sdk/releases/download/$(OPERATOR_SDK_VERSION)/operator-sdk_$${OS}_$${ARCH} ;\
	chmod +x $(OPERATOR_SDK)-$(OPERATOR_SDK_VERSION) ;\
	} ;\
	ln -sf $(OPERATOR_SDK)-$(OPERATOR_SDK_VERSION) $(OPERATOR_SDK)
else
operator-sdk:
	@echo "Using operator-sdk from $(OPERATOR_SDK)"
endif

.PHONY: bundle
bundle: manifests kustomize operator-sdk ## Generate bundle manifests and metadata, then validate generated files.
	$(OPERATOR_SDK) generate kustomize manifests --interactive=false -q
	cd config/manager && $(KUSTOMIZE) edit set image controller=$(IMG)
	$(KUSTOMIZE) build config/manifests | $(OPERATOR_SDK) generate bundle $(BUNDLE_GEN_FLAGS)
	awk 'BEGIN {p=0} /^annotations:/{p=1; next} p && /^[^[:space:]#]/{p=0} p && /^[[:space:]]+[^#[:space:]]/{print}' $(BUNDLE_EXTRA_ANNOTATIONS) >> bundle/metadata/annotations.yaml
	$(OPERATOR_SDK) bundle validate ./bundle

.PHONY: bundle-build
bundle-build: ## Build the bundle image.
	$(CONTAINER_RUNTIME) build -f bundle.Dockerfile -t $(BUNDLE_IMG) .

.PHONY: bundle-push
bundle-push: ## Push the bundle image.
	$(MAKE) docker-push IMG=$(BUNDLE_IMG)

.PHONY: opm
OPM ?= $(LOCALBIN)/opm
ifeq ($(OPM),$(LOCALBIN)/opm)
opm: ## Download opm locally if necessary.
	@[ -f "$(OPM)-$(OPM_VERSION)" ] || { \
	set -e ;\
	echo "Downloading opm $(OPM_VERSION) to $(OPM)..." ;\
	mkdir -p $(dir $(OPM)) ;\
	OS=$(shell go env GOOS) && ARCH=$(shell go env GOARCH) && \
	curl -sSLo $(OPM)-$(OPM_VERSION) https://github.com/operator-framework/operator-registry/releases/download/$(OPM_VERSION)/$${OS}-$${ARCH}-opm ;\
	chmod +x $(OPM)-$(OPM_VERSION) ;\
	} ;\
	ln -sf $(OPM)-$(OPM_VERSION) $(OPM)
else
opm:
	@echo "Using opm from $(OPM)"
endif

# A comma-separated list of bundle images (e.g. make catalog-build BUNDLE_IMGS=example.com/operator-bundle:v0.1.0,example.com/operator-bundle:v0.2.0).
# These images MUST exist in a registry and be pull-able.
BUNDLE_IMGS ?= $(BUNDLE_IMG)

# The image tag given to the resulting catalog image (e.g. make catalog-build CATALOG_IMG=example.com/operator-catalog:v0.2.0).
CATALOG_IMG ?= $(IMAGE_TAG_BASE)-catalog:v$(VERSION)

# Set CATALOG_BASE_IMG to an existing catalog image tag to add $BUNDLE_IMGS to that image.
ifneq ($(origin CATALOG_BASE_IMG), undefined)
FROM_INDEX_OPT := --from-index $(CATALOG_BASE_IMG)
endif

# Build a catalog image by adding bundle images to an empty catalog using the operator package manager tool, 'opm'.
# This recipe invokes 'opm' in 'semver' bundle add mode. For more information on add modes, see:
# https://github.com/operator-framework/community-operators/blob/7f1438c/docs/packaging-operator.md#updating-your-existing-operator
.PHONY: catalog-build
catalog-build: opm ## Build a catalog image.
	$(OPM) index add --container-tool $(CONTAINER_RUNTIME) --mode semver --tag $(CATALOG_IMG) --bundles $(BUNDLE_IMGS) $(FROM_INDEX_OPT)

# Push the catalog image.
.PHONY: catalog-push
catalog-push: ## Push a catalog image.
	$(MAKE) docker-push IMG=$(CATALOG_IMG)

# Generate helm chart
.PHONY: helmchart
helmchart: helmchart-clean kustomize helm
	mkdir -p ./charts/${OPERATOR_NAME}/templates
	mkdir -p ./charts/${OPERATOR_NAME}/crds
	repo=${OPERATOR_NAME} envsubst < ./config/local-development/tilt/env-replace-image.yaml > ./config/local-development/tilt/replace-image.yaml
	$(KUSTOMIZE) build ./config/helmchart -o ./charts/${OPERATOR_NAME}/templates
	sed -i 's/release-namespace/{{.Release.Namespace}}/' ./charts/${OPERATOR_NAME}/templates/*.yaml
	rm ./charts/${OPERATOR_NAME}/templates/apps_v1_deployment_${OPERATOR_NAME}-controller-manager.yaml
	rm ./charts/${OPERATOR_NAME}/templates/v1_serviceaccount_controller-manager.yaml
	mv ./charts/${OPERATOR_NAME}/templates/apiextensions.k8s.io_v1_customresourcedefinition* ./charts/${OPERATOR_NAME}/crds
	cp ./config/helmchart/templates/* ./charts/${OPERATOR_NAME}/templates
	version=${VERSION} envsubst < ./config/helmchart/Chart.yaml.tpl  > ./charts/${OPERATOR_NAME}/Chart.yaml
	version=${VERSION} image_registry=${IMAGE_REGISTRY} image_repo=${IMAGE_REPO} envsubst < ./config/helmchart/values.yaml.tpl  > ./charts/${OPERATOR_NAME}/values.yaml
	sed -i '1s/^/{{- if .Values.enableMonitoring }}\n/' ./charts/${OPERATOR_NAME}/templates/monitoring.coreos.com_v1_servicemonitor_${OPERATOR_NAME}-controller-manager-metrics-monitor.yaml
	echo {{- end }} >> ./charts/${OPERATOR_NAME}/templates/monitoring.coreos.com_v1_servicemonitor_${OPERATOR_NAME}-controller-manager-metrics-monitor.yaml
	rm -f ./charts/${OPERATOR_NAME}/templates/monitoring.coreos.com_v1_servicemonitor_${OPERATOR_NAME}-controller-manager-metrics-monitor.yaml
	$(HELM) lint ./charts/${OPERATOR_NAME}

.PHONY: helmchart-repo
helmchart-repo: helmchart
	mkdir -p ${HELM_REPO_DEST}/${OPERATOR_NAME}
	$(HELM) package -d ${HELM_REPO_DEST}/${OPERATOR_NAME} ./charts/${OPERATOR_NAME}
	$(HELM) repo index --url ${CHART_REPO_URL} ${HELM_REPO_DEST}

.PHONY: helmchart-repo-push
helmchart-repo-push: helmchart-repo
	git -C ${HELM_REPO_DEST} add .
	git -C ${HELM_REPO_DEST} status
	git -C ${HELM_REPO_DEST} commit -m "Release ${VERSION}"
	git -C ${HELM_REPO_DEST} push origin "gh-pages"

HELM_TEST_IMG_NAME ?= ${OPERATOR_NAME}
HELM_TEST_IMG_TAG ?= helmchart-test
HELM_TEST_SIDECAR_IMG ?= busybox:1.37
# Docker on Ubuntu 24+/26 (containerd image store) keeps the multi-arch index even
# after `docker pull --platform=...`, so `docker save` + kind's
# `ctr import --all-platforms` fails on missing foreign-arch digests (e.g. busybox
# arm32v5). Rebuild into a local single-platform image and import without
# --all-platforms.
HELM_TEST_PLATFORM ?= linux/$(shell uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')

# Deploy the helmchart to a kind cluster to test deployment.
# If the test-metrics sidecar in the prometheus pod is ready, the metrics work and the test is successful.
#
# Image load notes:
# - Rebuild the busybox sidecar as a local single-platform image, then import via
#   `ctr ... images import` (no --all-platforms). Docker's containerd image store
#   otherwise keeps a multi-arch index and kind import fails on missing digests
#   (kind#3795). BuildKit provenance/SBOM are disabled via DOCKER_BUILD_EXTRA_ARGS.
helmchart-test: KIND_CLUSTER_NAME = $(HELM_CLUSTER_NAME)
.PHONY: helmchart-test
helmchart-test: kind-setup deploy-vault helmchart
	$(MAKE) IMG=${HELM_TEST_IMG_NAME}:${HELM_TEST_IMG_TAG} docker-build
	$(CONTAINER_RUNTIME) tag ${HELM_TEST_IMG_NAME}:${HELM_TEST_IMG_TAG} docker.io/library/${HELM_TEST_IMG_NAME}:${HELM_TEST_IMG_TAG}
	@echo "Materializing single-platform sidecar $(HELM_TEST_SIDECAR_IMG) ($(HELM_TEST_PLATFORM))..."
	$(CONTAINER_RUNTIME) pull --platform=$(HELM_TEST_PLATFORM) ${HELM_TEST_SIDECAR_IMG}
	printf 'FROM --platform=%s %s\n' "$(HELM_TEST_PLATFORM)" "${HELM_TEST_SIDECAR_IMG}" | \
	  $(CONTAINER_RUNTIME) build --platform=$(HELM_TEST_PLATFORM) $(DOCKER_BUILD_EXTRA_ARGS) -t ${HELM_TEST_SIDECAR_IMG} -
	@echo "Importing images into kind nodes (ctr without --all-platforms)..."
	@for node in $$($(KIND) get nodes --name $(KIND_CLUSTER_NAME)); do \
	  echo "  loading into $$node..."; \
	  $(CONTAINER_RUNTIME) save \
	    ${HELM_TEST_IMG_NAME}:${HELM_TEST_IMG_TAG} \
	    docker.io/library/${HELM_TEST_IMG_NAME}:${HELM_TEST_IMG_TAG} \
	    ${HELM_TEST_SIDECAR_IMG} | \
	    $(CONTAINER_RUNTIME) exec -i $$node \
	      ctr --namespace=k8s.io images import --digests --snapshotter=overlayfs - ; \
	done
	$(HELM) --kube-context $(KUBE_CONTEXT) repo add jetstack https://charts.jetstack.io --force-update
	$(HELM) --kube-context $(KUBE_CONTEXT) upgrade -i cert-manager jetstack/cert-manager --namespace cert-manager --create-namespace --version v1.21.1 --set crds.enabled=true
	$(HELM) --kube-context $(KUBE_CONTEXT) repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update
	$(HELM) --kube-context $(KUBE_CONTEXT) upgrade -i kube-prometheus-stack prometheus-community/kube-prometheus-stack -n default -f integration/kube-prometheus-stack-values.yaml
	$(HELM) --kube-context $(KUBE_CONTEXT) upgrade -i prometheus-rbac integration/helm/prometheus-rbac -n default
	$(HELM) --kube-context $(KUBE_CONTEXT) upgrade -i ${OPERATOR_NAME}-local charts/${OPERATOR_NAME} -n ${OPERATOR_NAME}-local --create-namespace --force-conflicts \
	  --set enableCertManager=true \
	  --set enableMonitoring=true \
	  --set image.repository=${HELM_TEST_IMG_NAME} \
	  --set image.tag=${HELM_TEST_IMG_TAG} \
	  --set env[0].name=VAULT_ADDR \
	  --set env[0].value=http://vault.vault.svc:8200
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --namespace ${OPERATOR_NAME}-local --for=condition=ready pod --selector=app.kubernetes.io/name=${OPERATOR_NAME} --timeout=${KUBECTL_WAIT_TIMEOUT} || { $(KUBECTL) --context $(KUBE_CONTEXT) get pods -A; $(KUBECTL) --context $(KUBE_CONTEXT) logs -n ${OPERATOR_NAME}-local deploy/${OPERATOR_NAME}-local --all-containers; exit 1; }
	$(KUBECTL) --context $(KUBE_CONTEXT) wait --namespace default --for=condition=ready pod prometheus-kube-prometheus-stack-prometheus-0 --timeout=${KUBECTL_WAIT_TIMEOUT} || { $(KUBECTL) --context $(KUBE_CONTEXT) get pods -A; $(KUBECTL) --context $(KUBE_CONTEXT) logs -n default statefulset/prometheus-kube-prometheus-stack-prometheus --all-containers; exit 1; }
	$(KUBECTL) --context $(KUBE_CONTEXT) exec prometheus-kube-prometheus-stack-prometheus-0 -n default -c test-metrics -- /bin/sh -c "echo 'Example metrics...' && cat /tmp/ready"

.PHONY: helmchart-clean
helmchart-clean:
	rm -rf ./charts

.PHONY: helmchart-unittest
helmchart-unittest: helmchart helm-unittest
	mkdir -p ./charts-unittest/
	rm -rf ./charts-unittest/${OPERATOR_NAME}
	cp -r ./charts/${OPERATOR_NAME} ./charts-unittest/${OPERATOR_NAME}
	cp -r ./config/helmchart/tests ./charts-unittest/${OPERATOR_NAME}/tests
	$(HELM) unittest ./charts-unittest/${OPERATOR_NAME}/

.PHONY: kind
KIND ?= $(LOCALBIN)/kind
kind: $(KIND) ## Download kind locally if necessary.
$(KIND): $(LOCALBIN)
	test -s $(LOCALBIN)/kind || echo "Downloading kind to ${KIND}..." && GOBIN=$(LOCALBIN) go install sigs.k8s.io/kind@${KIND_VERSION}

.PHONY: cloud-provider-kind
CLOUD_PROVIDER_KIND ?= $(LOCALBIN)/cloud-provider-kind
cloud-provider-kind: $(CLOUD_PROVIDER_KIND) ## Download cloud-provider-kind locally if necessary.
$(CLOUD_PROVIDER_KIND): $(LOCALBIN)
	$(call go-install-tool,$(CLOUD_PROVIDER_KIND),sigs.k8s.io/cloud-provider-kind,$(CLOUD_PROVIDER_KIND_VERSION))

.PHONY: start-cloud-provider
start-cloud-provider: cloud-provider-kind ## Start cloud-provider-kind if not already running.
	@if [ -f /tmp/cloud-provider-kind.pid ] && kill -0 $$(cat /tmp/cloud-provider-kind.pid) 2>/dev/null; then \
	  echo "cloud-provider-kind is already running (PID $$(cat /tmp/cloud-provider-kind.pid)), skipping start"; \
	else \
	  echo "Starting cloud-provider-kind (logging to /tmp/cloud-provider-kind.log)..."; \
	  $(CLOUD_PROVIDER_KIND) --enable-lb-port-mapping > /tmp/cloud-provider-kind.log 2>&1 & \
	  echo $$! > /tmp/cloud-provider-kind.pid; \
	  sleep 3; \
	  if ! kill -0 $$(cat /tmp/cloud-provider-kind.pid) 2>/dev/null; then \
	    echo "ERROR: cloud-provider-kind failed to start. Log:"; \
	    cat /tmp/cloud-provider-kind.log; \
	    exit 1; \
	  fi; \
	  echo "cloud-provider-kind started (PID $$(cat /tmp/cloud-provider-kind.pid))"; \
	fi

.PHONY: kubectl
KUBECTL ?= $(LOCALBIN)/kubectl
kubectl: ## Download kubectl locally if necessary.
	@[ -f "$(KUBECTL)-$(KUBECTL_VERSION)" ] || { \
	set -e ;\
	echo "Downloading kubectl $(KUBECTL_VERSION) to $(KUBECTL)..." ;\
	OS=$(shell go env GOOS) ;\
	ARCH=$(shell go env GOARCH) ;\
	curl --create-dirs -sSLo $(KUBECTL)-$(KUBECTL_VERSION) https://dl.k8s.io/release/$(KUBECTL_VERSION)/bin/$${OS}/$${ARCH}/kubectl ;\
	chmod +x $(KUBECTL)-$(KUBECTL_VERSION) ;\
	} ;\
	ln -sf $(KUBECTL)-$(KUBECTL_VERSION) $(KUBECTL)

.PHONY: vault
VAULT ?= $(LOCALBIN)/vault
vault: ## Download vault cli locally if necessary.
	@[ -f "$(VAULT)-$(VAULT_VERSION)" ] || { \
	set -e ;\
	echo "Downloading vault $(VAULT_VERSION) to $(VAULT)..." ;\
	OS=$(shell go env GOOS) ;\
	ARCH=$(shell go env GOARCH) ;\
	curl --create-dirs -sSLo $(VAULT)-$(VAULT_VERSION).zip https://releases.hashicorp.com/vault/$(VAULT_VERSION)/vault_$(VAULT_VERSION)_$${OS}_$${ARCH}.zip ;\
	unzip -o $(VAULT)-$(VAULT_VERSION).zip -d $(LOCALBIN)/ ;\
	mv $(VAULT) $(VAULT)-$(VAULT_VERSION) ;\
	rm -f $(VAULT)-$(VAULT_VERSION).zip ;\
	} ;\
	ln -sf $(VAULT)-$(VAULT_VERSION) $(VAULT)

.PHONY: helm
HELM ?= $(LOCALBIN)/helm
helm: ## Download helm locally if necessary.
	@[ -f "$(HELM)-$(HELM_VERSION)" ] || { \
	set -e ;\
	echo "Downloading helm $(HELM_VERSION) to $(HELM)..." ;\
	OS=$(shell go env GOOS) ;\
	ARCH=$(shell go env GOARCH) ;\
	curl --create-dirs -sSLo $(HELM).tar.gz https://get.helm.sh/helm-$(HELM_VERSION)-$${OS}-$${ARCH}.tar.gz ;\
	tar -xf $(HELM).tar.gz -C $(LOCALBIN)/ ;\
	mv $(LOCALBIN)/$${OS}-$${ARCH}/helm $(HELM)-$(HELM_VERSION) ;\
	rm -f $(HELM).tar.gz ;\
	rm -rf $(LOCALBIN)/$${OS}-$${ARCH} ;\
	} ;\
	ln -sf $(HELM)-$(HELM_VERSION) $(HELM)

.PHONY: helm-unittest
helm-unittest: helm ## Download helm unittest plugin locally if necessary.
	${HELM} plugin list | grep -q unittest || ${HELM} plugin install --verify=false https://github.com/helm-unittest/helm-unittest.git

.PHONY: clean
clean:
	rm -rf $(LOCALBIN) ./bundle ./bundle-* ./charts
