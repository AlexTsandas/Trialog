package services

import (
	"errors"
	"fmt"
	"os"

	"github.com/resend/resend-go/v4"
)

func SendEmail(to, code string) error {

	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		return errors.New("RESEND_API_KEY is missing")
	}

	client := resend.NewClient(apiKey)

	body := fmt.Sprintf(`
<table role="presentation" width="100%%" style="font-family:Arial,sans-serif;color:#111827;">
  <tr>
    <td align="center" style="padding:48px 16px;">
      <table role="presentation" width="100%%" style="max-width:540px;">
        <tr>
          <td>
            <h3 style="margin:0 0 40px;">Trialog</h3>

            <h2>Verify your email</h2>
            <p>Enter this code in Trialog to finish signing up.</p>

            <p style="font-size:40px;font-weight:bold;margin:24px 0;">
              %s
            </p>

            <p>To protect your account, keep this code private.</p>

            <h4 style="margin:56px 0 8px;">Didn't request this?</h4>
            <p>You can safely ignore this email.</p>

            <p style="margin-top:56px;padding-top:16px;border-top:1px solid #ddd;color:#64748b;">
              Trialog
            </p>
          </td>
        </tr>
      </table>
    </td>
  </tr>
</table>`, code)

	params := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{"alextsandekidis@gmail.com"},
		Subject: code + " is your Trialog verification code",
		Html:    body,
	}

	_, err := client.Emails.Send(params)
	if err != nil {

		return err
	}

	return nil
}
