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

package s3clientimpl

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	s3client "github.com/InseeFrLab/s3-operator/internal/s3/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeBackend answers every request with the same S3 (XML) or admin (JSON) error.
func fakeBackend(t *testing.T, status int, code string) *MinioS3Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/minio/admin/") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"Code":%q,"Message":"fake error"}`, code)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(status)
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>fake error</Message></Error>`, code)
	}))
	t.Cleanup(server.Close)

	client, err := NewMinioS3Client(&s3client.S3Config{
		Endpoint:  strings.TrimPrefix(server.URL, "http://"),
		Region:    "us-east-1",
		AccessKey: "access",
		SecretKey: "secret",
	})
	require.NoError(t, err)
	return client
}

func TestDeletionOfMissingObjectsSucceeds(t *testing.T) {
	t.Run("bucket", func(t *testing.T) {
		assert.NoError(t, fakeBackend(t, http.StatusNotFound, "NoSuchBucket").DeleteBucket("missing"))
	})
	t.Run("path in a missing bucket", func(t *testing.T) {
		assert.NoError(t, fakeBackend(t, http.StatusNotFound, "NoSuchBucket").DeletePath("missing", "path"))
	})
	t.Run("policy", func(t *testing.T) {
		assert.NoError(t, fakeBackend(t, http.StatusNotFound, "XMinioAdminNoSuchPolicy").DeletePolicy("missing"))
	})
}

func TestDeletionErrorsAreStillReturned(t *testing.T) {
	t.Run("bucket not empty", func(t *testing.T) {
		assert.Error(t, fakeBackend(t, http.StatusConflict, "BucketNotEmpty").DeleteBucket("full"))
	})
	t.Run("path", func(t *testing.T) {
		assert.Error(t, fakeBackend(t, http.StatusForbidden, "AccessDenied").DeletePath("bucket", "path"))
	})
	t.Run("policy", func(t *testing.T) {
		assert.Error(t, fakeBackend(t, http.StatusForbidden, "AccessDenied").DeletePolicy("policy"))
	})
}
