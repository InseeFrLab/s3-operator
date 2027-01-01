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
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	s3client "github.com/InseeFrLab/s3-operator/internal/s3/client"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConstructEndpointFromURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		wantEP   string
		wantPort string
		wantSSL  bool
		wantErr  bool
	}{
		{
			name:     "https without port",
			inputURL: "https://example.com",
			wantEP:   "example.com",
			wantPort: "",
			wantSSL:  true,
			wantErr:  false,
		},
		{
			name:     "https with default port 443",
			inputURL: "https://example.com:443",
			wantEP:   "example.com",
			wantPort: "443",
			wantSSL:  true,
			wantErr:  false,
		},
		{
			name:     "http without port",
			inputURL: "http://example.com",
			wantEP:   "example.com",
			wantPort: "",
			wantSSL:  false,
			wantErr:  false,
		},
		{
			name:     "http with default port 80",
			inputURL: "http://example.com:80",
			wantEP:   "example.com",
			wantPort: "80",
			wantSSL:  false,
			wantErr:  false,
		},
		{
			name:     "https with non standard port",
			inputURL: "https://example.com:8443",
			wantEP:   "example.com:8443",
			wantPort: "8443",
			wantSSL:  true,
			wantErr:  false,
		},
		{
			name:     "http with non standard port",
			inputURL: "http://example.com:8080",
			wantEP:   "example.com:8080",
			wantPort: "8080",
			wantSSL:  false,
			wantErr:  false,
		},
		{
			name:     "invalid url",
			inputURL: "://bad-url",
			wantEP:   "",
			wantPort: "",
			wantSSL:  false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endpoint, port, scheme, err := ConstructEndpointFromURL(tt.inputURL)
			ssl := scheme == "https"
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if endpoint != tt.wantEP {
				t.Errorf("endpoint = %q, want %q", endpoint, tt.wantEP)
			}

			if port != tt.wantPort {
				t.Errorf("port = %q, want %q", port, tt.wantPort)
			}

			if ssl != tt.wantSSL {
				t.Errorf("ssl = %v, want %v", ssl, tt.wantSSL)
			}
		})
	}
}

func TestLifecycleRuleConversion(t *testing.T) {
	t.Run("round-trips every supported setting", func(t *testing.T) {
		rules := []s3client.LifecycleRule{
			{ID: "noncurrent", Enabled: true, NoncurrentVersionExpirationDays: 30, NewerNoncurrentVersions: 3},
			{ID: "tmp", Enabled: true, Prefix: "tmp/", ExpirationDays: 7},
			{ID: "markers", Enabled: false, ExpiredObjectDeleteMarker: true},
		}
		for _, rule := range rules {
			assert.Equal(t, rule, fromMinioLifecycleRule(toMinioLifecycleRule(rule)))
		}
	})

	t.Run("reads the prefix from an And filter or the deprecated top-level field", func(t *testing.T) {
		andRule := lifecycle.Rule{ID: "and", Status: lifecycleRuleEnabled, RuleFilter: lifecycle.Filter{And: lifecycle.And{Prefix: "a/"}}}
		assert.Equal(t, "a/", fromMinioLifecycleRule(andRule).Prefix)
		legacyRule := lifecycle.Rule{ID: "legacy", Status: lifecycleRuleEnabled, Prefix: "b/"}
		assert.Equal(t, "b/", fromMinioLifecycleRule(legacyRule).Prefix)
	})

	t.Run("flags settings that cannot be expressed", func(t *testing.T) {
		tagged := lifecycle.Rule{ID: "tag", Status: lifecycleRuleEnabled, RuleFilter: lifecycle.Filter{Tag: lifecycle.Tag{Key: "k", Value: "v"}}}
		assert.True(t, fromMinioLifecycleRule(tagged).HasUnsupportedSettings)
		transition := lifecycle.Rule{ID: "transition", Status: lifecycleRuleEnabled, Transition: lifecycle.Transition{Days: 30, StorageClass: "COLD"}}
		assert.True(t, fromMinioLifecycleRule(transition).HasUnsupportedSettings)
		// Not supported by MinIO, which drops it: a rule holding only this action is rejected
		multipart := lifecycle.Rule{ID: "multipart", Status: lifecycleRuleEnabled, AbortIncompleteMultipartUpload: lifecycle.AbortIncompleteMultipartUpload{DaysAfterInitiation: 1}}
		assert.True(t, fromMinioLifecycleRule(multipart).HasUnsupportedSettings)
		plain := toMinioLifecycleRule(s3client.LifecycleRule{ID: "plain", Enabled: true, ExpirationDays: 1})
		assert.False(t, fromMinioLifecycleRule(plain).HasUnsupportedSettings)
		assert.True(t, plain.AbortIncompleteMultipartUpload.IsDaysNull(), "never sent to MinIO")
	})
}

func TestBucketObjectLock(t *testing.T) {
	// Status and body of the next answer, and body of the last PUT request
	var status int
	var answer, received string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			body, _ := io.ReadAll(r.Body)
			received = string(body)
			return
		}
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, answer)
	}))
	defer server.Close()
	client, err := NewMinioS3Client(&s3client.S3Config{
		Endpoint: strings.TrimPrefix(server.URL, "http://"), Region: "us-east-1", AccessKey: "access-key", SecretKey: "secret-key",
	})
	require.NoError(t, err)

	const locked = `<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled>%s</ObjectLockConfiguration>`
	const rule = `<Rule><DefaultRetention><Mode>COMPLIANCE</Mode>%s</DefaultRetention></Rule>`
	tests := []struct {
		name    string
		status  int
		answer  string
		want    s3client.ObjectLock
		wantErr bool
	}{
		{"no object lock", 404, `<Error><Code>ObjectLockConfigurationNotFoundError</Code></Error>`, s3client.ObjectLock{}, false},
		{"not supported by the server", 501, `<Error><Code>NotImplemented</Code></Error>`, s3client.ObjectLock{}, true},
		{"no default retention", 200, fmt.Sprintf(locked, ""), s3client.ObjectLock{Enabled: true}, false},
		{"retention in days", 200, fmt.Sprintf(locked, fmt.Sprintf(rule, "<Days>30</Days>")),
			s3client.ObjectLock{Enabled: true, Mode: "COMPLIANCE", Days: 30}, false},
		{"retention in years", 200, fmt.Sprintf(locked, fmt.Sprintf(rule, "<Years>1</Years>")),
			s3client.ObjectLock{Enabled: true, Mode: "COMPLIANCE"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, answer = tt.status, tt.answer
			got, err := client.GetBucketObjectLock("bucket")
			assert.Equal(t, tt.wantErr, err != nil, "error: %v", err)
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("sets a default retention", func(t *testing.T) {
		require.NoError(t, client.SetBucketObjectLock("bucket", "GOVERNANCE", 7))
		assert.Contains(t, received, "<Mode>GOVERNANCE</Mode><Days>7</Days>")
	})

	t.Run("enables object lock without default retention", func(t *testing.T) {
		require.NoError(t, client.SetBucketObjectLock("bucket", "", 0))
		assert.Contains(t, received, "<ObjectLockEnabled>Enabled</ObjectLockEnabled>")
		assert.NotContains(t, received, "<Rule>")
	})
}
