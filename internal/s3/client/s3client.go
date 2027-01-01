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

package s3client

import (
	"github.com/minio/madmin-go/v4"
)

type S3Config struct {
	S3Provider            string
	S3Url                 string
	Region                string
	AccessKey             string
	SecretKey             string
	CaCertificatesBase64  []string
	AllowedNamespaces     []string
	BucketDeletionEnabled bool
	S3UserDeletionEnabled bool
	PathDeletionEnabled   bool
	PolicyDeletionEnabled bool
	Secure                bool
	Endpoint              string
	Port                  string
	Scheme                string
	PathStyle             bool
}

// LifecycleRule is a provider-agnostic bucket lifecycle rule. Zero values mean "not set".
type LifecycleRule struct {
	ID                              string
	Enabled                         bool
	Prefix                          string
	ExpirationDays                  int
	ExpiredObjectDeleteMarker       bool
	NoncurrentVersionExpirationDays int
	NewerNoncurrentVersions         int
	// HasUnsupportedSettings is true when the rule read from the S3 server holds settings
	// that cannot be expressed by this struct (tags, transitions, dates, object sizes,
	// incomplete multipart upload expiration...)
	HasUnsupportedSettings bool
}

// ObjectLock is the object lock configuration of a bucket
type ObjectLock struct {
	Enabled bool
	// Mode of the default retention: "GOVERNANCE", "COMPLIANCE", or "" if there is no default retention
	Mode string
	// Days of the default retention, 0 if there is none or if it is expressed in years
	Days int
}

type S3Client interface {
	BucketExists(name string) (bool, error)
	// CreateBucket creates a bucket, with object lock (and therefore versioning) enabled if asked to
	CreateBucket(name string, objectLock bool) error
	DeleteBucket(name string) error
	CreatePath(bucketname string, path string) error
	PathExists(bucketname string, path string) (bool, error)
	DeletePath(bucketname string, path string) error
	GetQuota(name string) (int64, error)
	SetQuota(name string, quota int64) error
	// GetBucketVersioning returns the bucket versioning status: "Enabled", "Suspended", or "" if never enabled
	GetBucketVersioning(name string) (string, error)
	// SetBucketVersioning sets the bucket versioning status to "Enabled" or "Suspended"
	SetBucketVersioning(name string, status string) error
	// GetBucketLifecycle returns the lifecycle rules of the bucket, or nil if it has no lifecycle configuration
	GetBucketLifecycle(name string) ([]LifecycleRule, error)
	// SetBucketLifecycle replaces the lifecycle configuration of the bucket. An empty rule list removes it
	SetBucketLifecycle(name string, rules []LifecycleRule) error
	// GetBucketObjectLock returns the object lock configuration of the bucket
	GetBucketObjectLock(name string) (ObjectLock, error)
	// SetBucketObjectLock enables object lock on the bucket and replaces its default retention.
	// An empty mode means no default retention
	SetBucketObjectLock(name string, mode string, days int) error
	// see comment in [minioS3Client.go] regarding the absence of a PolicyExists method
	// PolicyExists(name string) (bool, error)
	PolicyExist(name string) (bool, error)
	DeletePolicy(name string) error
	GetPolicyInfo(name string) (*madmin.PolicyInfo, error)
	CreateOrUpdatePolicy(name string, content string) error
	UserExist(name string) (bool, error)
	CheckUserCredentialsValid(name string, accessKey string, secretKey string) (bool, error)
	AddServiceAccountForUser(name string, accessKey string, secretKey string) error
	CreateUser(accessKey string, secretKey string) error
	DeleteUser(accessKey string) error
	GetUserPolicies(name string) ([]string, error)
	AddPoliciesToUser(accessKey string, policies []string) error
	RemovePoliciesFromUser(accessKey string, policies []string) error
	GetConfig() *S3Config
	ListBuckets() ([]string, error)
}
