package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/oauth2"
)

type sequenceTokenSource struct {
	mu    sync.Mutex
	count int
}

func (s *sequenceTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.count++

	token := "token1"
	if s.count > 1 {
		token = "token2"
	}

	return &oauth2.Token{AccessToken: token}, nil
}

func TestClientRetriesOn401(t *testing.T) {
	var requests int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++

		auth := r.Header.Get("Authorization")
		if auth == "Bearer token1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"me"}`))
	}))
	defer srv.Close()

	ts := &sequenceTokenSource{}
	client := NewClientWithBaseURL(ts, srv.URL)

	var out map[string]any
	if err := client.Get(context.Background(), "/me", &out); err != nil {
		t.Fatalf("Get: %v", err)
	}

	if requests != 2 {
		t.Fatalf("expected 2 requests, got %d", requests)
	}
}

func TestClientPostMultipartEncodesFieldsAndFiles(t *testing.T) {
	dir := t.TempDir()
	attachmentPath := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(attachmentPath, []byte("hello from frontcli"), 0o600); err != nil {
		t.Fatalf("write attachment: %v", err)
	}

	var (
		gotMethod      string
		gotContentType string
		gotValues      map[string][]string
		gotFilename    string
		gotFileBody    string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")

		if err := r.ParseMultipartForm(32 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}

		gotValues = r.MultipartForm.Value

		files := r.MultipartForm.File["attachments[]"]
		if len(files) != 1 {
			t.Fatalf("expected one attachment, got %d", len(files))
		}

		gotFilename = files[0].Filename

		f, err := files[0].Open()
		if err != nil {
			t.Fatalf("open uploaded file: %v", err)
		}
		defer f.Close()

		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatalf("read uploaded file: %v", err)
		}

		gotFileBody = string(data)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	client := NewClientWithBaseURL(
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token"}),
		srv.URL,
	)

	var out map[string]any
	err := client.PostMultipart(context.Background(), "/messages", map[string]any{
		"author_id":                    "tea_123",
		"body":                         "<p>Hello</p>",
		"should_add_default_signature": true,
		"to":                           []string{"a@example.com", "b@example.com"},
	}, []MultipartFile{{
		FieldName: "attachments[]",
		Path:      attachmentPath,
	}}, &out)
	if err != nil {
		t.Fatalf("PostMultipart: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Fatalf("expected POST, got %s", gotMethod)
	}

	if !strings.HasPrefix(gotContentType, "multipart/form-data;") {
		t.Fatalf("expected multipart content type, got %q", gotContentType)
	}

	if gotValues["author_id"][0] != "tea_123" {
		t.Fatalf("expected author_id, got %#v", gotValues["author_id"])
	}

	if gotValues["body"][0] != "<p>Hello</p>" {
		t.Fatalf("expected body, got %#v", gotValues["body"])
	}

	if gotValues["should_add_default_signature"][0] != "true" {
		t.Fatalf("expected boolean field, got %#v", gotValues["should_add_default_signature"])
	}

	if len(gotValues["to[]"]) != 2 || gotValues["to[]"][0] != "a@example.com" || gotValues["to[]"][1] != "b@example.com" {
		t.Fatalf("expected repeated to[] values, got %#v", gotValues["to[]"])
	}

	if gotFilename != "hello.txt" {
		t.Fatalf("expected uploaded filename hello.txt, got %q", gotFilename)
	}

	if gotFileBody != "hello from frontcli" {
		t.Fatalf("expected uploaded file contents, got %q", gotFileBody)
	}

	if out["ok"] != true {
		t.Fatalf("expected decoded response, got %#v", out)
	}
}
