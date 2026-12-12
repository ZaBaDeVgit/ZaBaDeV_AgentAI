package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type guiFakeModel struct{ path string }

func (m guiFakeModel) Name() string { return "fake/test" }
func (m guiFakeModel) Stream(_ context.Context, r Request, _ func(string)) (*Response, error) {
	if r.Messages[len(r.Messages)-1].Role == "user" {
		return &Response{ToolCalls: []ToolCall{{ID: "1", Name: "write_file", Arguments: map[string]any{"path": m.path, "content": "unsafe"}}}}, nil
	}
	return &Response{Text: "done"}, nil
}
func TestGUIRejectsUnauthorizedAndCrossOrigin(t *testing.T) {
	s := &guiServer{host: "127.0.0.1:1234", token: "secret", model: guiFakeModel{}}
	for _, tc := range []struct {
		host, origin, token string
		code                int
	}{
		{"evil.test", "", "secret", 403}, {"127.0.0.1:1234", "http://evil.test", "secret", 403}, {"127.0.0.1:1234", "", "bad", 403}, {"127.0.0.1:1234", "", "secret", 200},
	} {
		r := httptest.NewRequest("GET", "http://"+tc.host+"/api/status", nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-ZaBaDeV-Token", tc.token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Errorf("%+v: %d", tc, w.Code)
		}
	}
}
func TestGUIApprovalDenial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	s := &guiServer{token: "secret", model: guiFakeModel{path: path}, messages: []Message{{Role: "system", Content: "test"}}}
	server := httptest.NewServer(s)
	defer server.Close()
	s.host = strings.TrimPrefix(server.URL, "http://")
	// Read streaming response until the approval is available, then deny it.
	req, _ := http.NewRequest("POST", server.URL+"/api/chat", strings.NewReader(`{"text":"hello"}`))
	req.Header.Set("X-ZaBaDeV-Token", "secret")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	buf := make([]byte, 4096)
	n, err := resp.Body.Read(buf)
	if err != nil || !strings.Contains(string(buf[:n]), "approval") {
		t.Fatalf("approval: %s %v", buf[:n], err)
	}
	body, _ := json.Marshal(map[string]bool{"allow": false})
	approval, _ := http.NewRequest("POST", server.URL+"/api/approval", bytes.NewReader(body))
	approval.Header.Set("X-ZaBaDeV-Token", "secret")
	result, err := client.Do(approval)
	if err != nil {
		t.Fatal(err)
	}
	result.Body.Close()
	if result.StatusCode != 204 {
		t.Fatal(result.Status)
	}
	var all strings.Builder
	all.Write(buf[:n])
	for {
		n, e := resp.Body.Read(buf)
		all.Write(buf[:n])
		if e != nil {
			break
		}
	}
	if !strings.Contains(all.String(), "Denied by user") || !strings.Contains(all.String(), "event: done") {
		t.Fatal(all.String())
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal(fmt.Sprintf("file should not exist: %v", err))
	}
}
