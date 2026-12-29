package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
)

type offlineReleaseFailureTransport struct{}

func (offlineReleaseFailureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodGet || r.URL.Host != "api.github.com" ||
		r.URL.Path != "/repos/sentzunhat/human-ai-workflow-protocol/releases" ||
		r.URL.RawQuery != "per_page=1" || r.Header.Get("Authorization") != "" {
		return nil, errors.New("unexpected update request")
	}
	return &http.Response{
		StatusCode: http.StatusForbidden,
		Status:     "arbitrary private reason phrase",
		Header:     http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"1798500000"}},
		Body:       io.NopCloser(strings.NewReader("private response body")),
	}, nil
}

// A child process invokes the real main entrypoint while substituting a
// transport that cannot perform network I/O. A real exit code and stderr
// message are observed without reaching GitHub or modifying an executable.
func TestUpdateFailureCLI(t *testing.T) {
	if os.Getenv("HAWP_TEST_UPDATE_FAILURE_CHILD") == "1" {
		http.DefaultTransport = offlineReleaseFailureTransport{}
		os.Args = []string{"hawp", "update", "--no-providers"}
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestUpdateFailureCLI$")
	cmd.Env = append(os.Environ(), "HAWP_TEST_UPDATE_FAILURE_CHILD=1")
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit 1, got %v: %s", err, output)
	}
	const want = "github releases API: unexpected status 403; x-ratelimit-remaining=0; x-ratelimit-reset=1798500000\n"
	if string(output) != want {
		t.Fatalf("output = %q, want %q", output, want)
	}
}
