package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelReferences(t *testing.T) {
	for _, tc := range []struct {
		ref, provider, name string
		invalid             bool
	}{
		{"qwen:7b", "ollama", "qwen:7b", false}, {"openrouter/a/b", "openrouter", "a/b", false}, {"/x", "", "", true}, {"ollama/", "", "", true}, {"", "", "", true},
	} {
		p, n, err := ParseModelRef(tc.ref)
		if (err != nil) != tc.invalid || p != tc.provider || n != tc.name {
			t.Errorf("%q: %q %q %v", tc.ref, p, n, err)
		}
	}
}

func TestOllamaStreamAndToolName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ollamaChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		if r.URL.Path != "/api/chat" || len(req.Messages) != 1 || req.Messages[0].ToolName != "read_file" {
			t.Errorf("unexpected request: %+v", req)
		}
		fmt.Fprintln(w, `{"message":{"content":"hola"},"done":false}`)
		fmt.Fprintln(w, `{"message":{"tool_calls":[{"function":{"name":"read_file","arguments":{"path":"a"}}}]},"done":true}`)
	}))
	defer server.Close()
	m := ollamaModel{name: "test", baseURL: server.URL}
	var streamed strings.Builder
	response, err := m.Stream(context.Background(), Request{Messages: []Message{{Role: "tool", ToolName: "read_file"}}}, func(s string) { streamed.WriteString(s) })
	if err != nil || response.Text != "hola" || streamed.String() != "hola" || len(response.ToolCalls) != 1 || response.ToolCalls[0].Name != "read_file" {
		t.Fatalf("response: %+v, %v", response, err)
	}
}

func TestOllamaRejectsIncompleteStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, `{"message":{"content":"partial"}}`) }))
	defer server.Close()
	_, err := (&ollamaModel{name: "test", baseURL: server.URL}).Stream(context.Background(), Request{}, nil)
	if err == nil {
		t.Fatal("expected incomplete stream error")
	}
}

func TestOpenAIStreamToolFragments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call-1","function":{"name":"read_file","arguments":"{\"path\":"}}]}}]}`)
		fmt.Fprintln(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"a\"}"}}]}}]}`)
		fmt.Fprintln(w, "data: [DONE]")
	}))
	defer server.Close()
	m := openAICompatModel{provider: "custom", name: "test", baseURL: server.URL}
	resp, err := m.Stream(context.Background(), Request{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls) != 1 || resp.ToolCalls[0].Arguments["path"] != "a" {
		t.Fatalf("%+v", resp)
	}
}

func TestFileTools(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	call := ToolCall{Name: "write_file", Arguments: map[string]any{"path": path, "content": "hello"}}
	if got := executeTool(context.Background(), call); got != "File written." {
		t.Fatal(got)
	}
	if got := executeTool(context.Background(), ToolCall{Name: "read_file", Arguments: map[string]any{"path": path}}); got != "hello" {
		t.Fatal(got)
	}
	if err := os.WriteFile(path, make([]byte, maxFile+1), 0600); err != nil {
		t.Fatal(err)
	}
	if got := executeTool(context.Background(), ToolCall{Name: "read_file", Arguments: map[string]any{"path": path}}); !strings.Contains(got, "exceeds") {
		t.Fatal(got)
	}
}

func TestRunRequiresApproval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "must-not-exist")
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests == 1 {
			fmt.Fprintf(w, `{"message":{"tool_calls":[{"function":{"name":"write_file","arguments":{"path":%q,"content":"bad"}}}]},"done":true}`+"\n", path)
		} else {
			var req ollamaChatRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				return
			}
			if got := req.Messages[len(req.Messages)-1].Content; got != "Denied by user." {
				t.Errorf("got tool result %q", got)
			}
			fmt.Fprintln(w, `{"message":{"content":"Entendido"},"done":true}`)
		}
	}))
	defer server.Close()
	t.Setenv("OLLAMA_HOST", server.URL)
	var output strings.Builder
	if err := Run(context.Background(), nil, strings.NewReader("hola\nn\n/exit\n"), &output); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("unapproved file exists: %v", err)
	}
	if requests != 2 {
		t.Fatalf("got %d requests", requests)
	}
}
