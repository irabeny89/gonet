// Package email provides a lightweight, stdlib-only SMTP client for sending
// transactional emails.
//
// It is intentionally dependency-free (uses only net/smtp, mime/multipart)
// and supports plain text, HTML, CC, and file attachments (e.g. PDF/Excel month-end reports).
//
// The package builds a MIME multipart/mixed message and sends it via SMTP.
// It is designed to be used in a fire-and-forget goroutine after an HTTP
// response, so the caller should handle its own context and logging.
//
// Basic usage:
//
//	client := email.NewClient("smtp.gmail.com", "587", "user@gmail.com", "app-password", "monthend@company.com")
//
//	err := client.Send(email.Message{
//	To: []string{"boss@company.com"},
//	Subject: "Month-end closed",
//	BodyHTML: "<h1>Month-end closed</h1><p>Report attached</p>",
//	BodyText: "Month-end closed - see attached",
//	Attachments: []string{"/tmp/report.pdf"},
//	})
//
// For background sending (recommended for HTTP handlers):
//
//	go func() {
//	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
//	defer cancel()
//	_ = client.SendWithContext(ctx, msg) // if you add WithContext wrapper
//	}()
//
// For Gmail, use an App Password, not your regular password.
package email

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"mime/multipart"
	"net/smtp"
	"net/textproto"
	"os"
	"path/filepath"
)

// Client holds the SMTP configuration for sending emails.
//
// Host and Port should point to your SMTP server, e.g. "smtp.gmail.com" and "587".
// Username/Password are used for PLAIN auth. From is the envelope sender and
// the From header visible to recipients.
type Client struct {
	// Host is the SMTP host without port, e.g. "smtp.gmail.com".
	Host string
	// Port is the SMTP port, e.g. "587" for STARTTLS.
	Port string
	// Username for SMTP PLAIN auth, usually your email address.
	Username string
	// Password for SMTP auth - use an App Password for Gmail.
	Password string
	// From is the sender address used in both envelope and header.
	From string
}

// Message represents a single email to be sent.
//
// At least one of BodyText or BodyHTML should be set. Attachments are
// local file paths that will be read and base64-encoded at send time.
type Message struct {
	// To is the list of primary recipients.
	To []string
	// Cc is the optional list of CC recipients. They will be added to SMTP recipients and Cc header.
	Cc []string
	// Subject is the email subject line.
	Subject string
	// BodyHTML is the HTML version of the body. Optional but recommended.
	BodyHTML string
	// BodyText is the plain-text fallback. Optional but improves deliverability.
	BodyText string
	// Attachments is a list of file paths to attach. Files must exist at Send time.
	Attachments []string
}

// NewClient creates a new email Client with the given SMTP credentials.
//
// Example:
//
//	client := email.NewClient("smtp.gmail.com", "587", "you@gmail.com", "app-pass", "noreply@company.com")
func NewClient(host, port, username, password, from string) *Client {
	return &Client{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

// BuildMessage builds the raw MIME message without sending it.
//
// It reads attachment files from disk and returns the full RFC 822 message
// bytes and the final recipient list (To + Cc). This method is exported
// for testing and for custom SMTP transports.
//
// It returns an error if any attachment cannot be read.
func (c *Client) BuildMessage(msg Message) ([]byte, []string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	headers := map[string]string{
		"From":         c.From,
		"To":           join(msg.To),
		"Subject":      msg.Subject,
		"MIME-Version": "1.0",
		"Content-Type": fmt.Sprintf("multipart/mixed; boundary=%s", writer.Boundary()),
	}
	if len(msg.Cc) > 0 {
		headers["Cc"] = join(msg.Cc)
	}
	for k, v := range headers {
		fmt.Fprintf(&buf, "%s: %s\r\n", k, v)
	}
	buf.WriteString("\r\n")

	if msg.BodyText != "" {
		h := textproto.MIMEHeader{}
		h.Set("Content-Type", "text/plain; charset=UTF-8")
		p, _ := writer.CreatePart(h)
		p.Write([]byte(msg.BodyText))
	}
	if msg.BodyHTML != "" {
		h := textproto.MIMEHeader{}
		h.Set("Content-Type", "text/html; charset=UTF-8")
		p, _ := writer.CreatePart(h)
		p.Write([]byte(msg.BodyHTML))
	}

	for _, filePath := range msg.Attachments {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, nil, fmt.Errorf("read attachment %s: %w", filePath, err)
		}
		_, fileName := filepath.Split(filePath)
		h := textproto.MIMEHeader{}
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
		h.Set("Content-Transfer-Encoding", "base64")
		p, err := writer.CreatePart(h)
		if err != nil {
			return nil, nil, err
		}
		encoder := base64.NewEncoder(base64.StdEncoding, p)
		encoder.Write(data)
		encoder.Close()
	}

	writer.Close()
	recipients := append(msg.To, msg.Cc...)
	return buf.Bytes(), recipients, nil
}

// Send builds and sends the email via SMTP.
//
// It uses PLAIN auth and smtp.SendMail. The call blocks until the SMTP
// server accepts the message or returns an error. For HTTP handlers that
// need to return quickly, call Send inside a goroutine with its own
// context.Background() and a timeout, with panic recovery and logging.
//
// Send reads attachment files at call time - ensure they exist.
func (c *Client) Send(msg Message) error {
	body, recipients, err := c.BuildMessage(msg)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", c.Username, c.Password, c.Host)
	addr := fmt.Sprintf("%s:%s", c.Host, c.Port)
	return smtp.SendMail(addr, auth, c.From, recipients, body)
}

// join formats a list of email addresses as a comma-separated header value.
func join(list []string) string {
	b := bytes.Buffer{}
	for i, s := range list {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	return b.String()
}
