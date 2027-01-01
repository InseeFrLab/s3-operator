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
	"github.com/minio/madmin-go/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// adminBackend is a fake admin API holding the policy "other" and the user "other".
type adminBackend struct {
	// Answer to info-canned-policy, user-info and remove-user
	status int
	code   string
	// Make the list calls fail
	listDenied bool
	// Number of list calls received
	listCalls int
}

func (backend *adminBackend) client(t *testing.T) *MinioS3Client {
	t.Helper()
	const secretKey = "secret-key"
	fail := func(w http.ResponseWriter, status int, code string) {
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>fake</Message></Error>`, code)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isList := strings.HasSuffix(r.URL.Path, "/list-canned-policies") || strings.HasSuffix(r.URL.Path, "/list-users")
		if !isList {
			fail(w, backend.status, backend.code)
			return
		}
		backend.listCalls++
		if backend.listDenied {
			fail(w, http.StatusForbidden, "AccessDenied")
			return
		}
		body := []byte(`{"other":{}}`)
		if strings.HasSuffix(r.URL.Path, "/list-users") {
			encrypted, err := madmin.EncryptData(secretKey, body)
			assert.NoError(t, err)
			body = encrypted
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)

	client, err := NewMinioS3Client(&s3client.S3Config{
		Endpoint:  strings.TrimPrefix(server.URL, "http://"),
		Region:    "us-east-1",
		AccessKey: "access-key",
		SecretKey: secretKey,
	})
	require.NoError(t, err)
	return client
}

func TestExistenceOfPoliciesAndUsers(t *testing.T) {
	tests := []struct {
		name      string
		backend   adminBackend
		resource  string
		minioCode bool // use the code MinIO has for a missing policy or user
		wantErr   bool
		wantLists int
	}{
		{
			name:      "missing, MinIO error code: no list call",
			backend:   adminBackend{status: http.StatusNotFound},
			resource:  "missing",
			minioCode: true,
		},
		{
			name:      "missing, error code of another server",
			backend:   adminBackend{status: http.StatusNotFound, code: "NoSuchResource"},
			resource:  "missing",
			wantLists: 1,
		},
		{
			name:      "missing, generic error code",
			backend:   adminBackend{status: http.StatusInternalServerError, code: "InternalError"},
			resource:  "missing",
			wantLists: 1,
		},
		{
			name:      "existing, but the call fails",
			backend:   adminBackend{status: http.StatusInternalServerError, code: "InternalError"},
			resource:  "other",
			wantErr:   true,
			wantLists: 1,
		},
		{
			name:      "list call denied",
			backend:   adminBackend{status: http.StatusNotFound, code: "NoSuchResource", listDenied: true},
			resource:  "missing",
			wantErr:   true,
			wantLists: 1,
		},
		{
			name:     "access denied",
			backend:  adminBackend{status: http.StatusForbidden, code: "AccessDenied"},
			resource: "missing",
			wantErr:  true,
		},
		{
			name:     "other MinIO error code",
			backend:  adminBackend{status: http.StatusForbidden, code: "XMinioIAMActionNotAllowed"},
			resource: "missing",
			wantErr:  true,
		},
	}

	operations := []struct {
		name      string
		minioCode string
		call      func(client *MinioS3Client, resource string) (found bool, err error)
	}{
		{"GetPolicyInfo", "XMinioAdminNoSuchPolicy", func(client *MinioS3Client, resource string) (bool, error) {
			policy, err := client.GetPolicyInfo(resource)
			return policy != nil, err
		}},
		{"UserExist", "XMinioAdminNoSuchUser", func(client *MinioS3Client, resource string) (bool, error) {
			return client.UserExist(resource)
		}},
		{"DeleteUser", "XMinioAdminNoSuchUser", func(client *MinioS3Client, resource string) (bool, error) {
			return false, client.DeleteUser(resource)
		}},
	}

	for _, operation := range operations {
		for _, tt := range tests {
			t.Run(operation.name+"/"+tt.name, func(t *testing.T) {
				backend := tt.backend
				if tt.minioCode {
					backend.code = operation.minioCode
				}
				found, err := operation.call(backend.client(t), tt.resource)
				assert.False(t, found)
				assert.Equal(t, tt.wantErr, err != nil, "error: %v", err)
				assert.Equal(t, tt.wantLists, backend.listCalls)
			})
		}

		t.Run(operation.name+"/server unreachable", func(t *testing.T) {
			server := httptest.NewServer(http.NotFoundHandler())
			endpoint := strings.TrimPrefix(server.URL, "http://")
			server.Close()
			client, err := NewMinioS3Client(&s3client.S3Config{
				Endpoint: endpoint, Region: "us-east-1", AccessKey: "access-key", SecretKey: "secret-key",
			})
			require.NoError(t, err)
			_, err = operation.call(client, "missing")
			assert.Error(t, err)
		})
	}
}
