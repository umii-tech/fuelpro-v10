package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// MailReady reports whether email is configured. APP_URL is never taken from the request.
func MailReady() bool {
	return (os.Getenv("RESEND_API_KEY") != "" || os.Getenv("BREVO_API_KEY") != "") && os.Getenv("MAIL_FROM") != "" && os.Getenv("APP_URL") != ""
}

// SendMail sends a plain text email through Resend if configured, else Brevo.
func SendMail(ctx context.Context, to, subject, text string) error {
	text += "\n\nDeveloped by Umar Tech Studio · 0316-8432329"
	var url string
	var body []byte
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if key := os.Getenv("RESEND_API_KEY"); key != "" {
		url = "https://api.resend.com/emails"
		body, _ = json.Marshal(map[string]any{
			"from": "FuelPro <" + os.Getenv("MAIL_FROM") + ">",
			"to":   []string{to}, "subject": subject, "text": text,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		return doMail(req)
	}
	url = os.Getenv("MAIL_API")
	if url == "" {
		url = "https://api.brevo.com/v3/smtp/email"
	}
	body, _ = json.Marshal(map[string]any{
		"sender": map[string]string{"name": "FuelPro", "email": os.Getenv("MAIL_FROM")},
		"to":     []map[string]string{{"email": to}}, "subject": subject,
		"textContent": text,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", os.Getenv("BREVO_API_KEY"))
	req.Header.Set("Content-Type", "application/json")
	return doMail(req)
}

func doMail(req *http.Request) error {
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("mail provider status %d", res.StatusCode)
	}
	return nil
}
