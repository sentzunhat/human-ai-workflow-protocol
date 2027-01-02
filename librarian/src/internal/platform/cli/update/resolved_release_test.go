package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	domain "github.com/sentzunhat/hawp/librarian/src/internal/domain/update"
	release "github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/clients/githubrelease"
)

const pinnedReleaseA = "0.0.35"
const newerReleaseB = "0.0.36"

type resolvedReleaseTransport func(*http.Request) (*http.Response, error)

func (f resolvedReleaseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func resolvedReleaseBundle(t *testing.T, v string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, entry := range []struct{ name, data string }{
		{"kit/version.txt", v},
		{"providers/manifest.yaml", "providers: {}\n"},
	} {
		name, data := entry.name, entry.data
		if e := tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(data))}); e != nil {
			t.Fatal(e)
		}
		if _, e := tw.Write([]byte(data)); e != nil {
			t.Fatal(e)
		}
	}
	if e := tw.Close(); e != nil {
		t.Fatal(e)
	}
	if e := gz.Close(); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}
func writeResolvedReleaseFixture(t *testing.T, path string, b []byte, mode os.FileMode) {
	t.Helper()
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, b, mode); e != nil {
		t.Fatal(e)
	}
}
func readResolvedReleaseFixture(t *testing.T, path string) string {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func TestResolvedReleaseFixture(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("running executable self-replacement is unsupported on Windows")
	}
	for _, mode := range []string{"moving-latest", "failed-kit", "kit-checksum-mismatch", "binary-checksum-mismatch", "binary-only", "standalone-sync", "outside-repo", "no-bundle", "already-current", "no-release"} {
		t.Run(mode, func(t *testing.T) {
			root, e := filepath.EvalSymlinks(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			original, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(original)
			if e != nil {
				t.Fatal(e)
			}
			helper := filepath.Join(root, "disposable-test-helper")
			writeResolvedReleaseFixture(t, helper, b, 0755)
			cmd := exec.Command(helper, "-test.run=^TestResolvedReleaseFixtureChild$", "-test.v")
			cmd.Env = append(os.Environ(), "HAWP_RESOLVED_RELEASE_CASE="+mode, "HAWP_RESOLVED_RELEASE_ROOT="+root)
			out, e := cmd.CombinedOutput()
			t.Logf("%s", out)
			if e != nil {
				t.Fatal(e)
			}
			if mode == "already-current" || mode == "no-release" || mode == "standalone-sync" || mode == "binary-checksum-mismatch" {
				if got, e := os.ReadFile(helper); e != nil || !bytes.Equal(got, b) {
					t.Fatalf("unchanged helper altered: %v", e)
				}
			} else if got := readResolvedReleaseFixture(t, helper); got != "binary:"+pinnedReleaseA {
				t.Fatalf("disposable helper payload %q", got)
			}
		})
	}
}
func TestResolvedReleaseFixtureChild(t *testing.T) {
	mode := os.Getenv("HAWP_RESOLVED_RELEASE_CASE")
	if mode == "" {
		t.Skip("subprocess only")
	}
	root := os.Getenv("HAWP_RESOLVED_RELEASE_ROOT")
	execPath, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	if filepath.Dir(execPath) != root || filepath.Base(execPath) != "disposable-test-helper" {
		t.Fatal("refusing non-fixture executable")
	}
	repo := filepath.Join(root, "repo")
	kit := filepath.Join(repo, ".hawp", "kit", "version.txt")
	if mode != "outside-repo" {
		writeResolvedReleaseFixture(t, filepath.Join(repo, ".hawp", "work", "BACKLOG.md"), []byte("test"), 0644)
	}
	writeResolvedReleaseFixture(t, kit, []byte("0.0.34"), 0644)
	domain.Version = "0.0.34"
	if mode == "already-current" {
		domain.Version = pinnedReleaseA
	}
	assetName, e := domain.AssetName()
	if e != nil {
		t.Fatal(e)
	}
	bundles := map[string][]byte{pinnedReleaseA: resolvedReleaseBundle(t, pinnedReleaseA), newerReleaseB: resolvedReleaseBundle(t, newerReleaseB)}
	versions := []string{pinnedReleaseA, newerReleaseB, newerReleaseB}
	requests := []string{}
	idx := 0
	failKit := mode == "failed-kit"
	response := func(r *http.Request, code int, body []byte) *http.Response {
		return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d fixture", code), Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(body)), Request: r}
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = resolvedReleaseTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" {
			return nil, fmt.Errorf("unexpected method")
		}
		if r.URL.Host == "api.github.com" && r.URL.Path == "/repos/"+domain.Repo+"/releases" {
			if idx >= len(versions) {
				return nil, fmt.Errorf("unexpected latest call")
			}
			tag := versions[idx]
			idx++
			requests = append(requests, "latest:"+tag)
			if mode == "no-release" {
				return response(r, 200, []byte("[]")), nil
			}
			assets := []release.Asset{}
			for _, kind := range []string{"binary", "kit"} {
				name := assetName
				data := []byte("binary:" + tag)
				if kind == "kit" {
					if mode == "no-bundle" {
						continue
					}
					name = "hawp-kit-bundle.tar.gz"
					data = bundles[tag]
				}
				assets = append(assets, release.Asset{Name: name, DownloadURL: "https://fixture.invalid/" + kind + "/" + tag, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data)), Size: int64(len(data))})
			}
			data, _ := json.Marshal([]release.Release{{TagName: tag, Assets: assets}})
			return response(r, 200, data), nil
		}
		if r.URL.Host != "fixture.invalid" {
			return nil, fmt.Errorf("blocked non-fixture request")
		}
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if len(p) != 2 {
			return nil, fmt.Errorf("bad asset path")
		}
		requests = append(requests, p[0]+":"+p[1])
		if p[0] == "binary" {
			if mode == "binary-checksum-mismatch" {
				return response(r, 200, []byte("changed bytes")), nil
			}
			return response(r, 200, []byte("binary:"+p[1])), nil
		}
		if p[0] == "kit" {
			if failKit {
				return response(r, 503, nil), nil
			}
			if mode == "kit-checksum-mismatch" {
				return response(r, 200, bundles[newerReleaseB]), nil
			}
			return response(r, 200, bundles[p[1]]), nil
		}
		return nil, fmt.Errorf("blocked unexpected request")
	})
	var result error
	switch mode {
	case "binary-only":
		result = RunLatest()
	case "standalone-sync":
		result = RunSync(nil, repo)
	default:
		result = RunFull([]string{"--no-providers"}, repo)
	}
	if mode == "failed-kit" || mode == "kit-checksum-mismatch" {
		if result == nil {
			t.Fatal("expected pinned kit download error")
		}
		if got := readResolvedReleaseFixture(t, kit); got != "0.0.34" {
			t.Fatalf("kit changed: %q", got)
		}
		if got := readResolvedReleaseFixture(t, execPath); got != "binary:"+pinnedReleaseA {
			t.Fatalf("binary %q", got)
		}
		t.Logf("partial failure remains explicit (recovery is separate): %v", result)
		if mode == "kit-checksum-mismatch" && !strings.Contains(result.Error(), "checksum mismatch") {
			t.Fatalf("unexpected error %v", result)
		}
	} else if mode == "binary-checksum-mismatch" {
		if result == nil || !strings.Contains(result.Error(), "checksum mismatch") {
			t.Fatalf("expected binary checksum rejection, got %v", result)
		}
		if got := readResolvedReleaseFixture(t, kit); got != "0.0.34" {
			t.Fatalf("kit changed: %q", got)
		}
	} else {
		if result != nil {
			t.Fatal(result)
		}
		expectedKit := "0.0.34"
		if mode == "moving-latest" || mode == "standalone-sync" {
			expectedKit = pinnedReleaseA
		}
		if got := readResolvedReleaseFixture(t, kit); got != expectedKit {
			t.Fatalf("kit %q expected %q", got, expectedKit)
		}
	}
	expected := []string{"latest:" + pinnedReleaseA}
	if mode != "already-current" && mode != "no-release" && mode != "standalone-sync" {
		expected = append(expected, "binary:"+pinnedReleaseA)
	}
	if mode == "moving-latest" || mode == "failed-kit" || mode == "kit-checksum-mismatch" || mode == "standalone-sync" {
		expected = append(expected, "kit:"+pinnedReleaseA)
	}
	if idx != 1 || strings.Join(requests, "|") != strings.Join(expected, "|") {
		t.Fatalf("latest calls=%d, requests=%v expected=%v", idx, requests, expected)
	}
	t.Logf("one selected release, mode=%s requests=%v kit=%s", mode, requests, readResolvedReleaseFixture(t, kit))
}
