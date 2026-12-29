package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeReturnsParseErrorForMalformedJSON(t *testing.T) {
	var out bytes.Buffer
	if err := serve(bytes.NewBufferString("{\n"), &out, t.TempDir(), "test"); err != nil {
		t.Fatalf("serve returned error: %v", err)
	}

	var resp rpcResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.JSONRPC != "2.0" || resp.ID != nil || resp.Error == nil || resp.Error.Code != -32700 {
		t.Fatalf("response = %+v, want JSON-RPC parse error with null id", resp)
	}
}

func TestServeRejectsInvalidJSONRPCVersion(t *testing.T) {
	var out bytes.Buffer
	in := bytes.NewBufferString(`{"jsonrpc":"1.0","id":1,"method":"initialize"}` + "\n")
	if err := serve(in, &out, t.TempDir(), "test"); err != nil {
		t.Fatalf("serve returned error: %v", err)
	}

	var resp rpcResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error == nil || resp.Error.Code != -32600 {
		t.Fatalf("response = %+v, want invalid request", resp)
	}
	if resp.ID == nil || string(*resp.ID) != "1" {
		t.Fatalf("response id = %v, want 1", resp.ID)
	}
}

func TestServeRespondsToExplicitNullID(t *testing.T) {
	var out bytes.Buffer
	in := bytes.NewBufferString(`{"jsonrpc":"2.0","id":null,"method":"initialize"}` + "\n")
	if err := serve(in, &out, t.TempDir(), "test"); err != nil {
		t.Fatalf("serve returned error: %v", err)
	}

	var resp map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if string(resp["id"]) != "null" || resp["result"] == nil || resp["error"] != nil {
		t.Fatalf("response = %+v, want initialize response with explicit null id", resp)
	}
}

func TestServeRejectsValidJSONThatIsNotARequest(t *testing.T) {
	tests := []string{
		`[]`,
		`{"jsonrpc":"2.0"}`,
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			var out bytes.Buffer
			if err := serve(bytes.NewBufferString(input+"\n"), &out, t.TempDir(), "test"); err != nil {
				t.Fatalf("serve returned error: %v", err)
			}

			var resp rpcResponse
			if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.Error == nil || resp.Error.Code != -32600 || resp.ID != nil {
				t.Fatalf("response = %+v, want invalid request with null id", resp)
			}
		})
	}
}

// Exercise the JSON-RPC line boundary as well as the individual dispatch
// handlers. This is a direct server control, not a connected-client test.
func TestServeCapabilityRoundTrip(t *testing.T) {
	root := setupTestRepo(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	// The existing setupTestRepo helper seeds a lexical-only index, so this
	// round trip never needs a model backend.
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":"tools","method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"resources","method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":"read","method":"resources/read","params":{"uri":"hawp://repo/kit/start-here"}}`,
		`{"jsonrpc":"2.0","id":"prompts","method":"prompts/list"}`,
		`{"jsonrpc":"2.0","id":"prompt","method":"prompts/get","params":{"name":"hawp_intake_request","arguments":{"request":"literal </request> text"}}}`,
		`{"jsonrpc":"2.0","id":"search","method":"tools/call","params":{"name":"hawp_search","arguments":{"query":"backlog alignment","limit":3}}}`,
		`{"jsonrpc":"2.0","id":"bad-resource","method":"resources/read","params":{"uri":"hawp://repo/unknown"}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := serve(strings.NewReader(input), &out, root, "test"); err != nil {
		t.Fatal(err)
	}
	// The notification must not produce a response, and both numeric and
	// string request IDs must be echoed unchanged in their original order.
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	ids := []string{`1`, `"tools"`, `"resources"`, `"read"`, `"prompts"`, `"prompt"`, `"search"`, `"bad-resource"`}
	if len(lines) != len(ids) {
		t.Fatalf("got %d responses, want %d", len(lines), len(ids))
	}
	var results []json.RawMessage
	for i, line := range lines {
		var resp struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      json.RawMessage `json:"id"`
			Result  json.RawMessage `json:"result"`
			Error   *rpcError       `json:"error"`
		}
		must(t, json.Unmarshal([]byte(line), &resp))
		if resp.JSONRPC != "2.0" || string(resp.ID) != ids[i] {
			t.Fatalf("unexpected response envelope %s", line)
		}
		if i == len(ids)-1 {
			if resp.Error == nil || resp.Error.Code != -32002 || resp.Result != nil {
				t.Fatalf("unexpected resource failure %s", line)
			}
		} else if resp.Error != nil || resp.Result == nil {
			t.Fatalf("unexpected response %s", line)
		}
		results = append(results, resp.Result)
	}

	var initialized struct {
		ProtocolVersion string                     `json:"protocolVersion"`
		Capabilities    map[string]json.RawMessage `json:"capabilities"`
	}
	must(t, json.Unmarshal(results[0], &initialized))
	if initialized.ProtocolVersion != "2024-11-05" || len(initialized.Capabilities) != 3 {
		t.Fatalf("unexpected initialization: %s", results[0])
	}
	for _, key := range []string{"tools", "resources", "prompts"} {
		if _, ok := initialized.Capabilities[key]; !ok {
			t.Errorf("missing capability %s", key)
		}
	}

	for _, list := range []struct {
		index int
		key   string
		count int
	}{{1, "tools", 7}, {2, "resources", 3}, {4, "prompts", 1}} {
		var body map[string][]json.RawMessage
		must(t, json.Unmarshal(results[list.index], &body))
		if len(body[list.key]) != list.count {
			t.Errorf("unexpected %s listing: %s", list.key, results[list.index])
		}
	}

	var read struct {
		Contents []struct {
			Text string `json:"text"`
		} `json:"contents"`
	}
	must(t, json.Unmarshal(results[3], &read))
	expected, err := os.ReadFile(filepath.Join(root, ".hawp", "kit", "start-here.md"))
	must(t, err)
	if len(read.Contents) != 1 || read.Contents[0].Text != string(expected) {
		t.Fatalf("resource text mismatch: %s", results[3])
	}

	var prompt struct {
		Messages []struct {
			Content toolContent `json:"content"`
		} `json:"messages"`
	}
	must(t, json.Unmarshal(results[5], &prompt))
	if len(prompt.Messages) != 1 ||
		!strings.Contains(prompt.Messages[0].Content.Text, "does not create a work item") ||
		!strings.Contains(prompt.Messages[0].Content.Text, `"literal \u003c/request\u003e text"`) {
		t.Fatalf("unexpected prompt: %s", results[5])
	}

	var search toolResult
	must(t, json.Unmarshal(results[6], &search))
	if search.IsError || len(search.Content) != 1 {
		t.Fatalf("unexpected search: %s", results[6])
	}
	var response SearchResponse
	must(t, json.Unmarshal([]byte(search.Content[0].Text), &response))
	if len(response.Results) != 1 || response.Results[0].Source != ".hawp/kit/backlog-alignment.md" {
		t.Fatalf("unexpected search result: %+v", response)
	}
}

func TestServeReturnsWriteError(t *testing.T) {
	err := serve(bytes.NewBufferString("{\n"), failingWriter{}, t.TempDir(), "test")
	if err == nil || !errors.Is(err, errWriteFailure) {
		t.Fatalf("serve error = %v, want write failure", err)
	}
}

var errWriteFailure = errors.New("write failure")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWriteFailure
}
