package jira

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestGetIssueAttachments(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/3/issue/TEST-1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("fields") != "attachment" {
			t.Errorf("expected fields=attachment query param")
		}

		user, pass, ok := r.BasicAuth()
		if !ok || user != "test@example.com" || pass != "test-token" {
			t.Errorf("unexpected auth: %s / %s", user, pass)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"fields": {
				"attachment": [
					{
						"id": "10001",
						"filename": "screenshot.png",
						"size": 12345,
						"author": {"displayName": "Jane Doe"},
						"created": "2026-03-15T10:00:00.000+0000",
						"content": "https://jira.example.com/attachments/10001"
					}
				]
			}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test@example.com", "test-token")
	attachments, err := client.GetIssueAttachments("TEST-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(attachments))
	}
	a := attachments[0]
	if a.ID != "10001" {
		t.Errorf("expected ID 10001, got %s", a.ID)
	}
	if a.Filename != "screenshot.png" {
		t.Errorf("expected filename screenshot.png, got %s", a.Filename)
	}
	if a.Size != 12345 {
		t.Errorf("expected size 12345, got %d", a.Size)
	}
	if a.Author != "Jane Doe" {
		t.Errorf("expected author Jane Doe, got %s", a.Author)
	}
	if a.Content != "https://jira.example.com/attachments/10001" {
		t.Errorf("expected content URL, got %s", a.Content)
	}
}

func TestGetIssueAttachments_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test@example.com", "test-token")
	_, err := client.GetIssueAttachments("NOPE-999")
	if err == nil {
		t.Fatal("expected error for 404")
	}
	expected := `issue NOPE-999 not found`
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestGetIssueAttachments_AuthFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test@example.com", "bad-token")
	_, err := client.GetIssueAttachments("TEST-1")
	if err == nil {
		t.Fatal("expected error for 401")
	}
	expected := `authentication failed -- check your credentials`
	if err.Error() != expected {
		t.Errorf("expected %q, got %q", expected, err.Error())
	}
}

func TestDownloadAttachment(t *testing.T) {
	fileContent := "fake image data here"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "test@example.com" || pass != "test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(fileContent))
	}))
	defer server.Close()

	client := NewClient("https://unused.example.com", "test@example.com", "test-token")

	destPath := t.TempDir() + "/downloaded.png"
	attachment := Attachment{
		ID:       "10001",
		Filename: "screenshot.png",
		Content:  server.URL + "/attachments/10001",
	}

	err := client.DownloadAttachment(attachment, destPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}
	if string(data) != fileContent {
		t.Errorf("expected %q, got %q", fileContent, string(data))
	}
}
