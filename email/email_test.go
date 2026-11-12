package email

import (
	"os"
	"strings"
	"testing"
)

func TestJoin(t *testing.T) {
	if got := join([]string{"a@b.com", "c@d.com"}); got != "a@b.com, c@d.com" {
		t.Fatalf("join failed: %s", got)
	}
}

func TestBuildMessage_TextAndHTML(t *testing.T) {
	client := NewClient("smtp.gmail.com", "587", "user", "pass", "from@test.com")
	msg := Message{
		To:       []string{"to@test.com"},
		Subject:  "Test",
		BodyText: "hello text",
		BodyHTML: "<h1>hello html</h1>",
	}

	body, recipients, err := client.BuildMessage(msg)
	if err != nil {
		t.Fatal(err)
	}

	if len(recipients) != 1 {
		t.Fatalf("expected 1 recipient, got %d", len(recipients))
	}

	bodyStr := string(body)
	if !strings.Contains(bodyStr, "hello text") {
		t.Error("missing text body")
	}
	if !strings.Contains(bodyStr, "hello html") {
		t.Error("missing html body")
	}
	if !strings.Contains(bodyStr, "Subject: Test") {
		t.Error("missing subject")
	}
}

func TestBuildMessage_WithAttachment(t *testing.T) {
	// create temp file
	tmp, _ := os.CreateTemp("", "report-*.pdf")
	tmp.WriteString("fake pdf content")
	tmp.Close()
	defer os.Remove(tmp.Name())

	client := NewClient("smtp.gmail.com", "587", "user", "pass", "from@test.com")
	msg := Message{
		To:          []string{"to@test.com"},
		Subject:     "With attachment",
		BodyHTML:    "<p>see attached</p>",
		Attachments: []string{tmp.Name()},
	}

	body, _, err := client.BuildMessage(msg)
	if err != nil {
		t.Fatal(err)
	}

	bodyStr := string(body)
	if !strings.Contains(bodyStr, "Content-Disposition: attachment") {
		t.Error("attachment header missing")
	}
	// base64 of "fake pdf content" is ZmFrZSBwZGYgY29udGVudA==
	if !strings.Contains(bodyStr, "ZmFrZSBwZGYgY29udGVudA") {
		t.Error("attachment content not base64 encoded")
	}
}

func TestBuildMessage_MissingAttachment(t *testing.T) {
	client := NewClient("smtp.gmail.com", "587", "user", "pass", "from@test.com")
	msg := Message{
		To:          []string{"to@test.com"},
		Subject:     "fail",
		Attachments: []string{"/non/existent/file.pdf"},
	}

	_, _, err := client.BuildMessage(msg)
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestBuildMessage_Cc(t *testing.T) {
	client := NewClient("smtp.gmail.com", "587", "user", "pass", "from@test.com")
	msg := Message{
		To:       []string{"to@test.com"},
		Cc:       []string{"cc@test.com"},
		Subject:  "cc test",
		BodyText: "hi",
	}

	body, recipients, err := client.BuildMessage(msg)
	if err != nil {
		t.Fatal(err)
	}

	if len(recipients) != 2 {
		t.Fatalf("expected 2 recipients (to+cc), got %d", len(recipients))
	}

	if !strings.Contains(string(body), "Cc: cc@test.com") {
		t.Error("Cc header missing")
	}
}
