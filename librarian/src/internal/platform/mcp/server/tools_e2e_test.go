package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	appindex "github.com/sentzunhat/hawp/librarian/src/internal/application/index"
	appwork "github.com/sentzunhat/hawp/librarian/src/internal/application/work/intake"
	"github.com/sentzunhat/hawp/librarian/src/internal/domain/usage"
	"github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/filesystem"
	sqlite "github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/repositories/index"
	usageinfra "github.com/sentzunhat/hawp/librarian/src/internal/infrastructure/repositories/usage"
)

type testRequestShaper struct{}

func (testRequestShaper) Shape(_ context.Context, req appwork.DraftRequest) (appwork.DraftProposal, error) {
	return appwork.DraftProposal{
		Mission:     "Use the retrieved context to shape the work.",
		Constraints: "Preserve repo scope and do not invent missing facts.",
		Output:      "Return a reviewable HAWP draft.",
		Checkpoint:  "Pause before creating work.",
	}, nil
}

type failingRequestShaper struct{}

func (failingRequestShaper) Shape(context.Context, appwork.DraftRequest) (appwork.DraftProposal, error) {
	return appwork.DraftProposal{}, errors.New("blank mission")
}

// setupTestRepo creates a minimal HAWP repo with an indexed document and
// returns its root path. The indexed document has known content and line
// positions so assertions can be precise.
func setupTestRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Minimal HAWP structure
	must(t, os.MkdirAll(filepath.Join(root, ".hawp", "db"), 0o755))
	must(t, os.MkdirAll(filepath.Join(root, ".hawp", "kit"), 0o755))
	must(t, os.MkdirAll(filepath.Join(root, ".hawp", "work"), 0o755))

	// Write a minimal BACKLOG.md so toolWorkValidate doesn't error on missing file.
	backlog := "# HAWP Work Backlog\n\n## Active Work\n\n| ID | Title | Status |\n|---|---|---|\n\n## Recently Closed\n\n| ID | Title | Closed |\n|---|---|---|\n"
	must(t, os.WriteFile(filepath.Join(root, ".hawp", "work", "BACKLOG.md"), []byte(backlog), 0o644))

	// Write a kit start-here stub
	must(t, os.WriteFile(filepath.Join(root, ".hawp", "kit", "start-here.md"), []byte("# HAWP start-here\n\nThis is the start-here guide.\n"), 0o644))

	// Seed the index with a document that has known line positions.
	dbPath := filepath.Join(root, ".hawp", "db", "index.sqlite")
	db, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer db.Close()
	if err := db.InitSchema(); err != nil {
		t.Fatalf("InitSchema: %v", err)
	}

	docID, err := db.InsertDocument("kit", "guide", ".hawp/kit/backlog-alignment.md", "kit/references")
	if err != nil {
		t.Fatalf("InsertDocument: %v", err)
	}

	content := "line one\nline two backlog alignment policy\nline three\nline four\nline five b152c56c"
	err = db.InsertChunk(sqlite.Chunk{
		DocumentID: docID,
		ChunkIdx:   0,
		Text:       content,
		LineStart:  1,
		LineEnd:    5,
	})
	if err != nil {
		t.Fatalf("InsertChunk: %v", err)
	}

	return root
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestToolSearchRejectsWhitespaceAndInvalidNumericOptions(t *testing.T) {
	root := setupTestRepo(t)
	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "whitespace query", args: map[string]any{"query": " \t\n"}, want: "query is required"},
		{name: "zero limit", args: map[string]any{"query": "backlog", "limit": 0}, want: "limit must be positive"},
		{name: "negative limit", args: map[string]any{"query": "backlog", "limit": -1}, want: "limit must be positive"},
		{name: "zero max tokens", args: map[string]any{"query": "backlog", "max_tokens": 0}, want: "max_tokens must be positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := json.Marshal(tt.args)
			must(t, err)
			result := toolSearch(args, root).Result.(toolResult)
			if !result.IsError || len(result.Content) == 0 || !strings.Contains(result.Content[0].Text, tt.want) {
				t.Fatalf("result = %+v, want error containing %q", result, tt.want)
			}
		})
	}
}

func TestToolWorkIntakeRejectsInvalidNumericOptions(t *testing.T) {
	tests := []struct {
		name string
		args map[string]any
		want string
	}{
		{name: "zero limit", args: map[string]any{"input": "review work", "limit": 0}, want: "limit must be positive"},
		{name: "negative limit", args: map[string]any{"input": "review work", "limit": -1}, want: "limit must be positive"},
		{name: "zero max tokens", args: map[string]any{"input": "review work", "max_tokens": 0}, want: "max_tokens must be positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := json.Marshal(tt.args)
			must(t, err)
			result := toolWorkIntake(args, t.TempDir()).Result.(toolResult)
			if !result.IsError || len(result.Content) == 0 || !strings.Contains(result.Content[0].Text, tt.want) {
				t.Fatalf("result = %+v, want error containing %q", result, tt.want)
			}
		})
	}
}

// resolveTestHome returns the hawp home paths for a given HOME directory.
func resolveTestHome(t *testing.T, home string) filesystem.HawpHome {
	t.Helper()
	return filesystem.ResolveHawpHome(home)
}

// TestToolSearchReturnsStructuredJSON verifies that hawp_search returns the
// structured SearchResponse schema with lines and context.window fields.
func TestToolSearchReturnsStructuredJSON(t *testing.T) {
	root := setupTestRepo(t)

	args, _ := json.Marshal(map[string]any{"query": "backlog alignment", "limit": 3})
	resp := toolSearch(args, root)

	if resp.Result == nil {
		t.Fatal("toolSearch returned nil Result")
	}
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("toolSearch returned error: %s", res.Content[0].Text)
	}
	if len(res.Content) == 0 {
		t.Fatal("toolSearch returned empty content")
	}

	var sr SearchResponse
	if err := json.Unmarshal([]byte(res.Content[0].Text), &sr); err != nil {
		t.Fatalf("response is not valid JSON: %v\ntext: %s", err, res.Content[0].Text)
	}
	if len(sr.Results) == 0 {
		t.Fatal("expected at least one result")
	}

	r := sr.Results[0]

	// source path must be set
	if r.Source == "" {
		t.Error("result.source is empty")
	}
	// content must be non-empty
	if r.Content == "" {
		t.Error("result.content is empty")
	}
	// lines.range must span at least one line
	if r.Lines.Range.Start < 1 {
		t.Errorf("lines.range.start = %d, want >= 1", r.Lines.Range.Start)
	}
	if r.Lines.Range.End < r.Lines.Range.Start {
		t.Errorf("lines.range.end %d < start %d", r.Lines.Range.End, r.Lines.Range.Start)
	}
	// lines.source must be within the chunk range
	if r.Lines.Source < r.Lines.Range.Start || r.Lines.Source > r.Lines.Range.End+1 {
		t.Errorf("lines.source %d outside range [%d, %d]", r.Lines.Source, r.Lines.Range.Start, r.Lines.Range.End)
	}
	// context.window must be non-zero
	if r.Context.Window.Start < 1 {
		t.Errorf("context.window.start = %d, want >= 1", r.Context.Window.Start)
	}
	if r.Context.Window.End < r.Lines.Source {
		t.Errorf("context.window.end %d < lines.source %d", r.Context.Window.End, r.Lines.Source)
	}
}

func TestToolSearchFindsDocumentsAfterFreshCorpusSync(t *testing.T) {
	root := t.TempDir()
	corpus := &appindex.EnrichedCorpus{
		Documents: []appindex.EnrichedDocument{
			{
				Path:       ".hawp/kit/fresh.md",
				Type:       "guide",
				Category:   "kit",
				FolderRole: "kit",
				Content:    "freshkitmarker is indexed from the kit corpus.",
			},
			{
				Path:       ".hawp/work/active/12345678/plan.md",
				Type:       "plan",
				Category:   "work",
				FolderRole: "work/active",
				Content:    "freshworkmarker is indexed from the work corpus.",
			},
		},
	}
	dbPath := filepath.Join(root, ".hawp", "db", "index.sqlite")
	if _, err := appindex.NewIngestService(dbPath).Sync(corpus); err != nil {
		t.Fatalf("sync fresh corpus: %v", err)
	}

	for _, tt := range []struct {
		query  string
		source string
	}{
		{query: "freshkitmarker", source: ".hawp/kit/fresh.md"},
		{query: "freshworkmarker", source: ".hawp/work/active/12345678/plan.md"},
	} {
		t.Run(tt.query, func(t *testing.T) {
			args, err := json.Marshal(map[string]any{"query": tt.query})
			must(t, err)
			response := toolSearch(args, root)
			result, ok := response.Result.(toolResult)
			if !ok {
				t.Fatalf("toolSearch result has type %T", response.Result)
			}
			if result.IsError || len(result.Content) == 0 {
				t.Fatalf("toolSearch returned error: %+v", result)
			}

			var search SearchResponse
			if err := json.Unmarshal([]byte(result.Content[0].Text), &search); err != nil {
				t.Fatalf("decode search response: %v", err)
			}
			if len(search.Results) != 1 || search.Results[0].Source != tt.source {
				t.Fatalf("search results = %+v, want only %s", search.Results, tt.source)
			}
		})
	}
}

// TestToolSearchNoIndex returns a tool error when DB is missing.
func TestToolSearchNoIndex(t *testing.T) {
	root := t.TempDir()
	args, _ := json.Marshal(map[string]any{"query": "anything"})
	resp := toolSearch(args, root)
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Error("expected IsError=true when no index exists")
	}
}

func TestToolSearchRejectsSymlinkedDatabaseAncestor(t *testing.T) {

	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".hawp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".hawp", "db")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	args, _ := json.Marshal(map[string]any{"query": "anything"})
	resp := toolSearch(args, root)
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Fatal("expected symlinked database ancestor to be rejected")
	}
	if len(res.Content) == 0 || !strings.Contains(res.Content[0].Text, "unsafe") {
		t.Fatalf("expected unsafe index-path error, got %#v", res.Content)
	}
	if _, err := os.Stat(filepath.Join(outside, "index.sqlite")); !os.IsNotExist(err) {
		t.Fatalf("search created database through symlink: %v", err)
	}
}

// TestToolSearchEmptyQueryErrors returns a tool error for blank query.
func TestToolSearchEmptyQueryErrors(t *testing.T) {
	root := t.TempDir()
	args, _ := json.Marshal(map[string]any{"query": ""})
	resp := toolSearch(args, root)
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Error("expected IsError=true for empty query")
	}
}

// TestToolSearchNoResults returns empty results array (not error) when no match.
func TestToolSearchNoResults(t *testing.T) {
	root := setupTestRepo(t)
	args, _ := json.Marshal(map[string]any{"query": "xyzzy_no_match_at_all"})
	resp := toolSearch(args, root)
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("unexpected error for no-match query: %s", res.Content[0].Text)
	}
	var sr SearchResponse
	if err := json.Unmarshal([]byte(res.Content[0].Text), &sr); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if sr.Results == nil {
		t.Error("results should be an empty array, not null")
	}
}

func TestToolWorkIntakeReturnsReadyStructuredJSON(t *testing.T) {
	root := setupTestRepo(t)

	response, err := runWorkIntake(context.Background(), root, "backlog alignment", "", 3, 2000, func() (appwork.RequestShaper, func(), error) {
		return testRequestShaper{}, func() {}, nil
	})
	if err != nil {
		t.Fatalf("runWorkIntake: %v", err)
	}
	if response.State != "ready_for_work_new" {
		t.Fatalf("state = %q, want ready_for_work_new", response.State)
	}
	if response.Draft == nil || response.Draft.Mission == "" {
		t.Fatal("expected shaped draft mission")
	}
	if response.Retrieval.ChunksUsed == 0 {
		t.Fatal("expected at least one retrieved chunk")
	}
	if response.TokenAccounting.ContextTokens == 0 {
		t.Fatal("expected context token accounting")
	}
	if response.TokenAccounting.ShapedTokens == 0 {
		t.Fatal("expected shaped token accounting")
	}
}

func TestToolWorkIntakeNoResultsNeedsUserInput(t *testing.T) {
	root := setupTestRepo(t)

	response, err := runWorkIntake(context.Background(), root, "xyzzy_no_match_at_all", "", 3, 2000, func() (appwork.RequestShaper, func(), error) {
		return testRequestShaper{}, func() {}, nil
	})
	if err != nil {
		t.Fatalf("runWorkIntake: %v", err)
	}
	if response.State != "needs_user_input" {
		t.Fatalf("state = %q, want needs_user_input", response.State)
	}
	if len(response.Questions) == 0 {
		t.Fatal("expected question for missing context")
	}
	if response.Retrieval.ChunksUsed != 0 {
		t.Fatalf("chunks used = %d, want 0", response.Retrieval.ChunksUsed)
	}
	if response.Draft != nil {
		t.Fatal("draft must be nil when state is needs_user_input")
	}
}

func TestToolWorkIntakeMissingIndexIsStructuredBlocker(t *testing.T) {
	root := t.TempDir()

	response, err := runWorkIntake(context.Background(), root, "anything", "", 3, 2000, func() (appwork.RequestShaper, func(), error) {
		return testRequestShaper{}, func() {}, nil
	})
	if err != nil {
		t.Fatalf("runWorkIntake should return structured missing-index response, got: %v", err)
	}
	if response.State != "blocked_missing_index" {
		t.Fatalf("state = %q, want blocked_missing_index", response.State)
	}
	if len(response.Warnings) == 0 ||
		(!strings.Contains(response.Warnings[0], "index not found") && !strings.Contains(response.Warnings[0], "no such table")) {
		t.Fatalf("expected index readiness warning, got %#v", response.Warnings)
	}
}

func TestToolWorkIntakeShapeFailureIsStructuredBlocker(t *testing.T) {
	root := setupTestRepo(t)

	response, err := runWorkIntake(context.Background(), root, "backlog alignment", "", 3, 2000, func() (appwork.RequestShaper, func(), error) {
		return failingRequestShaper{}, func() {}, nil
	})
	if err != nil {
		t.Fatalf("runWorkIntake should return structured shape-failure response, got: %v", err)
	}
	if response.State != "blocked_reshape_failed" {
		t.Fatalf("state = %q, want blocked_reshape_failed", response.State)
	}
	if response.Retrieval.ChunksUsed == 0 {
		t.Fatal("expected retrieval metadata to survive reshape failure")
	}
	if len(response.Warnings) == 0 || !strings.Contains(response.Warnings[0], "reshape failed") {
		t.Fatalf("expected reshape warning, got %#v", response.Warnings)
	}
}

func TestToolDefsIncludesWorkIntake(t *testing.T) {
	found := false
	for _, def := range toolDefs() {
		if def["name"] == "hawp_work_intake" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("toolDefs missing hawp_work_intake")
	}
}

// TestToolWorkNewCreatesItem verifies hawp_work_new returns a UUID and plan path.
func TestToolWorkNewCreatesItem(t *testing.T) {
	root := setupTestRepo(t)
	args, _ := json.Marshal(map[string]any{"title": "e2e test item", "type": "task"})
	resp := toolWorkNew(args, root)
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("toolWorkNew error: %s", res.Content[0].Text)
	}
	text := res.Content[0].Text
	if !strings.Contains(text, ".hawp/work/active/") {
		t.Errorf("expected work item path in response, got: %s", text)
	}
	if !strings.Contains(text, "Created work item") {
		t.Errorf("expected 'Created work item' in response, got: %s", text)
	}
}

// TestToolWorkNewMissingTitle returns a tool error.
func TestToolWorkNewMissingTitle(t *testing.T) {
	root := t.TempDir()
	args, _ := json.Marshal(map[string]any{})
	resp := toolWorkNew(args, root)
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Error("expected error for missing title")
	}
}

// TestToolUsageDisabled returns a helpful message when logging is off.
func TestToolUsageDisabled(t *testing.T) {
	// Point HOME at a temp dir with no usage config → logging disabled by default.
	t.Setenv("HOME", t.TempDir())
	resp := toolUsage(nil)
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("expected non-error response: %s", res.Content[0].Text)
	}
	if !strings.Contains(res.Content[0].Text, "disabled") {
		t.Errorf("expected 'disabled' in response, got: %s", res.Content[0].Text)
	}
}

// TestToolUsageTotals returns totals when logging is enabled.
func TestToolUsageTotals(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	// Enable logging by writing the config directly.
	h := resolveTestHome(t, home)
	if err := usageinfra.SaveConfig(h.UsageConfigFile, usage.Config{Enabled: true}); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	resp := toolUsage(nil)
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("expected non-error: %s", res.Content[0].Text)
	}
	if res.Content[0].Text == "" {
		t.Error("expected non-empty totals response")
	}
}

// TestToolWorkReshapeRejectsEmptyInput confirms the handler validates args.
func TestToolWorkReshapeRejectsEmptyInput(t *testing.T) {
	args, _ := json.Marshal(map[string]any{"input": ""})
	resp := toolWorkReshape(args, t.TempDir())
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Fatal("expected error response for empty input")
	}
}

// TestToolWorkReshapeRejectsUnknownBackend confirms backend validation.
func TestToolWorkReshapeRejectsUnknownBackend(t *testing.T) {
	args, _ := json.Marshal(map[string]any{"input": "some request", "backend": "unknown"})
	resp := toolWorkReshape(args, t.TempDir())
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Fatal("expected error for unknown backend")
	}
}

// TestToolWorkReshapeShaperUnavailableReturnsError confirms that a missing
// local model backend surfaces as an error, not a panic or empty response.
func TestToolWorkReshapeShaperUnavailableReturnsError(t *testing.T) {
	// Point at a port that is guaranteed to refuse connections.
	args, _ := json.Marshal(map[string]any{
		"input":   "shape this request",
		"backend": "ollama",
		"url":     "http://127.0.0.1:1",
	})
	resp := toolWorkReshape(args, t.TempDir())
	res := resp.Result.(toolResult)
	if !res.IsError {
		t.Fatal("expected error when shaper backend is unavailable")
	}
}

// TestToolUsageReport returns full Markdown report when report:true.
func TestToolUsageReport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	h := resolveTestHome(t, home)
	if err := usageinfra.SaveConfig(h.UsageConfigFile, usage.Config{Enabled: true}); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	args, _ := json.Marshal(map[string]any{"report": true})
	resp := toolUsage(args)
	res := resp.Result.(toolResult)
	if res.IsError {
		t.Fatalf("expected non-error: %s", res.Content[0].Text)
	}
	if res.Content[0].Text == "" {
		t.Error("expected non-empty report response")
	}
}

func TestIntakeFocusedRetrievalKeepsOriginalInput(t *testing.T) {
	root := setupTestRepo(t)
	input := "Please investigate the provider setup in b152c56c without writing anything."
	for _, tc := range []struct{ input, query, want string }{
		{input, "", "b152c56c"},
		{input + " In B152C56C, focus only on setup.", "", "b152c56c"},
		{input, "backlog alignment", "backlog alignment"},
	} {
		r, err := runWorkIntake(context.Background(), root, tc.input, tc.query, 3, 2000, func() (appwork.RequestShaper, func(), error) {
			return testRequestShaper{}, func() {}, nil
		})
		if err != nil || r.Draft == nil || r.Draft.Input != tc.input || r.Retrieval.Query != tc.want {
			t.Fatalf("intake: %+v, %v", r, err)
		}
	}
	for _, tc := range []struct{ input, query string }{{input, "absentquery"}, {input + " or 12345678", ""}, {input + " Compare B152C56C with 12345678.", ""}} {
		r, err := runWorkIntake(context.Background(), root, tc.input, tc.query, 3, 2000, nil)
		if err != nil || r.State != "needs_user_input" {
			t.Fatalf("unexpected fallback: %+v, %v", r, err)
		}
	}
}
