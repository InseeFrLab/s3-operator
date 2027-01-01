/*
Copyright 2024 Mathieu Parent <math.parent@gmail.com>.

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

package bucket_controller_test

import (
	"context"
	"testing"

	TestUtils "github.com/InseeFrLab/s3-operator/test/utils"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	s3v1alpha1 "github.com/InseeFrLab/s3-operator/api/v1alpha1"
	bucket_controller "github.com/InseeFrLab/s3-operator/internal/controller/bucket"
	s3client "github.com/InseeFrLab/s3-operator/internal/s3/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleCreate(t *testing.T) {
	// Set up a logger before running tests
	log.SetLogger(zap.New(zap.UseDevMode(true)))

	// Create a fake client with a sample CR
	bucketResource := &s3v1alpha1.Bucket{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "test-bucket",
			Namespace:  "default",
			Generation: 1,
		},
		Spec: s3v1alpha1.BucketSpec{
			Name:          "test-bucket",
			S3InstanceRef: "s3-operator/default",
			Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(10), resource.BinarySI)},
		},
		TypeMeta: metav1.TypeMeta{
			APIVersion: "s3.onyxia.sh/v1alpha1",
			Kind:       "Bucket",
		},
	}

	// Add mock for s3Factory and client
	testUtils := TestUtils.NewTestUtils()
	testUtils.SetupMockedS3FactoryAndClient()
	s3instanceResource, secretResource := testUtils.GenerateBasicS3InstanceAndSecret()
	testUtils.SetupClient([]client.Object{s3instanceResource, secretResource, bucketResource})

	// Create the reconciler
	reconciler := &bucket_controller.BucketReconciler{
		Client:    testUtils.Client,
		Scheme:    testUtils.Client.Scheme(),
		S3factory: testUtils.S3Factory,
	}

	t.Run("no error", func(t *testing.T) {
		// Call Reconcile function
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucketResource.Name, Namespace: bucketResource.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, err)
	})
}

func TestHandleUpdate(t *testing.T) {
	// Set up a logger before running tests
	log.SetLogger(zap.New(zap.UseDevMode(true)))

	// Create a fake client with a sample CR
	bucketResource := &s3v1alpha1.Bucket{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "existing-bucket",
			Namespace:  "default",
			Generation: 1,
			Finalizers: []string{"s3.onyxia.sh/finalizer"},
		},
		Spec: s3v1alpha1.BucketSpec{
			Name:          "existing-bucket",
			Paths:         []string{"example"},
			S3InstanceRef: "s3-operator/default",
			Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(10), resource.BinarySI)},
		},
	}

	// Create a fake client with a sample CR
	bucketInvalidResource := &s3v1alpha1.Bucket{
		ObjectMeta: metav1.ObjectMeta{
			Name:       "existing-invalid-bucket",
			Namespace:  "default",
			Generation: 1,
			Finalizers: []string{"s3.onyxia.sh/finalizer"},
		},
		Spec: s3v1alpha1.BucketSpec{
			Name:          "existing-invalid-bucket",
			Paths:         []string{"example", "non-existing"},
			S3InstanceRef: "s3-operator/default",
			Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(100), resource.BinarySI)},
		},
	}

	// Add mock for s3Factory and client
	testUtils := TestUtils.NewTestUtils()
	testUtils.SetupMockedS3FactoryAndClient()
	s3instanceResource, secretResource := testUtils.GenerateBasicS3InstanceAndSecret()
	testUtils.SetupClient([]client.Object{s3instanceResource, secretResource, bucketResource, bucketInvalidResource})

	// Create the reconciler
	reconciler := &bucket_controller.BucketReconciler{
		Client:    testUtils.Client,
		Scheme:    testUtils.Client.Scheme(),
		S3factory: testUtils.S3Factory,
	}

	t.Run("no error", func(t *testing.T) {
		// Call Reconcile function
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucketResource.Name, Namespace: bucketResource.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, err)
	})

	t.Run("no error", func(t *testing.T) {
		// Call Reconcile function
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucketInvalidResource.Name, Namespace: bucketInvalidResource.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, err)
	})
}

func TestVersioning(t *testing.T) {
	// Set up a logger before running tests
	log.SetLogger(zap.New(zap.UseDevMode(true)))

	newBucket := func(name string, versioning s3v1alpha1.BucketVersioning, finalizers []string) *s3v1alpha1.Bucket {
		return &s3v1alpha1.Bucket{
			ObjectMeta: metav1.ObjectMeta{
				Name:       name,
				Namespace:  "default",
				Generation: 1,
				Finalizers: finalizers,
			},
			Spec: s3v1alpha1.BucketSpec{
				Name:          name,
				S3InstanceRef: "s3-operator/default",
				Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(10), resource.BinarySI)},
				Versioning:    versioning,
			},
		}
	}
	finalizers := []string{"s3.onyxia.sh/finalizer"}
	versionedBucket := newBucket("versioned-bucket", s3v1alpha1.BucketVersioningEnabled, nil)
	inSyncBucket := newBucket("existing-versioned-bucket", s3v1alpha1.BucketVersioningEnabled, finalizers)
	driftedBucket := newBucket("existing-drifted-bucket", s3v1alpha1.BucketVersioningSuspended, finalizers)
	unmanagedBucket := newBucket("existing-bucket", "", finalizers)

	// Add mock for s3Factory and client
	testUtils := TestUtils.NewTestUtils()
	testUtils.SetupMockedS3FactoryAndClient()
	s3instanceResource, secretResource := testUtils.GenerateBasicS3InstanceAndSecret()
	testUtils.SetupClient([]client.Object{
		s3instanceResource, secretResource, versionedBucket, inSyncBucket, driftedBucket, unmanagedBucket,
	})

	// Create the reconciler
	reconciler := &bucket_controller.BucketReconciler{
		Client:    testUtils.Client,
		Scheme:    testUtils.Client.Scheme(),
		S3factory: testUtils.S3Factory,
	}

	reconcileBucket := func(t *testing.T, bucket *s3v1alpha1.Bucket) {
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucket.Name, Namespace: bucket.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, err)
	}

	t.Run("enables versioning on bucket creation", func(t *testing.T) {
		reconcileBucket(t, versionedBucket)
		testUtils.S3Client.AssertCalled(t, "SetBucketVersioning", "versioned-bucket", "Enabled")
	})

	t.Run("leaves versioning untouched when already in the desired state", func(t *testing.T) {
		reconcileBucket(t, inSyncBucket)
		testUtils.S3Client.AssertCalled(t, "GetBucketVersioning", "existing-versioned-bucket")
		testUtils.S3Client.AssertNotCalled(t, "SetBucketVersioning", "existing-versioned-bucket", "Enabled")
	})

	t.Run("corrects versioning drift on existing bucket", func(t *testing.T) {
		reconcileBucket(t, driftedBucket)
		testUtils.S3Client.AssertCalled(t, "SetBucketVersioning", "existing-drifted-bucket", "Suspended")
	})

	t.Run("does not manage versioning when unset", func(t *testing.T) {
		reconcileBucket(t, unmanagedBucket)
		testUtils.S3Client.AssertNotCalled(t, "GetBucketVersioning", "existing-bucket")
	})
}

func TestLifecycle(t *testing.T) {
	// Set up a logger before running tests
	log.SetLogger(zap.New(zap.UseDevMode(true)))

	int32Ptr := func(value int32) *int32 { return &value }
	// CR form of TestUtils.LifecycleTestRules, in another order
	specRules := []s3v1alpha1.BucketLifecycleRule{
		{
			ID:             "tmp",
			Prefix:         "tmp/",
			ExpirationDays: int32Ptr(7),
		},
		{
			ID:                              "noncurrent",
			Status:                          s3v1alpha1.BucketLifecycleRuleEnabled,
			NoncurrentVersionExpirationDays: int32Ptr(30),
			NewerNoncurrentVersions:         int32Ptr(3),
		},
	}
	newBucket := func(name string, lifecycle *s3v1alpha1.BucketLifecycle, finalizers []string) *s3v1alpha1.Bucket {
		return &s3v1alpha1.Bucket{
			ObjectMeta: metav1.ObjectMeta{
				Name:       name,
				Namespace:  "default",
				Generation: 1,
				Finalizers: finalizers,
			},
			Spec: s3v1alpha1.BucketSpec{
				Name:          name,
				S3InstanceRef: "s3-operator/default",
				Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(10), resource.BinarySI)},
				Lifecycle:     lifecycle,
			},
		}
	}
	finalizers := []string{"s3.onyxia.sh/finalizer"}
	newLifecycleBucket := newBucket("lifecycle-bucket", &s3v1alpha1.BucketLifecycle{Rules: specRules}, nil)
	inSyncBucket := newBucket("existing-lifecycle-bucket", &s3v1alpha1.BucketLifecycle{Rules: specRules}, finalizers)
	driftedBucket := newBucket(
		"existing-lifecycle-drifted-bucket", &s3v1alpha1.BucketLifecycle{Rules: specRules}, finalizers,
	)
	clearedBucket := newBucket("existing-lifecycle-cleared-bucket", &s3v1alpha1.BucketLifecycle{}, finalizers)
	unmanagedBucket := newBucket("existing-bucket", nil, finalizers)

	// Add mock for s3Factory and client
	testUtils := TestUtils.NewTestUtils()
	testUtils.SetupMockedS3FactoryAndClient()
	s3instanceResource, secretResource := testUtils.GenerateBasicS3InstanceAndSecret()
	testUtils.SetupClient([]client.Object{
		s3instanceResource, secretResource,
		newLifecycleBucket, inSyncBucket, driftedBucket, clearedBucket, unmanagedBucket,
	})

	// Create the reconciler
	reconciler := &bucket_controller.BucketReconciler{
		Client:    testUtils.Client,
		Scheme:    testUtils.Client.Scheme(),
		S3factory: testUtils.S3Factory,
	}

	reconcileBucket := func(t *testing.T, bucket *s3v1alpha1.Bucket) {
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucket.Name, Namespace: bucket.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, err)
	}

	t.Run("sets lifecycle rules on bucket creation", func(t *testing.T) {
		reconcileBucket(t, newLifecycleBucket)
		testUtils.S3Client.AssertCalled(t, "SetBucketLifecycle", "lifecycle-bucket", TestUtils.LifecycleTestRules)
	})

	t.Run("leaves lifecycle untouched when already in the desired state", func(t *testing.T) {
		reconcileBucket(t, inSyncBucket)
		testUtils.S3Client.AssertCalled(t, "GetBucketLifecycle", "existing-lifecycle-bucket")
		testUtils.S3Client.AssertNotCalled(t, "SetBucketLifecycle", "existing-lifecycle-bucket", mock.Anything)
	})

	t.Run("rewrites lifecycle holding settings the CR cannot express", func(t *testing.T) {
		reconcileBucket(t, driftedBucket)
		testUtils.S3Client.AssertCalled(
			t, "SetBucketLifecycle", "existing-lifecycle-drifted-bucket", TestUtils.LifecycleTestRules,
		)
	})

	t.Run("removes lifecycle configuration when the rule list is empty", func(t *testing.T) {
		reconcileBucket(t, clearedBucket)
		testUtils.S3Client.AssertCalled(
			t, "SetBucketLifecycle", "existing-lifecycle-cleared-bucket", []s3client.LifecycleRule{},
		)
	})

	t.Run("does not manage lifecycle when unset", func(t *testing.T) {
		reconcileBucket(t, unmanagedBucket)
		testUtils.S3Client.AssertNotCalled(t, "GetBucketLifecycle", "existing-bucket")
	})
}

func TestObjectLock(t *testing.T) {
	// Set up a logger before running tests
	log.SetLogger(zap.New(zap.UseDevMode(true)))

	// Reconcile a bucket with the given object lock, and return the calls received by the S3 client
	reconcileBucket := func(
		t *testing.T, name string, objectLock *s3v1alpha1.BucketObjectLock,
	) (*TestUtils.TestUtils, *s3v1alpha1.Bucket, error) {
		bucket := &s3v1alpha1.Bucket{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default", Generation: 1},
			Spec: s3v1alpha1.BucketSpec{
				Name:          name,
				S3InstanceRef: "s3-operator/default",
				Quota:         s3v1alpha1.Quota{Default: *resource.NewQuantity(int64(10), resource.BinarySI)},
				ObjectLock:    objectLock,
			},
		}

		// Add mock for s3Factory and client
		testUtils := TestUtils.NewTestUtils()
		testUtils.SetupMockedS3FactoryAndClient()
		s3instanceResource, secretResource := testUtils.GenerateBasicS3InstanceAndSecret()
		testUtils.SetupClient([]client.Object{s3instanceResource, secretResource, bucket})

		// Create the reconciler
		reconciler := &bucket_controller.BucketReconciler{
			Client:    testUtils.Client,
			Scheme:    testUtils.Client.Scheme(),
			S3factory: testUtils.S3Factory,
		}
		req := ctrl.Request{NamespacedName: types.NamespacedName{Name: bucket.Name, Namespace: bucket.Namespace}}
		_, err := reconciler.Reconcile(context.TODO(), req)
		assert.NoError(t, testUtils.Client.Get(context.TODO(), req.NamespacedName, bucket))
		return testUtils, bucket, err
	}
	compliance := func(days int32) *s3v1alpha1.BucketObjectLock {
		return &s3v1alpha1.BucketObjectLock{
			DefaultRetention: &s3v1alpha1.BucketDefaultRetention{Mode: s3v1alpha1.BucketRetentionCompliance, Days: days},
		}
	}

	t.Run("creates the bucket with object lock and sets the default retention", func(t *testing.T) {
		testUtils, _, err := reconcileBucket(t, "locked-bucket", compliance(30))
		assert.NoError(t, err)
		testUtils.S3Client.AssertCalled(t, "CreateBucket", "locked-bucket", true)
		testUtils.S3Client.AssertCalled(t, "SetBucketObjectLock", "locked-bucket", "COMPLIANCE", 30)
	})

	t.Run("leaves object lock untouched when already in the desired state", func(t *testing.T) {
		testUtils, _, err := reconcileBucket(t, "existing-locked-bucket", compliance(30))
		assert.NoError(t, err)
		testUtils.S3Client.AssertCalled(t, "GetBucketObjectLock", "existing-locked-bucket")
		testUtils.S3Client.AssertNotCalled(t, "SetBucketObjectLock", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("updates the default retention", func(t *testing.T) {
		testUtils, _, err := reconcileBucket(t, "existing-locked-bucket", compliance(60))
		assert.NoError(t, err)
		testUtils.S3Client.AssertCalled(t, "SetBucketObjectLock", "existing-locked-bucket", "COMPLIANCE", 60)
	})

	t.Run("keeps the default retention of the bucket when unset", func(t *testing.T) {
		testUtils, _, err := reconcileBucket(t, "existing-locked-bucket", &s3v1alpha1.BucketObjectLock{})
		assert.NoError(t, err)
		testUtils.S3Client.AssertNotCalled(t, "SetBucketObjectLock", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("reports the refusal to enable object lock on an existing bucket", func(t *testing.T) {
		testUtils, bucket, _ := reconcileBucket(t, "existing-unlocked-bucket", &s3v1alpha1.BucketObjectLock{})
		testUtils.S3Client.AssertCalled(t, "SetBucketObjectLock", "existing-unlocked-bucket", "", 0)
		assert.Equal(t, metav1.ConditionFalse, bucket.Status.Conditions[0].Status)
		assert.Contains(t, bucket.Status.Conditions[0].Message, "object lock")
	})

	t.Run("does not manage object lock when unset", func(t *testing.T) {
		testUtils, _, err := reconcileBucket(t, "existing-bucket", nil)
		assert.NoError(t, err)
		testUtils.S3Client.AssertNotCalled(t, "GetBucketObjectLock", mock.Anything)
		testUtils.S3Client.AssertNotCalled(t, "SetBucketObjectLock", mock.Anything, mock.Anything, mock.Anything)
	})
}
