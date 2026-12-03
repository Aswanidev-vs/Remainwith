package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/syumai/workers-go/cloudflare"
)

type SendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html,omitempty"`
	Text    string   `json:"text,omitempty"`
	ReplyTo []string `json:"reply_to,omitempty"`
}

type SendResponse struct {
	ID string `json:"id"`
}

type apiError struct {
	Message string `json:"message"`
	Name    string `json:"name"`
}

func Configured() bool {
	return strings.TrimSpace(cloudflare.Getenv("RESEND_API_KEY")) != ""
}

func FromAddress() string {
	if v := strings.TrimSpace(cloudflare.Getenv("RESEND_FROM")); v != "" {
		return v
	}
	return "Remainwith <onboarding@resend.dev>"
}

func Send(ctx context.Context, req SendRequest) (*SendResponse, error) {
	apiKey := strings.TrimSpace(cloudflare.Getenv("RESEND_API_KEY"))
	if apiKey == "" {
		return nil, fmt.Errorf("RESEND_API_KEY not configured")
	}
	if req.From == "" {
		req.From = FromAddress()
	}
	if len(req.To) == 0 {
		return nil, fmt.Errorf("recipient required")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	resBody, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var ae apiError
		_ = json.Unmarshal(resBody, &ae)
		if ae.Message != "" {
			return nil, fmt.Errorf("resend: %s", ae.Message)
		}
		return nil, fmt.Errorf("resend: status %d", res.StatusCode)
	}

	var out SendResponse
	if err := json.Unmarshal(resBody, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
