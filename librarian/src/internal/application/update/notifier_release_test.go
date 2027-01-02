package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	domainupdate "github.com/sentzunhat/hawp/librarian/src/internal/domain/update"
	githubrelease "github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/clients/githubrelease"
)

type noticeTransport func(*http.Request) (*http.Response, error)

func (f noticeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNoticeDoesNotInstallUnannouncedRelease(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("self-replace unsupported")
	}
	for _, fresh := range []string{"1.0.2", "1.0.3", "1.0.1", "1.0.0"} {
		t.Run(fresh, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			self, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			original, err := os.ReadFile(self)
			if err != nil {
				t.Fatal(err)
			}
			helper := filepath.Join(root, "notice-fixture")
			if err := os.WriteFile(helper, original, 0o755); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(helper, "-test.run=^TestNoticeFixtureChild$", "-test.v")
			cmd.Env = append(os.Environ(), "HAWP_NOTICE_FIXTURE_ROOT="+root, "HAWP_NOTICE_FIXTURE_RELEASE="+fresh)
			out, err := cmd.CombinedOutput()
			t.Logf("%s", out)
			if err != nil {
				t.Fatal(err)
			}
			now, err := os.ReadFile(helper)
			expected := original
			if fresh == "1.0.2" {
				expected = []byte("replacement:" + fresh)
			}
			if err != nil || !bytes.Equal(now, expected) {
				t.Fatalf("incorrect fixture executable contents, got %d bytes: %v", len(now), err)
			}
		})
	}
}

func TestNoticeFixtureChild(t *testing.T) {
	fresh := os.Getenv("HAWP_NOTICE_FIXTURE_RELEASE")
	if fresh == "" {
		t.Skip("subprocess only")
	}
	root := os.Getenv("HAWP_NOTICE_FIXTURE_ROOT")
	self, err := os.Executable()
	if err != nil || self != filepath.Join(root, "notice-fixture") {
		t.Fatalf("refusing non-fixture executable: %s", self)
	}
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	past := time.Now().Add(-25 * time.Minute)
	saveCache(&updateCache{CheckedAt: time.Now(), Current: "1.0.1", Latest: "1.0.2", HasUpdate: true, FirstNoticeAt: &past})
	assetName, err := domainupdate.AssetName()
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("replacement:" + fresh)
	metadata, _ := json.Marshal([]githubrelease.Release{{TagName: fresh, Assets: []githubrelease.Asset{{Name: assetName, DownloadURL: "https://fixture.invalid/binary", Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(payload)), Size: int64(len(payload))}}}})
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = noticeTransport(func(r *http.Request) (*http.Response, error) {
		var body []byte
		switch {
		case r.URL.Host == "api.github.com" && r.URL.Path == "/repos/"+domainupdate.Repo+"/releases":
			body = metadata
		case r.URL.Host == "fixture.invalid" && r.URL.Path == "/binary":
			body = payload
		default:
			return nil, fmt.Errorf("blocked nonfixture request")
		}
		return &http.Response{StatusCode: 200, Status: "200 OK", Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
	})
	CheckAndNotify("1.0.1", false)
	cache := loadCache()
	if cache == nil {
		t.Fatal("missing check cache")
	}
	if cache.Latest != fresh {
		t.Fatalf("cache latest=%s want %s", cache.Latest, fresh)
	}
	if cache.FirstNoticeAt != nil {
		t.Fatal("old countdown survived new check")
	}
	if cache.HasUpdate != (fresh == "1.0.3") {
		t.Fatalf("unexpected update state: %+v", cache)
	}
}

func TestInvalidAutoUpdatePreferenceFailsClosed(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	if !LoadUpdateConfig().AutoUpdate {
		t.Fatal("documented missing-file default changed")
	}
	h, ok := hawpHome()
	if !ok {
		t.Fatal("fixture home missing")
	}
	if err := os.MkdirAll(h.Config, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(h.UpdateConfigFile, []byte("{\"auto_update\": fals"), 0o600); err != nil {
		t.Fatal(err)
	}
	if LoadUpdateConfig().AutoUpdate {
		t.Fatal("malformed opt-out preference re-enabled automatic updates")
	}
}

func TestCacheCountdownIsBoundToVersionPair(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	old := &updateCache{Current: "1.0.1", Latest: "1.0.2", HasUpdate: true, FirstNoticeAt: &past}
	for _, c := range []struct {
		current, latest string
		hasUpdate, keep bool
	}{
		{"1.0.1", "1.0.2", true, true}, {"1.0.1", "1.0.3", true, false}, {"1.0.2", "1.0.2", false, false}, {"1.0.0", "1.0.2", true, false},
	} {
		got := cacheForStatus(c.current, Status{Latest: c.latest, UpdateAvailable: c.hasUpdate}, old)
		if (got.FirstNoticeAt != nil) != c.keep {
			t.Errorf("%+v: unexpected countdown %+v", c, got)
		}
	}
}
