/*
Copyright 2026 Polaris Kubernetes Operator contributors.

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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:validation:XValidation:rule="(self.type == 'EXTERNAL') == has(self.externalCatalog)",message="externalCatalog must be set only for EXTERNAL catalogs"
type PolarisCatalogSpec struct {
	// connectionRef names a PolarisConnection in the same namespace.
	// +kubebuilder:validation:Required
	ConnectionRef string `json:"connectionRef"`

	// catalogName is the name used by Polaris; it need not match the Kubernetes name.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	// +kubebuilder:validation:Required
	CatalogName string `json:"catalogName"`

	// type selects an internal or external Polaris catalog.
	// +kubebuilder:validation:Enum=INTERNAL;EXTERNAL
	// +kubebuilder:default=INTERNAL
	// +optional
	Type string `json:"type,omitempty"`

	// externalCatalog configures an external catalog connection. Secret authentication values are read from a Secret.
	// +optional
	ExternalCatalog *PolarisExternalCatalogConfig `json:"externalCatalog,omitempty"`
	// deletionPolicy controls whether Polaris deletes the remote catalog when this resource is deleted.
	// +kubebuilder:validation:Enum=Orphan;Delete
	// +kubebuilder:default=Delete
	// +optional
	DeletionPolicy PolarisDeletionPolicy `json:"deletionPolicy,omitempty"`

	// properties are Polaris catalog properties. Do not put credentials here.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="'default-base-location' in self",message="properties must include default-base-location"
	Properties map[string]string `json:"properties"`

	// storageConfigInfo describes the Polaris catalog storage backend.
	// Provider credentials must be managed by Polaris, not stored here.
	// +kubebuilder:validation:Required
	StorageConfigInfo PolarisStorageConfigInfo `json:"storageConfigInfo"`
}

// PolarisExternalCatalogConfig describes a remote catalog service.
// +kubebuilder:validation:XValidation:rule="(has(self.connectionType) && self.connectionType == 'BIGQUERY') || (has(self.uri) && size(self.uri) > 0)",message="uri is required for ICEBERG_REST, HADOOP, and HIVE connections"
// +kubebuilder:validation:XValidation:rule="!has(self.connectionType) || self.connectionType != 'BIGQUERY' || (has(self.properties) && 'gcp.bigquery.project-id' in self.properties && 'warehouse' in self.properties)",message="BIGQUERY connections require gcp.bigquery.project-id and warehouse properties"
// +kubebuilder:validation:XValidation:rule="!has(self.connectionType) || self.connectionType == 'ICEBERG_REST' || self.authentication.type == 'IMPLICIT'",message="HADOOP, HIVE, and BIGQUERY connections require IMPLICIT authentication"
type PolarisExternalCatalogConfig struct {
	// connectionType selects the remote catalog protocol.
	// +kubebuilder:validation:Enum=ICEBERG_REST;HADOOP;HIVE;BIGQUERY
	// +kubebuilder:default=ICEBERG_REST
	// +optional
	ConnectionType string `json:"connectionType,omitempty"`

	// uri is the remote catalog URI; Hadoop requires a valid placeholder but ignores it.
	// +kubebuilder:validation:Format=uri
	// +optional
	URI string `json:"uri,omitempty"`

	// remoteCatalogName selects a logical catalog served by an Iceberg REST endpoint.
	// +optional
	RemoteCatalogName string `json:"remoteCatalogName,omitempty"`

	// warehouse is the warehouse path for Hadoop or Hive connections.
	// +optional
	Warehouse string `json:"warehouse,omitempty"`

	// properties contains non-secret remote connection properties.
	// +optional
	Properties map[string]string `json:"properties,omitempty"`

	// authentication configures the external catalog authentication method.
	// +kubebuilder:validation:Required
	Authentication PolarisExternalCatalogAuthentication `json:"authentication"`
}

// PolarisExternalCatalogAuthentication selects an authentication method.
// +kubebuilder:validation:XValidation:rule="(self.type == 'OAUTH') == has(self.clientCredentials)",message="OAUTH requires clientCredentials"
// +kubebuilder:validation:XValidation:rule="(self.type == 'BEARER') == has(self.bearerTokenSecretRef)",message="BEARER requires bearerTokenSecretRef"
// +kubebuilder:validation:XValidation:rule="(self.type == 'SIGV4') == has(self.sigV4)",message="SIGV4 requires sigV4 parameters"
// +kubebuilder:validation:XValidation:rule="!has(self.bearerTokenSecretRef) || size(self.bearerTokenSecretRef.name) > 0",message="bearerTokenSecretRef.name is required"
type PolarisExternalCatalogAuthentication struct {
	// type selects OAuth, bearer, AWS SigV4, implicit, or GCP authentication.
	// +kubebuilder:validation:Enum=OAUTH;BEARER;SIGV4;IMPLICIT;GCP
	// +kubebuilder:validation:Required
	Type string `json:"type"`

	// clientCredentials references a Secret containing OAuth credentials.
	// +optional
	ClientCredentials *PolarisExternalCatalogClientCredentials `json:"clientCredentials,omitempty"`

	// bearerTokenSecretRef references a Secret key containing a bearer token.
	// +optional
	BearerTokenSecretRef *corev1.SecretKeySelector `json:"bearerTokenSecretRef,omitempty"`

	// sigV4 contains AWS Signature Version 4 parameters.
	// +optional
	SigV4 *PolarisExternalCatalogSigV4 `json:"sigV4,omitempty"`
}

// PolarisExternalCatalogSigV4 contains non-secret AWS Signature Version 4 parameters.
type PolarisExternalCatalogSigV4 struct {
	// roleArn is the AWS IAM role assumed by Polaris when it signs requests.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	RoleARN string `json:"roleArn"`

	// signingRegion is the AWS region used to sign requests.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:Required
	SigningRegion string `json:"signingRegion"`

	// roleSessionName is the session name used for the assumed role.
	// +optional
	RoleSessionName string `json:"roleSessionName,omitempty"`

	// externalID is the optional AWS trust-policy external ID.
	// +optional
	ExternalID string `json:"externalId,omitempty"`

	// signingName overrides the SigV4 service name.
	// +optional
	SigningName string `json:"signingName,omitempty"`

	// sessionPolicy is an optional JSON IAM session policy.
	// +optional
	SessionPolicy string `json:"sessionPolicy,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="size(self.secretRef.name) > 0",message="secretRef.name is required"
// PolarisExternalCatalogClientCredentials references a Secret containing OAuth credentials.
type PolarisExternalCatalogClientCredentials struct {
	// secretRef references the Secret containing the client ID and secret.
	// +kubebuilder:validation:Required
	SecretRef corev1.LocalObjectReference `json:"secretRef"`

	// tokenURL is the OAuth token endpoint.
	// +kubebuilder:validation:Format=uri
	// +kubebuilder:validation:Required
	TokenURL string `json:"tokenURL"`

	// clientIDKey selects the client ID key in the Secret.
	// +kubebuilder:default=client-id
	// +optional
	ClientIDKey string `json:"clientIDKey,omitempty"`

	// clientSecretKey selects the client secret key in the Secret.
	// +kubebuilder:default=client-secret
	// +optional
	ClientSecretKey string `json:"clientSecretKey,omitempty"`

	// scopes are OAuth scopes sent as a space-delimited value.
	// +optional
	Scopes []string `json:"scopes,omitempty"`
}

// PolarisStorageConfigInfo contains provider-specific catalog storage settings.
type PolarisStorageConfigInfo struct {
	// storageType is the backing storage provider.
	// +kubebuilder:validation:Enum=S3;GCS;AZURE;FILE
	StorageType string `json:"storageType"`

	// allowedLocations restricts the locations usable by the catalog.
	// +optional
	AllowedLocations []string `json:"allowedLocations,omitempty"`

	// storageName references a server-side storage configuration.
	// +optional
	StorageName string `json:"storageName,omitempty"`

	// endpoint is the S3 endpoint visible to clients.
	// +kubebuilder:validation:Format=uri
	// +optional
	Endpoint string `json:"endpoint,omitempty"`

	// endpointInternal is the S3 endpoint used by Polaris servers.
	// +kubebuilder:validation:Format=uri
	// +optional
	EndpointInternal string `json:"endpointInternal,omitempty"`

	// stsEndpoint is the endpoint used by Polaris servers for STS requests.
	// +kubebuilder:validation:Format=uri
	// +optional
	STSEndpoint string `json:"stsEndpoint,omitempty"`

	// stsUnavailable disables Polaris storage credential vending through STS.
	// +optional
	STSunavailable *bool `json:"stsUnavailable,omitempty"`

	// kmsUnavailable disables Polaris KMS key policy updates.
	// +optional
	KMSUnavailable *bool `json:"kmsUnavailable,omitempty"`

	// credentialVendingMechanism selects how Polaris vends scoped storage credentials.
	// +optional
	CredentialVendingMechanism string `json:"credentialVendingMechanism,omitempty"`

	// roleArn is the AWS IAM role used to access catalog storage.
	// +optional
	RoleARN string `json:"roleArn,omitempty"`

	// externalId is the optional AWS trust-policy external ID.
	// +optional
	ExternalID string `json:"externalId,omitempty"`

	// userArn is the AWS user ARN used to assume roleArn.
	// +optional
	UserARN string `json:"userArn,omitempty"`

	// encryptionKeys are KMS keys Polaris authorizes for encryption and decryption.
	// +optional
	EncryptionKeys []string `json:"encryptionKeys,omitempty"`

	// decryptionKeys are KMS keys Polaris authorizes for decryption.
	// +optional
	DecryptionKeys []string `json:"decryptionKeys,omitempty"`

	// region is the storage region.
	// +optional
	Region string `json:"region,omitempty"`

	// pathStyleAccess enables path-style S3 requests.
	// +optional
	PathStyleAccess *bool `json:"pathStyleAccess,omitempty"`

	// tenantId is the Azure storage tenant ID.
	// +optional
	TenantID string `json:"tenantId,omitempty"`

	// multiTenantAppName is the Azure client application name.
	// +optional
	MultiTenantAppName string `json:"multiTenantAppName,omitempty"`

	// consentUrl is the URL for the Azure permissions request page.
	// +kubebuilder:validation:Format=uri
	// +optional
	ConsentURL string `json:"consentUrl,omitempty"`

	// hierarchical enables Azure hierarchical-namespace credential scoping.
	// +optional
	Hierarchical *bool `json:"hierarchical,omitempty"`

	// gcsServiceAccount is the Google Cloud Storage service account.
	// +optional
	GCSServiceAccount string `json:"gcsServiceAccount,omitempty"`
}

// PolarisCatalogStatus defines the observed state of PolarisCatalog.
type PolarisCatalogStatus struct {
	// conditions represent the current state of the PolarisCatalog resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// observedGeneration is the generation last reconciled.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// entityVersion is Polaris' optimistic-concurrency version.
	// +optional
	EntityVersion int64 `json:"entityVersion,omitempty"`

	// authenticationSecretResourceVersion tracks the Secret revision used to create an external catalog.
	// Polaris does not support updating external connection authentication through UpdateCatalog.
	// +optional
	AuthenticationSecretResourceVersion string `json:"authenticationSecretResourceVersion,omitempty"`

	// authenticationSecretName identifies the Secret used for external catalog creation.
	// +optional
	AuthenticationSecretName string `json:"authenticationSecretName,omitempty"`

	// authenticationConfigurationHash fingerprints the non-secret external auth configuration.
	// +optional
	AuthenticationConfigurationHash string `json:"authenticationConfigurationHash,omitempty"`

	// lastReconciledTime is the last successful remote reconciliation.
	// +optional
	LastReconciledTime *metav1.Time `json:"lastReconciledTime,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="Catalog",type=string,JSONPath=".spec.catalogName"
type PolarisCatalog struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              PolarisCatalogSpec   `json:"spec"`
	Status            PolarisCatalogStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
type PolarisCatalogList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PolarisCatalog `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &PolarisCatalog{}, &PolarisCatalogList{})
		return nil
	})
}
