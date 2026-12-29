package githubrelease_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	infrarelease "github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/clients/githubrelease"
)

func serverReturning(t *testing.T, status int, body string) (infrarelease.Client, func()) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/releases" {
			t.Errorf("unexpected path: %s (Latest must use the list endpoint, not /releases/latest, so prereleases are visible)", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	return infrarelease.Client{BaseURL: server.URL, HTTP: server.Client()}, server.Close
}

const samplePayload = `[{
  "tag_name": "v0.2.0",
  "assets": [
    {"name": "hawp-darwin-arm64", "browser_download_url": "https://example.test/hawp-darwin-arm64", "digest": "sha256:abc123", "size": 1000},
    {"name": "hawp-linux-amd64", "browser_download_url": "https://example.test/hawp-linux-amd64", "digest": "", "size": 900}
  ]
}]`

func TestLatestParsesReleaseAndAssets(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusOK, samplePayload)
	defer closeServer()

	release, err := client.Latest("owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if release.TagName != "v0.2.0" {
		t.Errorf("TagName = %q", release.TagName)
	}
	asset, ok := release.AssetNamed("hawp-darwin-arm64")
	if !ok {
		t.Fatal("expected to find hawp-darwin-arm64 asset")
	}
	if asset.SHA256() != "abc123" {
		t.Errorf("SHA256() = %q, want abc123", asset.SHA256())
	}
	if _, ok := release.AssetNamed("does-not-exist"); ok {
		t.Error("expected AssetNamed to report not-found for unknown asset")
	}
}

func TestAssetSHA256EmptyWhenDigestMissing(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusOK, samplePayload)
	defer closeServer()

	release, _ := client.Latest("owner/repo")
	asset, _ := release.AssetNamed("hawp-linux-amd64")
	if got := asset.SHA256(); got != "" {
		t.Errorf("SHA256() = %q, want empty for asset with no digest yet", got)
	}
}

func TestLatestIncludesPrereleases(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusOK, `[{
		"tag_name": "v0.0.2",
		"prerelease": true,
		"assets": [{"name": "hawp-linux-amd64", "browser_download_url": "https://example.test/x", "digest": "sha256:def456", "size": 100}]
	}]`)
	defer closeServer()

	release, err := client.Latest("owner/repo")
	if err != nil {
		t.Fatal(err)
	}
	if release.TagName != "v0.0.2" {
		t.Errorf("TagName = %q, want v0.0.2 (prerelease must still be found)", release.TagName)
	}
}

func TestLatestNoReleasesYet(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusOK, `[]`)
	defer closeServer()

	_, err := client.Latest("owner/repo")
	if err != infrarelease.ErrNoReleases {
		t.Errorf("err = %v, want ErrNoReleases for an empty releases list", err)
	}
}

func TestLatest404TreatedAsNoReleases(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusNotFound, `{"message":"Not Found"}`)
	defer closeServer()

	_, err := client.Latest("owner/repo")
	if err != infrarelease.ErrNoReleases {
		t.Errorf("err = %v, want ErrNoReleases", err)
	}
}

func TestLatestUnexpectedStatus(t *testing.T) {
	client, closeServer := serverReturning(t, http.StatusInternalServerError, `{}`)
	defer closeServer()

	if _, err := client.Latest("owner/repo"); err == nil || err.Error() != "github releases API: unexpected status 500" {
		t.Fatalf("unexpected error for 500 response: %v", err)
	}
}

// mockTransport supplies an entirely offline response, including potentially
// hostile strings that a real HTTP parser might itself reject.
type mockTransport func(*http.Request) (*http.Response, error)

func (f mockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestLatestFailureDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    int
		headers http.Header
		want    string
	}{
		{
			name: "generic forbidden",
			code: http.StatusForbidden,
			want: "github releases API: unexpected status 403",
		},
		{
			name:    "forbidden with numeric metadata",
			code:    http.StatusForbidden,
			headers: http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"1798500000"}, "Retry-After": {"60"}},
			want:    "github releases API: unexpected status 403; x-ratelimit-remaining=0; x-ratelimit-reset=1798500000; retry-after=60",
		},
		{
			name:    "too many requests",
			code:    http.StatusTooManyRequests,
			headers: http.Header{"Retry-After": {"0005"}},
			want:    "github releases API: unexpected status 429; retry-after=5",
		},
		{
			name: "hostile arbitrary and overflowing values",
			code: http.StatusForbidden,
			headers: http.Header{
				"X-Ratelimit-Remaining": {"0\nsecret"},
				"X-Ratelimit-Reset":     {"9223372036854775808"},
				"Retry-After":           {"https://secret.test/token"},
				"Authorization":         {"Bearer secret"},
			},
			want: "github releases API: unexpected status 403",
		},
		{
			name:    "ambiguous duplicate signed and HTTP date values",
			code:    http.StatusForbidden,
			headers: http.Header{"X-Ratelimit-Remaining": {"0", "1"}, "X-Ratelimit-Reset": {"-1"}, "Retry-After": {"Wed, 21 Oct 2015 07:28:00 GMT"}},
			want:    "github releases API: unexpected status 403",
		},
		{
			name:    "mixed valid and invalid metadata",
			code:    http.StatusForbidden,
			headers: http.Header{"X-Ratelimit-Remaining": {"٣"}, "X-Ratelimit-Reset": {"17"}, "Retry-After": {" "}},
			want:    "github releases API: unexpected status 403; x-ratelimit-reset=17",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := infrarelease.Client{
				BaseURL: "https://example.test",
				HTTP: &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.Method != http.MethodGet || r.URL.Path != "/repos/owner/repo/releases" || r.URL.RawQuery != "per_page=1" {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					}
					if r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("Authorization") != "" {
						t.Error("request header contract changed")
					}
					return &http.Response{
						StatusCode: tc.code,
						Status:     "arbitrary secret reason phrase",
						Header:     tc.headers,
						Body:       io.NopCloser(strings.NewReader("private response body")),
					}, nil
				})},
			}
			if _, err := client.Latest("owner/repo"); err == nil || err.Error() != tc.want {
				t.Fatalf("error = %v; want %q", err, tc.want)
			}
			if calls != 1 {
				t.Fatalf("requests = %d; want exactly one", calls)
			}
		})
	}
}
