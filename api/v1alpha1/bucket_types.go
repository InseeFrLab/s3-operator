/*
Copyright 2023.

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
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// BucketSpec defines the desired state of Bucket
// +kubebuilder:validation:XValidation:rule="!has(self.objectLock) || !has(self.versioning) || self.versioning != 'Suspended'",message="versioning cannot be suspended on a bucket with object lock"
type BucketSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Name of the bucket
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Paths (folders) to create inside the bucket
	// +kubebuilder:validation:Optional
	Paths []string `json:"paths,omitempty"`

	// s3InstanceRef where create the bucket
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?(/[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?)?$`
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=127
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="s3InstanceRef is immutable"
	// +kubebuilder:default=s3-operator/default
	S3InstanceRef string `json:"s3InstanceRef"`

	// Quota to apply to the bucket
	// +kubebuilder:validation:Required
	Quota Quota `json:"quota"`

	// Versioning state of the bucket. When unset, the operator does not manage versioning.
	// Once enabled, versioning can only be suspended, never fully disabled (S3 semantics).
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=Enabled;Suspended
	Versioning BucketVersioning `json:"versioning,omitempty"`

	// Lifecycle configuration of the bucket. When unset, the operator does not manage the lifecycle configuration.
	// When set, the operator owns the whole configuration: rules added outside of the CR are removed,
	// and an empty rule list removes the lifecycle configuration from the bucket.
	// +kubebuilder:validation:Optional
	Lifecycle *BucketLifecycle `json:"lifecycle,omitempty"`

	// Object lock of the bucket. When unset, the operator does not manage object lock.
	// When set, the bucket is created with object lock, which also enables versioning. Whether object lock can be
	// enabled on an existing bucket depends on the S3 server. Once enabled, it can never be disabled (S3 semantics).
	// +kubebuilder:validation:Optional
	ObjectLock *BucketObjectLock `json:"objectLock,omitempty"`
}

// BucketVersioning is the versioning state of a bucket, as defined by the S3 API
// See https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
type BucketVersioning string

const (
	BucketVersioningEnabled   BucketVersioning = "Enabled"
	BucketVersioningSuspended BucketVersioning = "Suspended"
)

// BucketLifecycle is the lifecycle configuration of a bucket, as defined by the S3 API
// See https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
type BucketLifecycle struct {
	// Lifecycle rules of the bucket. An empty list removes the lifecycle configuration from the bucket.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=1000
	// +listType=map
	// +listMapKey=id
	Rules []BucketLifecycleRule `json:"rules,omitempty"`
}

// BucketLifecycleRule is a lifecycle rule, applied to the objects of the bucket matching its prefix.
// Aborting incomplete multipart uploads is not part of the rule: MinIO does not support it in lifecycle
// configurations, and cleans up stale uploads on its own (see the "api stale_uploads_expiry" setting).
// +kubebuilder:validation:XValidation:rule="has(self.expirationDays) || has(self.noncurrentVersionExpirationDays) || (has(self.expiredObjectDeleteMarker) && self.expiredObjectDeleteMarker)",message="a lifecycle rule needs at least one action"
// +kubebuilder:validation:XValidation:rule="!(has(self.expirationDays) && has(self.expiredObjectDeleteMarker) && self.expiredObjectDeleteMarker)",message="expirationDays and expiredObjectDeleteMarker cannot be combined in the same rule"
// +kubebuilder:validation:XValidation:rule="!has(self.newerNoncurrentVersions) || has(self.noncurrentVersionExpirationDays)",message="newerNoncurrentVersions requires noncurrentVersionExpirationDays"
type BucketLifecycleRule struct {
	// Unique identifier of the rule
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	ID string `json:"id"`

	// Whether the rule is applied
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=Enabled;Disabled
	// +kubebuilder:default=Enabled
	Status BucketLifecycleRuleStatus `json:"status,omitempty"`

	// Prefix of the objects the rule applies to. When empty, the rule applies to every object of the bucket
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxLength=1024
	Prefix string `json:"prefix,omitempty"`

	// Number of days after creation before the current version of an object expires.
	// On a versioned bucket, expiring the current version adds a delete marker.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	ExpirationDays *int32 `json:"expirationDays,omitempty"`

	// Remove the delete markers left without any noncurrent version (versioned buckets)
	// +kubebuilder:validation:Optional
	ExpiredObjectDeleteMarker bool `json:"expiredObjectDeleteMarker,omitempty"`

	// Number of days after an object version becomes noncurrent before it is deleted (versioned buckets)
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	NoncurrentVersionExpirationDays *int32 `json:"noncurrentVersionExpirationDays,omitempty"`

	// Number of most recent noncurrent versions to keep regardless of noncurrentVersionExpirationDays
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	NewerNoncurrentVersions *int32 `json:"newerNoncurrentVersions,omitempty"`
}

// BucketLifecycleRuleStatus is the status of a lifecycle rule, as defined by the S3 API
type BucketLifecycleRuleStatus string

const (
	BucketLifecycleRuleEnabled  BucketLifecycleRuleStatus = "Enabled"
	BucketLifecycleRuleDisabled BucketLifecycleRuleStatus = "Disabled"
)

// BucketObjectLock is the object lock configuration of a bucket, as defined by the S3 API
// See https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
type BucketObjectLock struct {
	// Retention applied to every new object version which does not come with its own.
	// Changes do not affect the object versions already stored.
	// When unset, the operator does not manage the default retention.
	// +kubebuilder:validation:Optional
	DefaultRetention *BucketDefaultRetention `json:"defaultRetention,omitempty"`
}

// BucketDefaultRetention is the default retention of a bucket with object lock
type BucketDefaultRetention struct {
	// GOVERNANCE can be bypassed with a dedicated permission, COMPLIANCE cannot be bypassed by anyone
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=GOVERNANCE;COMPLIANCE
	Mode BucketRetentionMode `json:"mode"`

	// Number of days an object version is protected after its creation
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=36500
	Days int32 `json:"days"`
}

// BucketRetentionMode is the mode of a retention, as defined by the S3 API
type BucketRetentionMode string

const (
	BucketRetentionGovernance BucketRetentionMode = "GOVERNANCE"
	BucketRetentionCompliance BucketRetentionMode = "COMPLIANCE"
)

// BucketStatus defines the observed state of Bucket
type BucketStatus struct {
	// Status management using Conditions.
	// See also : https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Bucket is the Schema for the buckets API
type Bucket struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BucketSpec   `json:"spec,omitempty"`
	Status BucketStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// BucketList contains a list of Bucket
type BucketList struct {
	metav1.TypeMeta `         json:",inline"`
	metav1.ListMeta `         json:"metadata,omitempty"`
	Items           []Bucket `json:"items"`
}

type Quota struct {
	// Default quota to apply, mandatory
	// +kubebuilder:validation:Required
	Default resource.Quantity `json:"default"`

	// Optional override quota, to be used by cluster admin.
	// +kubebuilder:validation:Optional
	Override resource.Quantity `json:"override,omitempty"`
}

func init() {
	SchemeBuilder.Register(&Bucket{}, &BucketList{})
}
