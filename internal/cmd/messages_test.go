package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/dedene/frontapp-cli/internal/api"
)

func TestMsgSendUploadsAttachments(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	attachmentPath := filepath.Join(t.TempDir(), "quote.txt")
	if err := os.WriteFile(attachmentPath, []byte("pricing details"), 0o600); err != nil {
		t.Fatalf("write attachment: %v", err)
	}

	var (
		gotPath        string
		gotContentType string
		gotValues      map[string][]string
		gotFilename    string
		gotAttachment  string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")

		if err := r.ParseMultipartForm(32 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}

		gotValues = r.MultipartForm.Value

		files := r.MultipartForm.File["attachments[]"]
		if len(files) != 1 {
			t.Fatalf("expected one uploaded attachment, got %d", len(files))
		}

		gotFilename = files[0].Filename

		f, err := files[0].Open()
		if err != nil {
			t.Fatalf("open uploaded attachment: %v", err)
		}
		defer f.Close()

		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatalf("read uploaded attachment: %v", err)
		}

		gotAttachment = string(data)

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"msg_123"}`)
	}))
	defer srv.Close()

	old := newClientFromAuth
	newClientFromAuth = func(_, _ string) (*api.Client, error) {
		return api.NewClientWithBaseURL(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token"}), srv.URL), nil
	}
	t.Cleanup(func() { newClientFromAuth = old })

	restoreStdout := captureFile(t, &os.Stdout)

	cmd := MsgSendCmd{
		Channel:    "cha_123",
		To:         "user@example.com",
		Subject:    "Hello",
		Body:       "Message body",
		Attachment: []string{attachmentPath},
	}

	if err := cmd.Run(&RootFlags{Account: "test@example.com"}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	stdout := restoreStdout()

	if gotPath != "/channels/cha_123/messages" {
		t.Fatalf("expected message send path, got %s", gotPath)
	}

	if !strings.HasPrefix(gotContentType, "multipart/form-data;") {
		t.Fatalf("expected multipart content type, got %q", gotContentType)
	}

	if gotValues["body"][0] != "Message body" {
		t.Fatalf("expected body field, got %#v", gotValues["body"])
	}

	if gotValues["subject"][0] != "Hello" {
		t.Fatalf("expected subject field, got %#v", gotValues["subject"])
	}

	if gotValues["to[]"][0] != "user@example.com" {
		t.Fatalf("expected to[] recipient, got %#v", gotValues["to[]"])
	}

	if gotFilename != "quote.txt" {
		t.Fatalf("expected uploaded filename quote.txt, got %q", gotFilename)
	}

	if gotAttachment != "pricing details" {
		t.Fatalf("expected uploaded attachment contents, got %q", gotAttachment)
	}

	if !strings.Contains(stdout, "Message sent successfully") {
		t.Fatalf("expected success output, got %q", stdout)
	}
}

func TestMsgReplyUploadsAttachments(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	attachmentPath := filepath.Join(t.TempDir(), "reply.pdf")
	if err := os.WriteFile(attachmentPath, []byte("pdf bytes"), 0o600); err != nil {
		t.Fatalf("write attachment: %v", err)
	}

	var (
		gotPath        string
		gotContentType string
		gotValues      map[string][]string
		gotFilename    string
		gotAttachment  string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")

		if err := r.ParseMultipartForm(32 << 20); err != nil {
			t.Fatalf("parse multipart form: %v", err)
		}

		gotValues = r.MultipartForm.Value

		files := r.MultipartForm.File["attachments[]"]
		if len(files) != 1 {
			t.Fatalf("expected one uploaded attachment, got %d", len(files))
		}

		gotFilename = files[0].Filename

		f, err := files[0].Open()
		if err != nil {
			t.Fatalf("open uploaded attachment: %v", err)
		}
		defer f.Close()

		data, err := io.ReadAll(f)
		if err != nil {
			t.Fatalf("read uploaded attachment: %v", err)
		}

		gotAttachment = string(data)

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"msg_reply_123"}`)
	}))
	defer srv.Close()

	old := newClientFromAuth
	newClientFromAuth = func(_, _ string) (*api.Client, error) {
		return api.NewClientWithBaseURL(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token"}), srv.URL), nil
	}
	t.Cleanup(func() { newClientFromAuth = old })

	restoreStdout := captureFile(t, &os.Stdout)

	cmd := MsgReplyCmd{
		ConvID:     "cnv_123",
		Body:       "Reply body",
		InReplyTo:  "msg_anchor",
		Attachment: []string{attachmentPath},
	}

	if err := cmd.Run(&RootFlags{Account: "test@example.com"}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	stdout := restoreStdout()

	if gotPath != "/conversations/cnv_123/messages" {
		t.Fatalf("expected message reply path, got %s", gotPath)
	}

	if !strings.HasPrefix(gotContentType, "multipart/form-data;") {
		t.Fatalf("expected multipart content type, got %q", gotContentType)
	}

	if gotValues["body"][0] != "Reply body" {
		t.Fatalf("expected body field, got %#v", gotValues["body"])
	}

	if gotValues["type"][0] != "reply" {
		t.Fatalf("expected type field, got %#v", gotValues["type"])
	}

	if gotValues["in_reply_to_message_id"][0] != "msg_anchor" {
		t.Fatalf("expected in-reply-to field, got %#v", gotValues["in_reply_to_message_id"])
	}

	if gotFilename != "reply.pdf" {
		t.Fatalf("expected uploaded filename reply.pdf, got %q", gotFilename)
	}

	if gotAttachment != "pdf bytes" {
		t.Fatalf("expected uploaded attachment contents, got %q", gotAttachment)
	}

	if !strings.Contains(stdout, "Reply sent successfully") {
		t.Fatalf("expected success output, got %q", stdout)
	}
}

func TestMsgSendWithoutAttachmentsUsesJSON(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	var (
		gotContentType string
		gotBody        map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")

		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"msg_123"}`)
	}))
	defer srv.Close()

	old := newClientFromAuth
	newClientFromAuth = func(_, _ string) (*api.Client, error) {
		return api.NewClientWithBaseURL(oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "token"}), srv.URL), nil
	}
	t.Cleanup(func() { newClientFromAuth = old })

	restoreStdout := captureFile(t, &os.Stdout)

	cmd := MsgSendCmd{
		Channel: "cha_123",
		To:      "user@example.com",
		Body:    "Message body",
	}

	if err := cmd.Run(&RootFlags{Account: "test@example.com"}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	_ = restoreStdout()

	if gotContentType != "application/json" {
		t.Fatalf("expected json content type without attachments, got %q", gotContentType)
	}

	if gotBody["body"] != "Message body" {
		t.Fatalf("expected body in json payload, got %#v", gotBody["body"])
	}
}
