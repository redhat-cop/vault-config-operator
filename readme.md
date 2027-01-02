![build status](https://github.com/redhat-cop/vault-config-operator/actions/workflows/push.yaml/badge.svg)
[![Go Report Card](https://goreportcard.com/badge/github.com/redhat-cop/vault-config-operator)](https://goreportcard.com/report/github.com/redhat-cop/vault-config-operator)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/redhat-cop/vault-config-operator)
[![CRD Docs](https://img.shields.io/badge/CRD-Docs-brightgreen)](https://doc.crds.dev/github.com/redhat-cop/vault-config-operator)

> [!IMPORTANT]
> I am bringing this project under a spec-driven development methodology called BMAD to help accelerate development.
>
> The development plan is roughly:
> 1. Full unit test coverage -- done
> 2. Full integration test coverage -- done
> 3. Cross-cutting refactoring (`CRD` type homogeneity, code duplication, lint, OLM warnings) -- we are here
> 4. Full documentation coverage
> 5. Tech stack upgrade to latest
> 6. Full Vault API coverage
>
> The goal is to complete all of this without introducing disruption. If you encounter any issues along the way, please let me know as always.

- [Vault Config Operator](#vault-config-operator)
  - [Authentication Engines](#authentication-engines)
  - [Policy management](#policy-management)
  - [Secret Engines](#secret-engines)
  - [Secret Management](#secret-management)
  - [Identities](#identities)
  - [Namespaces](#namespaces)
  - [Audit Management](#audit-management)
  - [The common authentication section](#the-common-authentication-section)
  - [End to end example](#end-to-end-example)
  - [Contributing a new Vault type](#contributing-a-new-vault-type)
  - [Initializing the connection to Vault](#initializing-the-connection-to-vault)
  - [The Common connection section](#the-common-connection-section)
  - [Note on deleting resources](#note-on-deleting-resources)
  - [Deploying the Operator](#deploying-the-operator)
    - [Multiarch Support](#multiarch-support)
    - [Deploying with Helm](#deploying-with-helm)
    - [Deploying with OLM on OpenShift](#deploying-with-olm-on-openshift)
  - [Metrics](#metrics)
    - [Testing metrics](#testing-metrics)
  - [Development](#development)
    - [Setup](#setup)
    - [Running the operator locally](#running-the-operator-locally)
      - [Deploy a Vault instance](#deploy-a-vault-instance)
      - [Configure an Kubernetes Authentication mount point](#configure-an-kubernetes-authentication-mount-point)
      - [Run the operator](#run-the-operator)
    - [Test Manually](#test-manually)
    - [Test helm chart locally](#test-helm-chart-locally)
      - [Run the automated helmchart test](#run-the-automated-helmchart-test)
      - [Manually test the helmchart](#manually-test-the-helmchart)
  - [Building/Pushing the operator image](#buildingpushing-the-operator-image)
  - [Deploy to OLM via bundle](#deploy-to-olm-via-bundle)
  - [Integration Test](#integration-test)
  - [Releasing](#releasing)
    - [Cleaning up](#cleaning-up)

# Vault Config Operator

This operator helps set up Vault Configurations. The main intent is to do so such that subsequently pods can consume the secrets made available.
There are two main principles through all of the capabilities of this operator:

1. high-fidelity API. The CRD exposed by this operator reflect field by field the Vault APIs. This is because we don't want to make any assumption on the kinds of configuration workflow that user will set up. That being said the Vault API is very extensive and we are starting with enough API coverage to support, we think, some simple and very common configuration workflows.
2. attention to security (after all we are integrating with a security tool). To prevent credential leaks we give no permissions to the operator itself against Vault. All APIs exposed by this operator contains enough information to authenticate to Vault using a local service account (local to the namespace where the API exist). In other word for a namespace user to be abel to successfully configure Vault, a service account in that namespace must have been previously given the needed Vault permissions.

Currently this operator covers the following Vault APIs:

## Authentication Engines

See the [auth engines index](./docs/auth-engines/index.md) for the full list.

1. [AuthEngineMount](./docs/auth-engines/index.md#authenginemount) Sets up a [Vault Authentication Endpoint](https://developer.hashicorp.com/vault/docs/auth)
2. [KubernetesAuthEngineConfig](./docs/auth-engines/kubernetes.md#kubernetesauthengineconfig) Configures a [Vault Kubernetes Authentication Endpoint](https://developer.hashicorp.com/vault/docs/auth/kubernetes).
   - [KubernetesAuthEngineRole](./docs/auth-engines/kubernetes.md#kubernetesauthenginerole) Configures a Vault [Kubernetes Authentication](https://developer.hashicorp.com/vault/docs/auth/kubernetes) Role
3. [LDAPAuthEngineConfig](./docs/auth-engines/ldap.md#ldapauthengineconfig) Configures a [Vault LDAP Authentication Endpoint](https://developer.hashicorp.com/vault/docs/auth/ldap).
   - [LDAPAuthEngineGroup](./docs/auth-engines/ldap.md#ldapauthenginegroup) Creates or updates [Vault LDAP Authentication Engine Group](https://developer.hashicorp.com/vault/api-docs/auth/ldap#create-update-ldap-group) policies.
4. [JWTOIDCAuthEngineConfig](./docs/auth-engines/jwt-oidc.md#jwtoidcauthengineconfig) Configures a [Vault JWT/OIDC Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/jwt)
   - [JWTOIDCAuthEngineRole](./docs/auth-engines/jwt-oidc.md#jwtoidcauthenginerole) Register a role in an Authentication Engine Mount of type [JWT/OIDC](https://developer.hashicorp.com/vault/api-docs/auth/jwt#create-update-role)
5. [AzureAuthEngineConfig](./docs/auth-engines/azure.md#azureauthengineconfig) Configures a [Vault Azure Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/azure)
   - [AzureAuthEngineRole](./docs/auth-engines/azure.md#azureauthenginerole) Configures a Vault [Azure Authentication](https://developer.hashicorp.com/vault/api-docs/auth/azure) Role
6. [AliCloudAuthEngineRole](./docs/auth-engines/alicloud.md#alicloudauthenginerole) Configures a Vault [AliCloud Authentication](https://developer.hashicorp.com/vault/api-docs/auth/alicloud) Role
7. [AppRoleAuthEngineRole](./docs/auth-engines/approle.md#approleauthenginerole) Configures a Vault [AppRole Authentication](https://developer.hashicorp.com/vault/api-docs/auth/approle) Role
8. [AWSAuthEngineClientConfig](./docs/auth-engines/aws.md#awsauthengineclientconfig) Configures a [Vault AWS Authentication](https://developer.hashicorp.com/vault/api-docs/auth/aws) client
   - [AWSAuthEngineIdentityConfig](./docs/auth-engines/aws.md#awsauthengineidentityconfig) Configures AWS IAM identity for Vault AWS Authentication
   - [AWSAuthEngineRole](./docs/auth-engines/aws.md#awsauthenginerole) Configures a Vault [AWS Authentication](https://developer.hashicorp.com/vault/api-docs/auth/aws) Role
9. [GCPAuthEngineConfig](./docs/auth-engines/gcp.md#gcpauthengineconfig) Configures a [Vault GCP Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/gcp)
   - [GCPAuthEngineRole](./docs/auth-engines/gcp.md#gcpauthenginerole) Configures a Vault [GCP Authentication](https://developer.hashicorp.com/vault/api-docs/auth/gcp) Role
10. [GitHubAuthEngineConfig](./docs/auth-engines/github.md#githubauthengineconfig) Configures a [Vault GitHub Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/github)
    - [GitHubAuthEngineTeamMap](./docs/auth-engines/github.md#githubauthengineteammap) Maps a GitHub team to Vault policies
    - [GitHubAuthEngineUserMap](./docs/auth-engines/github.md#githubauthengineusermap) Maps a GitHub user to Vault policies
11. [OktaAuthEngineConfig](./docs/auth-engines/okta.md#oktaauthengineconfig) Configures a [Vault Okta Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/okta)
    - [OktaAuthEngineGroup](./docs/auth-engines/okta.md#oktaauthenginegroup) Maps an Okta group to Vault policies
12. [OCIAuthEngineConfig](./docs/auth-engines/oci.md#ociauthengineconfig) Configures a [Vault OCI Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/oci)
    - [OCIAuthEngineRole](./docs/auth-engines/oci.md#ociauthenginerole) Configures a Vault [OCI Authentication](https://developer.hashicorp.com/vault/api-docs/auth/oci) Role
13. [CFAuthEngineConfig](./docs/auth-engines/cloud-foundry.md#cfauthengineconfig) Configures a [Vault Cloud Foundry Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/cf)
    - [CFAuthEngineRole](./docs/auth-engines/cloud-foundry.md#cfauthenginerole) Configures a Vault [Cloud Foundry Authentication](https://developer.hashicorp.com/vault/api-docs/auth/cf) Role
14. [RADIUSAuthEngineConfig](./docs/auth-engines/radius.md#radiusauthengineconfig) Configures a [Vault RADIUS Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/radius)
    - [RADIUSAuthEngineUser](./docs/auth-engines/radius.md#radiusauthengineuser) Configures a Vault [RADIUS Authentication](https://developer.hashicorp.com/vault/api-docs/auth/radius) User
15. [KerberosAuthEngineConfig](./docs/auth-engines/kerberos.md#kerberosauthengineconfig) Configures a [Vault Kerberos Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/kerberos)
    - [KerberosAuthEngineLDAPConfig](./docs/auth-engines/kerberos.md#kerberosauthengineldapconfig) Configures LDAP group lookup for Kerberos Authentication
    - [KerberosAuthEngineGroup](./docs/auth-engines/kerberos.md#kerberosauthenginegroup) Maps a Kerberos group to Vault policies
16. [CertAuthEngineConfig](./docs/auth-engines/cert.md#certauthengineconfig) Configures a [Vault TLS Certificate Authentication Endpoint](https://developer.hashicorp.com/vault/api-docs/auth/cert)
    - [CertAuthEngineRole](./docs/auth-engines/cert.md#certauthenginerole) Configures a Vault [TLS Certificate Authentication](https://developer.hashicorp.com/vault/api-docs/auth/cert) Role
17. [UserpassAuthEngineUser](./docs/auth-engines/userpass.md#userpassauthengineuser) Configures a Vault [Username & Password Authentication](https://developer.hashicorp.com/vault/api-docs/auth/userpass) User

## Policy management

1. [Policy](./docs/policy-management.md#policy) Configures Vault [Policies](https://developer.hashicorp.com/vault/docs/concepts/policies)
2. [PasswordPolicy](./docs/policy-management.md#passwordpolicy) Configures Vault [Password Policies](https://developer.hashicorp.com/vault/docs/concepts/password-policies)

## Secret Engines

See the [secret engines index](./docs/secret-engines/index.md) for the full list.

1. [SecretEngineMount](./docs/secret-engines/index.md#secretenginemount) Configures a Mount point for a [SecretEngine](https://developer.hashicorp.com/vault/docs/secrets)
2. [DatabaseSecretEngineConfig](./docs/secret-engines/database.md#databasesecretengineconfig) Configures a [Database Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/databases) Connection
   - [DatabaseSecretEngineRole](./docs/secret-engines/database.md#databasesecretenginerole) Configures a [Database Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/databases) Role
   - [DatabaseSecretEngineStaticRole](./docs/secret-engines/database.md#databasesecretenginestaticrole) Configures a [Database Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/databases) Static Role
3. [GitHubSecretEngineConfig](./docs/secret-engines/github.md#githubsecretengineconfig) Configures a Github Application to produce tokens, see also the [vault-plugin-secrets-github](https://github.com/martinbaillie/vault-plugin-secrets-github)
   - [GitHubSecretEngineRole](./docs/secret-engines/github.md#githubsecretenginerole) Configures a Github Application to produce scoped tokens, see also the [vault-plugin-secrets-github](https://github.com/martinbaillie/vault-plugin-secrets-github)
4. [PKISecretEngineConfig](./docs/secret-engines/pki.md#pkisecretengineconfig) Configures a [PKI Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/pki)
   - [PKISecretEngineRole](./docs/secret-engines/pki.md#pkisecretenginerole) Configures a [PKI Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/pki) Role
5. [QuaySecretEngineConfig](./docs/secret-engines/quay.md#quaysecretengineconfig) Configures a Quay server to produce Robot accounts, see also the [vault-plugin-secrets-quay](https://github.com/redhat-cop/vault-plugin-secrets-quay)
   - [QuaySecretEngineRole](./docs/secret-engines/quay.md#quaysecretenginerole) Configures a Quay server to produce credentials for a Robot account, see also the [vault-plugin-secrets-quay](https://github.com/redhat-cop/vault-plugin-secrets-quay)
   - [QuaySecretEngineStaticRole](./docs/secret-engines/quay.md#quaysecretenginestaticrole) Configures a Quay server to produce credentials for a Robot account using a fixed username and generated credentials, see also the [vault-plugin-secrets-quay](https://github.com/redhat-cop/vault-plugin-secrets-quay)
6. [RabbitMQSecretEngineConfig](./docs/secret-engines/rabbitmq.md#rabbitmqsecretengineconfig) Configures a [RabbitMQ Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/rabbitmq#rabbitmq-secrets-engine)
   - [RabbitMQSecretEngineRole](./docs/secret-engines/rabbitmq.md#rabbitmqsecretenginerole) Configures a [RabbitMQ Secret Engine Role](https://developer.hashicorp.com/vault/docs/secrets/rabbitmq#rabbitmq-secrets-engine)
7. [KubernetesSecretEngineConfig](./docs/secret-engines/kubernetes.md#kubernetessecretengineconfig) Configures a [Kubernetes Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/kubernetes) Connection
   - [KubernetesSecretEngineRole](./docs/secret-engines/kubernetes.md#kubernetessecretenginerole) Configures a [Kubernetes Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/kubernetes) Role
8. [AzureSecretEngineConfig](./docs/secret-engines/azure.md#azuresecretengineconfig) Configures an [Azure Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/azure) Connection
   - [AzureSecretEngineRole](./docs/secret-engines/azure.md#azuresecretenginerole) Configures an [Azure Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/azure) Role
9. [AWSSecretEngineConfig](./docs/secret-engines/aws.md#awssecretengineconfig) Configures an [AWS Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/aws) Connection
   - [AWSSecretEngineRole](./docs/secret-engines/aws.md#awssecretenginerole) Configures an [AWS Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/aws) Role
10. [ConsulSecretEngineConfig](./docs/secret-engines/consul.md#consulsecretengineconfig) Configures a [Consul Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/consul) Connection
    - [ConsulSecretEngineRole](./docs/secret-engines/consul.md#consulsecretenginerole) Configures a [Consul Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/consul) Role
11. [GCPSecretEngineConfig](./docs/secret-engines/gcp.md#gcpsecretengineconfig) Configures a [GCP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/gcp) Connection
    - [GCPSecretEngineRoleset](./docs/secret-engines/gcp.md#gcpsecretengineroleset) Configures a [GCP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/gcp) Roleset
    - [GCPSecretEngineStaticAccount](./docs/secret-engines/gcp.md#gcpsecretenginestaticaccount) Configures a [GCP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/gcp) Static Account
12. [LDAPSecretEngineConfig](./docs/secret-engines/ldap.md#ldapsecretengineconfig) Configures an [LDAP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/ldap) Connection
    - [LDAPSecretEngineStaticRole](./docs/secret-engines/ldap.md#ldapsecretenginestaticrole) Configures an [LDAP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/ldap) Static Role
    - [LDAPSecretEngineDynamicRole](./docs/secret-engines/ldap.md#ldapsecretenginedynamicrole) Configures an [LDAP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/ldap) Dynamic Role
13. [SSHSecretEngineConfig](./docs/secret-engines/ssh.md#sshsecretengineconfig) Configures an [SSH Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/ssh) CA (certificate signing key behavior)
    - [SSHSecretEngineRole](./docs/secret-engines/ssh.md#sshsecretenginerole) Configures an [SSH Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/ssh) Role
14. [MongoDBAtlasSecretEngineConfig](./docs/secret-engines/mongodb-atlas.md#mongodbatlassecretengineconfig) Configures a [MongoDB Atlas Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/mongodbatlas) Connection
    - [MongoDBAtlasSecretEngineRole](./docs/secret-engines/mongodb-atlas.md#mongodbatlassecretenginerole) Configures a [MongoDB Atlas Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/mongodbatlas) Role
15. [NomadSecretEngineConfig](./docs/secret-engines/nomad.md#nomadsecretengineconfig) Configures a [Nomad Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/nomad) Connection
    - [NomadSecretEngineRole](./docs/secret-engines/nomad.md#nomadsecretenginerole) Configures a [Nomad Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/nomad) Role
16. [TerraformCloudSecretEngineConfig](./docs/secret-engines/terraform-cloud.md#terraformcloudsecretengineconfig) Configures a [Terraform Cloud Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/terraform) Connection
    - [TerraformCloudSecretEngineRole](./docs/secret-engines/terraform-cloud.md#terraformcloudsecretenginerole) Configures a [Terraform Cloud Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/terraform) Role
17. [TOTPSecretEngineKey](./docs/secret-engines/totp.md#totpsecretenginekey) Configures a [TOTP Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/totp) Key
18. [TransitSecretEngineKey](./docs/secret-engines/transit.md#transitsecretenginekey) Configures a [Transit Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/transit) Key

## Secret Management

1. [RandomSecret](./docs/secret-management.md#randomsecret) Creates a random secret in a vault [kv Secret Engine](https://developer.hashicorp.com/vault/docs/secrets/kv) with one password field generated using a [PasswordPolicy](https://developer.hashicorp.com/vault/docs/concepts/password-policies)
2. [VaultSecret](./docs/secret-management.md#vaultsecret) Creates a K8s Secret from one or more Vault Secrets

## System Backend

1. [QuotaConfig](./docs/system-backend/quotas.md#quotaconfig) Configures the global [Vault Quota Config](https://developer.hashicorp.com/vault/api-docs/system/quotas-config) (rate-limit audit logging, exempt paths)
2. [RateLimitQuota](./docs/system-backend/quotas.md#ratelimitquota) Configures a [Vault Rate Limit Quota](https://developer.hashicorp.com/vault/api-docs/system/rate-limit-quotas) to restrict request rates
3. [LeaseCountQuota](./docs/system-backend/quotas.md#leasecountquota) Configures a [Vault Lease Count Quota](https://developer.hashicorp.com/vault/api-docs/system/lease-count-quotas) to restrict lease counts (Enterprise only)
4. [CORSConfig](./docs/system-backend/cors.md#corsconfig) Configures the [Vault CORS Settings](https://developer.hashicorp.com/vault/api-docs/system/config-cors) (allowed origins and headers)
5. [KeyRotationConfig](./docs/system-backend/key-rotation.md#keyrotationconfig) Configures the [Vault Automatic Key Rotation](https://developer.hashicorp.com/vault/api-docs/system/rotate-config) schedule
6. [RotationPolicy](./docs/system-backend/rotation-policy.md#rotationpolicy) Configures a [Vault Rotation Policy](https://developer.hashicorp.com/vault/api-docs/system/policies-rotation) for automatic credential rotation retry behavior (Enterprise only)
7. [UICustomHeader](./docs/system-backend/ui-headers.md#uicustomheader) Configures a [Vault UI Custom Header](https://developer.hashicorp.com/vault/api-docs/system/config-ui-headers) for custom response headers on UI requests
8. [LoggerConfig](./docs/system-backend/loggers.md#loggerconfig) Configures a [Vault Logger Level](https://developer.hashicorp.com/vault/api-docs/system/loggers) for runtime log verbosity adjustment

## Identities

1. [Entity](./docs/identities.md#entity) Creates a [Vault Entity](https://developer.hashicorp.com/vault/api-docs/secret/identity/entity).
2. [EntityAlias](./docs/identities.md#entityalias) Creates a [Vault EntityAlias](https://developer.hashicorp.com/vault/api-docs/secret/identity/entity-alias).
3. [Group](./docs/identities.md#group) Creates a [Vault Group](https://developer.hashicorp.com/vault/docs/concepts/identity#identity-groups).
4. [GroupAlias](./docs/identities.md#groupalias) Creates a [Vault GroupAlias](https://developer.hashicorp.com/vault/api-docs/secret/identity/group-alias).
5. [IdentityOIDCProvider](./docs/identities.md#identityoidcprovider) Creates a [Vault OIDC Provider](https://developer.hashicorp.com/vault/api-docs/secret/identity/oidc-provider#create-or-update-a-provider).
6. [IdentityOIDCScope](./docs/identities.md#identityoidcscope) Creates a [Vault OIDC Scope](https://developer.hashicorp.com/vault/api-docs/secret/identity/oidc-provider#create-or-update-a-scope).
7. [IdentityOIDCClient](./docs/identities.md#identityoidcclient) Creates a [Vault OIDC Client](https://developer.hashicorp.com/vault/api-docs/secret/identity/oidc-provider#create-or-update-a-client).
8. [IdentityOIDCAssignment](./docs/identities.md#identityoidcassignment) Creates a [Vault OIDC Assignment](https://developer.hashicorp.com/vault/api-docs/secret/identity/oidc-provider#create-or-update-an-assignment).
9. [IdentityTokenConfig](./docs/identities.md#identitytokenconfig) Configures the [Identity Tokens backend](https://developer.hashicorp.com/vault/api-docs/secret/identity/tokens#configure-the-identity-tokens-backend).
10. [IdentityTokenKey](./docs/identities.md#identitytokenkey) Creates a [named key](https://developer.hashicorp.com/vault/api-docs/secret/identity/tokens#create-a-named-key) for signing identity tokens.
11. [IdentityTokenRole](./docs/identities.md#identitytokenrole) Creates a [role](https://developer.hashicorp.com/vault/api-docs/secret/identity/tokens#create-or-update-a-role) for generating identity tokens.

## Namespaces

1. [Namespace](./docs/namespaces.md#namespace-management) Creates a [Vault Namespace](https://developer.hashicorp.com/vault/docs/enterprise/namespaces) (Enterprise).

## Audit Management

1. [Audit](./docs/audit-management.md#audit) Configures Vault [Audit Devices](https://developer.hashicorp.com/vault/docs/audit) for detailed logging of requests and responses.
2. [AuditRequestHeader](./docs/audit-management.md#auditrequestheader) Configures which HTTP request headers should be captured in [Vault audit logs](https://developer.hashicorp.com/vault/docs/audit).

## The common authentication section

All APIs share a common authentication section, details can be found [here](./docs/auth-section.md)
Every time a resource is reconciled a new authentication is performed and a new token is requeued from Vault. For the token will be used for reconcile cycle possible for a few calls and then forgotten. The whole process should normally take a fraction of a second, maybe a few seconds on a very busy pod. It is recommended to dedicate an authentication engine just for the vault-configuration-operator controller and keep the token TTL so 10-20s. This will prevent a proliferation of tokens on the Vault side.



## End to end example

See [this section](./docs/end-to-end-example.md) for an example scenario in which this operator could be used.

## Contributing a new Vault type

See [this section](./docs/contributing-vault-apis.md) of the documentation for a details on how to contribute a new type.

## Initializing the connection to Vault

At the moment the connection to Vault can be initialized with [Vault's standard environment variables](https://developer.hashicorp.com/vault/docs/commands#configure-environment-variables).
See the [OLM documentation](https://github.com/operator-framework/operator-lifecycle-manager/blob/master/doc/design/subscription-config.md#env) on how to pass environment variables via a Subscription.
The variable that are read at client initialization are listed [here](https://github.com/hashicorp/vault/blob/main/api/client.go#L36).

Additionally, the operator checks for an environment variable named `CACHE_VAULT_TOKEN`. If set to a value of `"true"`, the operator will cache the Vault clients (and tokens) it creates per tuple of:
- Vault namespace
- Kubernetes namespace
- Kubernetes service account
- Kubernetes auth engine path
- Kubernetes auth engine role

By default, or if the variable is set to any other value, the operator will create a new client with a new token for each request it makes to Vault.

SyncPeriod determines the minimum frequency at which watched resources are reconciled. Set the environment variable named `SYNC_PERIOD_SECONDS` to update the frequency at which watched resources are reconciled. It defaults to 10 hours if unset and ONLY works when `ENABLE_DRIFT_DETECTION` is set to `true`. The reconciliation also accounts for any drift that may have happened in Vault since the last reconciliation. This feature is disabled by default to maintain optimal performance.

Set `WATCH_NAMESPACE` to a comma-separated list of namespaces to limit the operator to them, for example when more than one operator runs in a cluster, each for its own Vault. When unset or empty, the operator watches all namespaces.

Set `VAULT_METRICS_NORMALIZE_PATHS` to `"true"` to collapse dynamic path segments in the Vault API Prometheus metrics `path` label (e.g., `sys/policies/acl/my-policy` → `sys/policies/acl/*`). This reduces metric cardinality in large deployments. When unset or `"false"`, the raw Vault path is used. See [Vault API Metrics](#vault-api-metrics) for details.

For certificates, the recommended approach is to mount the secret or configmap containing the certificate as described [here](https://github.com/operator-framework/operator-lifecycle-manager/blob/master/doc/design/subscription-config.md#volumes), and the configure the corresponding variables to point at the files location in the mounted path.

Here is an example:

This is a configmap that will be injected with the OpenShift service-ca, you will have different ways of injecting your CA:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  annotations:
    service.beta.openshift.io/inject-cabundle: "true"
  name: ocp-service-ca
```

Here is the subscription using that configmap:

```yaml
apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name: vault-config-operator
spec:
  channel: alpha
  installPlanApproval: Automatic
  name: vault-config-operator
  source: community-operators
  sourceNamespace: openshift-marketplace
  config:
    env:
    - name: VAULT_CACERT
      value: /vault-ca/ca.crt
    volumes:
    - name: vault-ca
      configMap:
        name: ocp-service-ca
    volumeMounts:
    - mountPath: /vault-ca
      name: vault-ca
```

## The Common connection section

All APIs share a common connection section. This section can be used to override how connections to Vault are established, essentially changing the above explained behavior. With feature it is potentially possible to connect to multiple vault instance from a single cluster.

Here is an example:

```yaml
  connection:
    address: 'https://vault.vault2.svc:8200'
    tLSConfig:
      cacert: |
        -----BEGIN CERTIFICATE-----
        MIIDUTCCAjmgAwIBAgIIW+spyyCjRaIwDQYJKoZIhvcNAQELBQAwNjE0MDIGA1UE
        Awwrb3BlbnNoaWZ0LXNlcnZpY2Utc2VydmluZy1zaWduZXJAMTY3NDc3NDQ3MzAe
        Fw0yMzAxMjYyMzA3NTNaFw0yNTAzMjYyMzA3NTRaMDYxNDAyBgNVBAMMK29wZW5z
        aGlmdC1zZXJ2aWNlLXNlcnZpbmctc2lnbmVyQDE2NzQ3NzQ0NzMwggEiMA0GCSqG
        SIb3DQEBAQUAA4IBDwAwggEKAoIBAQC8+qF40DBauBGBgk14iCwzDZ5s9J/0rzRi
        x/aLm9DYabtrar1mz6T41UstX4ulgxnU+QrQYN8X1NROzlksC4fFPI3lmmjI95PU
        xshv5z3wjKlEq5sI4RqyzAqgww5EMnBz5aaaElFBRZhgFymylc347kR7ZMpx8H9b
        LuyAf4zOuherbUO6xYREPKyZwFC1HHZpjnXtrTYNsFvB2GQjnTNWHZdCfdZVHtZx
        /vmTlPQGXMnoYBvKH74jxbQVYcu/UGtifj/Q4LpPn05YYvq6xQcYq+H6dLC4gD/W
        Z1bFgLZUH5+Xx/mPldrvZBhqINvVo3qR+7U8TiGnoyGUYCdv8k2RAgMBAAGjYzBh
        MA4GA1UdDwEB/wQEAwICpDAPBgNVHRMBAf8EBTADAQH/MB0GA1UdDgQWBBSaW5QB
        6lFBObTYaebBNKMlOXp8VDAfBgNVHSMEGDAWgBSaW5QB6lFBObTYaebBNKMlOXp8
        VDANBgkqhkiG9w0BAQsFAAOCAQEAmVnCbvFRs0Z13tgWE3J51dcrzhyuBEbdAWfU
        5MHrDKw7Sm3N67UC/Av01G6XDIZh8lW6s+foOES3IXWv/ayH4Sc91U92/K17Cls6
        s6ZuC6KDd/X0ez6G8URbvB9gwlrst3WVnD0Qefb36K4YqfRF9j4KTAbDXLZuGpZK
        lMk0STHHRm7IeVBnSEqrs8AxLdn+wgnPEdag7Z89BvRhhscQivZwsSBwSegalmdb
        UIfKX64wKllQs2sd6eSvDZxDheB1YGM2nYQDYZeWb0gskPsakYUcTfouvXBYrXMf
        mHyYxYdDK+drEiV6RB1s8swFPdVaLMe2U0KedY486JFk1aKHqA==
        -----END CERTIFICATE-----
```

This section features the same options that are available via environment variables when using the `vault` client. Keep in mind that this configuration override the default explained above, so you need to specify only the field that need to be different.

## Note on deleting resources

As mentioned in the introduction, this operator is built on the philosophy of a one to one high fidelity mapping between CRDs and vault APIs. Some Vault APIs though are not fully REST compliant. In particular some resources cannot be deleted. This mostly happens on configuration resources (either authentication or secret engine configuration). Configuration resources in general cannot be deleted when there is a 1 to 1 relationship (as opposed to one to many) between the mount and the configuration.
CRDs corresponding to configuration resources can be identified by the Config postfix. When a CRD of a non deletable configuration is deleted in Kubernetes, this result in a no-op. The only way to delete the configuration is to also delete the corresponding mount.

## Deploying the Operator

This is a cluster-level operator that you can deploy in any namespace, `vault-config-operator` is recommended.

It is recommended to deploy this operator using [`Helm`](https://helm.sh/). Alternatively, on OpenShift you can deploy it using the [Operator Lifecycle Manager (OLM)](https://olm.operatorframework.io/).

### Multiarch Support

| Arch  | Support  |
|:-:|:-:|
| amd64  | ✅ |
| arm64  | ✅  |
| ppc64le  | ✅  |
| s390x  | ✅  |

### Deploying with Helm

Here are the instructions to install the latest release with Helm.

```sh
oc new-project vault-config-operator
helm repo add vault-config-operator https://redhat-cop.github.io/vault-config-operator
helm repo update
helm install vault-config-operator vault-config-operator/vault-config-operator
```

This can later be updated with the following commands:

```sh
helm repo update
helm upgrade vault-config-operator vault-config-operator/vault-config-operator
```

If you want the installation to create self-signed certificates for the webhook and the metrics server, set `enableCertManager` to `true`. The installation will create a self-signed issuer and the required certificates. Set `certificate.privateKey` (for example `{algorithm: ECDSA, size: 256}`) to choose their key algorithm; cert-manager otherwise defaults to RSA.

If you want to provide your own `cert-manager` certificates instead, please create the following two certificates:
- A certificate with a name of your choice in the operator's target namespace, with secret name `vault-config-operator-webhook-service-cert`, for the following domain names:
  - `vault-config-operator-webhook-service.<target namespace>.svc`
  - `vault-config-operator-webhook-service.<target namespace>.svc.cluster.local`
- A certificate with a name of your choice in the operator's target namespace, with secret name `vault-config-operator-metrics-service-cert`, for the following domain names:
  - `vault-config-operator-controller-manager-metrics-service.<target namespace>.svc`
  - `vault-config-operator-controller-manager-metrics-service.<target namespace>.svc.cluster.local`

### Deploying with OLM on OpenShift

> **Note**: This operator is not currently published to [OperatorHub](https://operatorhub.io/). To deploy it via OLM you need to create a `CatalogSource` pointing to the operator's catalog image and then subscribe to it.

First, create the namespace:

```sh
oc new-project vault-config-operator
```

Next, create an `OperatorGroup` and a `Subscription` in the target namespace:

```yaml
apiVersion: operators.coreos.com/v1
kind: OperatorGroup
metadata:
  name: vault-config-operator
  namespace: vault-config-operator
spec:
  targetNamespaces: []
---
apiVersion: operators.coreos.com/v1alpha1
kind: Subscription
metadata:
  name: vault-config-operator
  namespace: vault-config-operator
spec:
  channel: alpha
  installPlanApproval: Automatic
  name: vault-config-operator
  source: vault-config-operator-catalog
  sourceNamespace: openshift-marketplace
```

You can apply these manifests directly:

```sh
oc apply -f <catalog-source-file>.yaml
oc apply -f <subscription-file>.yaml -n vault-config-operator
```

After a few moments the operator should be running in the `vault-config-operator` namespace. You can also find and install the operator from the OperatorHub tab in the OpenShift console once the `CatalogSource` is created.

See the [OLM documentation](https://olm.operatorframework.io/) for more details on managing operators with the Operator Lifecycle Manager.

## Metrics

Prometheus compatible metrics are exposed by the Operator and can be integrated into OpenShift's default cluster monitoring. To enable OpenShift cluster monitoring, label the namespace the operator is deployed in with the label `openshift.io/cluster-monitoring="true"`.

```sh
oc label namespace <namespace> openshift.io/cluster-monitoring="true"
```

### Vault API Metrics

The operator automatically records Prometheus metrics for every Vault API call it makes. These metrics are available on the standard `/metrics` endpoint alongside the controller-runtime metrics.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `vault_api_requests_total` | Counter | `vault_address`, `method`, `path`, `status_code` | Total number of Vault API requests |
| `vault_api_request_duration_seconds` | Histogram | `vault_address`, `method`, `path` | Duration of Vault API requests in seconds |

**Labels:**

- `vault_address` — the `host:port` of the target Vault instance (e.g., `vault.example.com:8200`), allowing multi-instance traffic to be distinguished
- `method` — the HTTP method (`GET`, `PUT`, `DELETE`, etc.)
- `path` — the Vault API path with the `v1/` prefix stripped (e.g., `sys/policies/acl/my-policy`, `auth/kubernetes/role/my-role`)
- `status_code` — the HTTP response status code (e.g., `200`, `404`, `503`)

#### Path Normalization

By default, the `path` label contains the raw Vault API path (with only `v1/` stripped). For large deployments with many CRs, this can produce high-cardinality metrics. Set the environment variable `VAULT_METRICS_NORMALIZE_PATHS=true` to collapse dynamic path segments into `*`:

| Raw Path | Normalized Path |
|----------|----------------|
| `sys/policies/acl/my-policy` | `sys/policies/acl/*` |
| `sys/quotas/rate-limit/my-quota` | `sys/quotas/rate-limit/*` |
| `auth/kubernetes/role/my-role` | `auth/*/role/*` |
| `auth/kubernetes/login` | `auth/*/login` |
| `database/config/my-db` | `*/config/*` |
| `database/roles/my-role` | `*/roles/*` |
| `sys/mounts/secret/tune` | `sys/mounts/*/tune` |

#### Reconcile Trace Logging

For troubleshooting reconciliation behavior, set the log verbosity to level 6 (`-v=6` or `--zap-log-level=6`). At this level, the operator logs each reconciliation decision: read result (found/not-found), drift decision (in-sync/out-of-sync), and action taken (create/update/skip) with the Vault path involved. At default verbosity, no additional output is produced.

### Testing metrics

Openshift monitoring...

```sh
export operatorNamespace=vault-config-operator
oc label namespace ${operatorNamespace} openshift.io/cluster-monitoring="true"
oc rsh -n openshift-monitoring -c prometheus prometheus-k8s-0 /bin/bash
export operatorNamespace=vault-config-operator
curl -v --data-urlencode "query=controller_runtime_active_workers{namespace=\"${operatorNamespace}\"}" localhost:9090/api/v1/query
exit
```

in Kubernetes...

See the [Test helm chart locally](#test-helm-chart-locally) section to run the helmchart test which will also test that metrics work against a k8s kind cluster.

## Development

### Setup

If using vscode, you may need a `./.vscode/settings.json` file in this directory to make gopls happy since build tags are used.

See <https://github.com/golang/vscode-go/blob/master/docs/settings.md#buildbuildflags>

```json
{
    "gopls": {
        "ui.completion.usePlaceholders": true,
        "build.buildFlags": [
            "--tags=integration"
        ]
    },
}
```

To launch the debugger locally in vscode you may need a `./.vscode/launch.json` to specify a different Vault address instance and/or disable webhooks (see the operator-sdk [webhooks run-locally](https://sdk.operatorframework.io/docs/building-operators/golang/webhook/#run-locally) docs for more info).

The following example allows for running a debugger using the Vault instance created by first running the `make integration` command.

```json
{
    // Use IntelliSense to learn about possible attributes.
    // Hover to view descriptions of existing attributes.
    // For more information, visit: https://go.microsoft.com/fwlink/?linkid=830387
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Package",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceRoot}",
            "args": [
                "--health-probe-bind-address", ":8888",
            ],
            "env": {
                "ENABLE_WEBHOOKS": "false",
                "VAULT_ADDR": "http://localhost:8200",
            }
        }
    ]
}
```

Afterwards, selecting Run->Start Debugging in vscode should start the debugger.

### Running the operator locally

#### Deploy a Vault instance

If you don't have a Vault instance available for testing, deploy one with these steps:

```sh
helm repo add hashicorp https://helm.releases.hashicorp.com
oc new-project vault
oc adm policy add-role-to-user admin -z vault -n vault
export cluster_base_domain=$(oc get dns cluster -o jsonpath='{.spec.baseDomain}')
helm upgrade vault hashicorp/vault -i --create-namespace -n vault --atomic -f ./config/local-development/vault-values.yaml --set server.route.host=vault-vault.apps.${cluster_base_domain}
```

> Note: you may need to manually remove the `service.beta.openshift.io/serving-cert-secret-name: vault-server-tls` annotation from the Service `vault-internal` and force the recreation of the service serving certificate since the annotation gets applied to both `vault` and `vault-internal` Services by the helm chart. The implementation expects the vault.vault.svc certificate. See [server-service.yaml](https://github.com/hashicorp/vault-helm/blob/main/templates/server-service.yaml) and [server-headless-service.yaml](https://github.com/hashicorp/vault-helm/blob/main/templates/server-headless-service.yaml).

#### Configure an Kubernetes Authentication mount point

All the configuration made by the operator need to authenticate via a Kubernetes Authentication. So you need a root Kubernetes Authentication mount point and role. The you can create more roles via the operator.
If you don't have a root mount point and role, you can create them as follows:

```sh
oc new-project vault-admin
export cluster_base_domain=$(oc get dns cluster -o jsonpath='{.spec.baseDomain}')
export VAULT_ADDR=https://vault-vault.apps.${cluster_base_domain}
export VAULT_TOKEN=$(oc get secret vault-init -n vault -o jsonpath='{.data.root_token}' | base64 -d )
# this policy is intentionally broad to allow to test anything in Vault. In a real life scenario this policy would be scoped down.
vault policy write -tls-skip-verify vault-admin  ./config/local-development/vault-admin-policy.hcl
vault auth enable -tls-skip-verify kubernetes
vault write -tls-skip-verify auth/kubernetes/config kubernetes_host=https://kubernetes.default.svc:443
vault write -tls-skip-verify auth/kubernetes/role/policy-admin bound_service_account_names=default bound_service_account_namespaces=vault-admin policies=vault-admin ttl=10s
# noticed how we created a 10s TTL for the tokens created by this authentication engine
```

verify that kube authentication works:

```sh
export token=$(oc create token default -n vault-admin) #requires oc client 4.11.x
vault write -tls-skip-verify auth/kubernetes/login role=policy-admin jwt=${token}
```

#### Run the operator

> Note: this operator build process is tested with [podman](https://podman.io/), but some of the build files (Makefile specifically) use docker because they are generated automatically by operator-sdk. It is recommended [remap the docker command to the podman command](https://developers.redhat.com/blog/2020/11/19/transitioning-from-docker-to-podman).

```sh
export repo=raffaelespazzoli #change the organization name to your own and be sure to make the repo public
docker login quay.io/$repo
oc new-project vault-config-operator
oc project vault-config-operator
tilt up
```

### Test Manually

Policy

```sh
envsubst < ./test/database-engine-admin-policy.yaml | oc apply -f - -n vault-admin
```

Vault Role

```sh
oc new-project test-vault-config-operator
oc label namespace test-vault-config-operator database-engine-admin=true
oc apply -f ./test/database-engine-admin-role.yaml -n vault-admin
```

Secret Engine Mount

```sh
oc apply -f ./test/database-secret-engine.yaml -n test-vault-config-operator
```

Database secret engine connection. This will deploy a postgresql database to connect to

```sh
oc create secret generic postgresql-admin-password --from-literal=postgres-password=changeit -n test-vault-config-operator

helm repo add bitnami https://charts.bitnami.com/bitnami

helm upgrade helm upgrade my-postgresql-database bitnami/postgresql -i --create-namespace -n test-vault-config-operator -f ./docs/examples/postgresql/postgresql-values.yaml  --set primary.podSecurityContext.fsGroup=null,primary.podSecurityContext.seccompProfile.type=RuntimeDefault,primary.containerSecurityContext.runAsUser=null,primary.containerSecurityContext.allowPrivilegeEscalation=false,primary.containerSecurityContext.runAsNonRoot=true,primary.containerSecurityContext.seccompProfile.type=RuntimeDefault,volumePermissions.enabled=false,shmVolume.enabled=false #For OpenShift 4.11 and higher, let set OpenShift the runAsUser and fsGroup automatically. Configure the pod and container security context to restrictive defaults and disable the volume permissions setup. See https://github.com/bitnami/charts/tree/main/bitnami/postgresql

oc adm policy add-scc-to-user anyuid -z default -n test-vault-config-operator
oc apply -f ./test/database-engine-config.yaml -n test-vault-config-operator
```

Database Secret engine role

```sh
oc apply -f ./test/database-engine-read-only-role.yaml -n test-vault-config-operator
```

Database Secret engine static role

```sh
export POSTGRES_PASSWORD=$(kubectl get secret --namespace test-vault-config-operator postgresql-admin-password -o jsonpath="{.data.postgres-password}" | base64 -d)
oc rsh -c postgresql -n test-vault-config-operator my-postgresql-database-0
/opt/bitnami/scripts/postgresql/entrypoint.sh /bin/bash
psql --host 127.0.0.1 -U postgres -d postgres -p 5432
type $POSTGRES_PASSWORD here
CREATE ROLE helloworld;
exit
exit
exit
oc apply -f ./test/database-engine-read-only-static-role.yaml -n test-vault-config-operator
```

Database root password rotation. Note we are going to overwrite the previous definition

```sh
oc apply -f ./test/database-engine-config-password-rotation.yaml -n test-vault-config-operator
export POSTGRES_PASSWORD=$(kubectl get secret --namespace test-vault-config-operator postgresql-admin-password -o jsonpath="{.data.postgres-password}" | base64 -d)
oc rsh -c postgresql -n test-vault-config-operator my-postgresql-database-0
/opt/bitnami/scripts/postgresql/entrypoint.sh /bin/bash
psql --host 127.0.0.1 -U postgres -d postgres -p 5432
type $POSTGRES_PASSWORD here

this should fail now
exit
exit
exit

```

RandomSecret

```sh
oc apply -f ./test/password-policy.yaml -n vault-admin
envsubst < ./test/kv-engine-admin-policy.yaml | oc apply -f - -n vault-admin
envsubst < ./test/secret-writer-policy.yaml | oc apply -f - -n vault-admin
oc apply -f ./test/kv-engine-admin-role.yaml -n vault-admin
oc apply -f ./test/secret-writer-role.yaml -n vault-admin
oc apply -f ./test/kv-secret-engine.yaml -n test-vault-config-operator
oc apply -f ./test/random-secret.yaml -n test-vault-config-operator
```

VaultSecret

> Note: you must run the previous tests

```sh
oc apply -f ./test/vaultsecret/kubernetesauthenginerole-secret-reader.yaml -n vault-admin
envsubst < ./test/vaultsecret/policy-secret-reader.yaml | oc apply -f - -n vault-admin
oc apply -f ./test/vaultsecret/randomsecret-another-password.yaml -n test-vault-config-operator
oc apply -f ./test/vaultsecret/vaultsecret-randomsecret.yaml -n test-vault-config-operator
oc apply -f ./test/vaultsecret/vaultsecret-dynamicsecret.yaml -n test-vault-config-operator
# test a pullsecret... Create the secret in test-vault-config-operator/kv/pullsecret using the Vault UI first
oc apply -f ./test/vaultsecret/vaultsecret-pullsecret.yaml -n test-vault-config-operator
```

VaultSecret & RandomSecret using KV Secret Engine V2

```sh
#Random Secret using v2 steps
oc apply -f ./test/randomsecret/v2/00-passwordpolicy-simple-password-policy-v2.yaml -n vault-admin
envsubst < ./test/randomsecret/v2/01-policy-kv-engine-admin-v2.yaml | oc apply -f - -n vault-admin
envsubst < ./test/randomsecret/v2/04-policy-secret-writer-v2.yaml | oc apply -f - -n vault-admin
envsubst < ./test/vaultsecret/v2/00-policy-secret-reader-v2.yaml | oc apply -f - -n vault-admin
oc apply -f ./test/randomsecret/v2/02-kubernetesauthenginerole-kv-engine-admin-v2.yaml -n vault-admin
oc apply -f ./test/randomsecret/v2/05-kubernetesauthenginerole-secret-writer-v2.yaml -n vault-admin
oc apply -f ./test/vaultsecret/v2/00-kubernetesauthenginerole-secret-reader-v2.yaml -n vault-admin
oc apply -f test/randomsecret/v2/03-secretenginemount-kv-v2.yaml -n test-vault-config-operator
oc apply -f ./test/randomsecret/v2/06-randomsecret-randomsecret-password-v2.yaml -n test-vault-config-operator
oc apply -f ./test/randomsecret/v2/07-randomsecret-randomsecret-another-password-v2.yaml -n test-vault-config-operator

#VaultSecret reading RandomSecret v2 steps
oc apply -f ./test/vaultsecret/v2/07-vaultsecret-randomsecret-v2.yaml -n test-vault-config-operator
```

Kube auth engine mount and config and role

```sh
oc apply -f ./test/kube-auth-engine-mount.yaml -n vault-admin
oc apply -f ./test/kube-auth-engine-config.yaml -n vault-admin
oc apply -f ./test/kube-auth-engine-role.yaml -n vault-admin
```

Kube auth engine use vault pod OS ca bundle

```sh
oc apply -f ./test/kube-auth-engine-mount.yaml -n vault-admin
oc apply -f ./test/kube-auth-engine-config-vault-pod-ca.yaml -n vault-admin
```

Github secret engine

create a github application following the instructions [here](https://github.com/martinbaillie/vault-plugin-secrets-github#setup-github).
save the ssh key in a file called: ./test/vault-secret-engine.private-key.pem and the application id

```sh
export application_id=163698 #replace with your own
export org_name=raf-backstage-demo
export ssh_key=$(cat ./test/vault-secret-engine.private-key.pem | base64 -w 0)
envsubst < ./test/github-secret-engine-config-secret-template.yaml | oc apply -f - -n vault-admin
oc apply -f ./test/github-secret-engine-mount.yaml -n vault-admin
envsubst < ./test/github-secret-engine-config.yaml | oc apply -f - -n vault-admin
#vault read -tls-skip-verify github/raf-backstage-demo/token
vault write -tls-skip-verify github/raf-backstage-demo/token org_name=${org_name}
envsubst < ./test/github-secret-engine-role.yaml | oc apply -f - -n vault-admin
vault read -tls-skip-verify github/raf-backstage-demo/token/one-repo-only
```

Test groups and group aliases

note we just want to very that the group is created in vault, we are not actually setting up a complete authentication workflow. Refer to the jwtoidcauthengine for that.

```sh
oc apply -f ./test/groups/group.yaml -n vault-admin
oc apply -f ./test/groups/groupalias.yaml -n vault-admin
```

Test Identity OIDC Provider resources

The resources should be applied in order: assignment, scope, client, then provider.

```sh
oc apply -f ./test/identityoidc/identityoidcassignment.yaml -n vault-admin
oc apply -f ./test/identityoidc/identityoidcscope.yaml -n vault-admin
oc apply -f ./test/identityoidc/identityoidcclient.yaml -n vault-admin
oc apply -f ./test/identityoidc/identityoidcprovider.yaml -n vault-admin
```

Test Identity Token resources

The resources should be applied in order: config, key, then role.

```sh
oc apply -f ./test/identitytoken/identitytokenconfig.yaml -n vault-admin
oc apply -f ./test/identitytoken/identitytokenkey.yaml -n vault-admin
oc apply -f ./test/identitytoken/identitytokenrole.yaml -n vault-admin
```

### Test helm chart locally

#### Run the automated helmchart test

```sh
make helmchart-test
```

Since this will run a kind instance, you may then test creating CRs manually...

```sh
export VAULT_TOKEN=$(kubectl get secret vault-init -n vault -o jsonpath='{.data.root_token}' | base64 -d)
export VAULT_ADDR="http://localhost"
kubectl create namespace vault-admin
kubectl create namespace test-vault-config-operator
```

Next, run through the [Test Manually](#test-manually) steps.

#### Manually test the helmchart

Define an image and tag. For example...

```sh
export imageRepository="quay.io/redhat-cop/vault-config-operator"
export imageTag="$(git -c 'versionsort.suffix=-' ls-remote --exit-code --refs --sort='version:refname' --tags https://github.com/redhat-cop/vault-config-operator.git '*.*.*' | tail --lines=1 | cut --delimiter='/' --fields=3)"
```

Deploy chart using service serving certificates...

```sh
make helmchart IMG=${imageRepository} VERSION=${imageTag}
oc new-project vault-config-operator-local
oc apply -f test/helm/configmap-ocp-service-ca.yaml -n vault-config-operator-local
helm upgrade -i vault-config-operator-local charts/vault-config-operator -n vault-config-operator-local --create-namespace -f test/helm/values.yaml
```

Deploy chart using cert manager certificates...

```sh
make helmchart IMG=${imageRepository} VERSION=${imageTag}
oc new-project vault-config-operator-local
oc apply -f test/helm/configmap-ocp-service-ca.yaml -n vault-config-operator-local
helm upgrade -i vault-config-operator-local charts/vault-config-operator -n vault-config-operator-local --create-namespace -f test/helm/values.yaml --set enableCertManager=true
```

Delete...

```sh
helm delete vault-config-operator-local -n vault-config-operator-local
kubectl delete -f charts/vault-config-operator/crds/crds.yaml
```

## Building/Pushing the operator image

```sh
export repo=raffaelespazzoli #replace with yours
docker login quay.io/$repo
make docker-build IMG=quay.io/$repo/vault-config-operator:latest
make docker-push IMG=quay.io/$repo/vault-config-operator:latest
```

## Deploy to OLM via bundle

```sh
make manifests
make bundle IMG=quay.io/$repo/vault-config-operator:latest
operator-sdk bundle validate ./bundle --select-optional suite=operatorframework --optional-values=k8s-version=1.25
make bundle-build BUNDLE_IMG=quay.io/$repo/vault-config-operator-bundle:latest
docker push quay.io/$repo/vault-config-operator-bundle:latest
operator-sdk bundle validate quay.io/$repo/vault-config-operator-bundle:latest --select-optional suite=operatorframework --optional-values=k8s-version=1.25
oc new-project vault-config-operator
oc label namespace vault-config-operator openshift.io/cluster-monitoring="true"
operator-sdk cleanup vault-config-operator -n vault-config-operator
operator-sdk run bundle --install-mode AllNamespaces -n vault-config-operator quay.io/$repo/vault-config-operator-bundle:latest
```

Configure Subscription to use local vault for testing...

```sh
oc apply -f test/olm/configmap-ocp-service-ca.yaml -n vault-config-operator
oc apply -f test/olm/subscription-vault-config-operator-v0-0-1-sub.yaml -n vault-config-operator
```

## Integration Test

> Note the envtest seems to only work with kind when using docker instead of podman

```sh
make integration
```

## Releasing

```sh
git tag -a "<tagname>" -m "<commit message>"
git push upstream <tagname>
```

If you need to remove a release:

```sh
git tag -d <tagname>
git push upstream --delete <tagname>
```

If you need to "move" a release to the current main

```sh
git tag -f <tagname>
git push upstream -f <tagname>
```

### Cleaning up

```sh
operator-sdk cleanup vault-config-operator -n vault-config-operator
```
