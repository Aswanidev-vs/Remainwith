package handlers

import (
	"context"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/remainwith/backend/internal/db"
	"github.com/remainwith/backend/internal/email"
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type waitlistReq struct {
	Email  string `json:"email"`
	Source string `json:"source"`
}

func JoinWaitlist(w http.ResponseWriter, r *http.Request) {
	var req waitlistReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	addr := strings.TrimSpace(strings.ToLower(req.Email))
	if !emailRe.MatchString(addr) || len(addr) > 254 {
		Error(w, http.StatusBadRequest, "valid email required")
		return
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "landing"
	}
	if len(source) > 40 {
		source = source[:40]
	}

	d, err := db.OpenD1()
	if err != nil {
		Error(w, http.StatusInternalServerError, "db open failed")
		return
	}
	defer d.Close()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = d.ExecContext(r.Context(), `
		INSERT INTO waitlist (email, source, status, created_at, updated_at)
		VALUES (?, ?, 'pending', ?, ?)
		ON CONFLICT(email) DO UPDATE SET updated_at = excluded.updated_at, source = excluded.source
	`, addr, source, now, now)
	if err != nil {
		Error(w, http.StatusInternalServerError, "could not save waitlist signup")
		return
	}

	sent := false
	if email.Configured() {
		// Best-effort confirmation email; do not fail signup on email error.
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		_, sendErr := email.Send(ctx, email.SendRequest{
			To:      []string{addr},
			Subject: "You're on the Remainwith waitlist",
			Text:    "Thanks for your interest in Remainwith.\n\nWe're rebuilding a calmer place for conversations, shared rooms, and calls. We'll send occasional updates as we make progress.\n\n— Remainwith",
			HTML:    waitlistHTML(addr),
		})
		sent = sendErr == nil
	}

	JSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"message":     "You're on the list. We'll be in touch with occasional updates.",
		"emailSent":   sent,
		"emailConfig": email.Configured(),
	})
}

func waitlistHTML(addr string) string {
	// Table-based, inline-styled HTML for email client compatibility.
	safeAddr := html.EscapeString(addr)
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <meta http-equiv="X-UA-Compatible" content="IE=edge">
  <title>You're on the Remainwith waitlist</title>
</head>
<body style="margin:0;padding:0;background-color:#F7F6F3;font-family:Arial,Helvetica,sans-serif;color:#1A1A1A;">
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#F7F6F3;padding:40px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;background-color:#FFFFFF;border:1px solid #E8E5E0;">
          <tr>
            <td style="padding:40px 32px 8px 32px;">
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td style="vertical-align:middle;padding-right:10px;">
                    <img src="https://remainwith.aswanidev.xyz/logo-mark.png" width="28" height="22" alt="Remainwith" style="display:block;border:0;width:28px;height:22px;" />
                  </td>
                  <td style="vertical-align:middle;font-size:13px;line-height:18px;letter-spacing:1.5px;text-transform:uppercase;color:#6B7C6E;font-family:Arial,Helvetica,sans-serif;">Remainwith</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:24px 32px 40px 32px;">
              <h1 style="margin:0 0 16px 0;font-size:32px;line-height:38px;font-weight:500;color:#1A1A1A;font-family:Georgia,'Times New Roman',serif;">You&rsquo;re on the list.</h1>
              <p style="margin:0 0 16px 0;font-size:16px;line-height:27px;color:#5A5856;font-family:Arial,Helvetica,sans-serif;">Thanks for your interest in Remainwith. We&rsquo;re rebuilding a calmer place for conversations, shared rooms, and calls &mdash; with care.</p>
              <p style="margin:0 0 28px 0;font-size:16px;line-height:27px;color:#5A5856;font-family:Arial,Helvetica,sans-serif;">We&rsquo;ll send occasional updates as we make progress. No noise, no spam.</p>
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td bgcolor="#6B7C6E" style="background-color:#6B7C6E;">
                    <a href="https://remainwith.aswanidev.xyz" style="display:inline-block;padding:14px 24px;font-size:14px;line-height:20px;font-weight:600;color:#F7F6F3;text-decoration:none;font-family:Arial,Helvetica,sans-serif;">Visit Remainwith</a>
                  </td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:24px 32px 32px 32px;border-top:1px solid #E8E5E0;">
              <p style="margin:0 0 8px 0;font-size:13px;line-height:20px;color:#8A8884;font-family:Arial,Helvetica,sans-serif;">You received this because ` + safeAddr + ` joined the Remainwith early access list.</p>
              <p style="margin:0;font-size:13px;line-height:20px;color:#8A8884;font-family:Arial,Helvetica,sans-serif;">If this wasn&rsquo;t you, you can safely ignore this email.</p>
            </td>
          </tr>
        </table>
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;">
          <tr>
            <td style="padding:20px 32px 0 32px;" align="center">
              <p style="margin:0;font-size:12px;line-height:18px;color:#8A8884;font-family:Arial,Helvetica,sans-serif;">Remainwith &middot; A calmer place to connect</p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`
}
