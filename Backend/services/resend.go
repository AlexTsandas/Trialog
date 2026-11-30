package services

import (
	"errors"
	"fmt"
	"html"
	"os"

	"github.com/resend/resend-go/v4"
)

func SendEmail(to, code string) error {

	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		return errors.New("RESEND_API_KEY is missing")
	}

	client := resend.NewClient(apiKey)

	body := renderAuthCodeEmail(code, authCodeEmailContent{
		Title:       "Verify your email",
		Intro:       "Welcome to Trialog! Enter the verification code below to finish creating your account.",
		NoticeTitle: "Didn't request this?",
		Notice:      "You can safely ignore this email. Never share your verification code with anyone.",
	})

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

func SendPasswordResetEmail(to, code string) error {
	apiKey := os.Getenv("RESEND_API_KEY")
	if apiKey == "" {
		return errors.New("RESEND_API_KEY is missing")
	}

	client := resend.NewClient(apiKey)
	_, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{"alextsandekidis@gmail.com"},
		Subject: "Reset your Trialog password",
		Html: renderAuthCodeEmail(code, authCodeEmailContent{
			Title:       "Reset your password",
			Intro:       "We received a request to reset your Trialog password. Enter the code below to continue.",
			NoticeTitle: "Didn't request a password reset?",
			Notice:      "You can safely ignore this email. Never share your reset code with anyone.",
		}),
	})
	return err
}

type authCodeEmailContent struct {
	Title       string
	Intro       string
	NoticeTitle string
	Notice      string
}

func renderAuthCodeEmail(code string, content authCodeEmailContent) string {
	return fmt.Sprintf(`
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0"
       bgcolor="#FFFFFF" style="background-color:#FFFFFF;">
  <tr>
    <td align="center" style="padding:24px;">
      <table role="presentation" width="100%%" cellpadding="0" cellspacing="0"
             style="max-width:540px;">
        <tr>
          <td align="left" style="font-family:Arial,Helvetica,sans-serif;color:#0D0D0D;">
            <p style="margin:0 0 32px;font-size:16px;line-height:22px;font-weight:700;">
              Trialog<span style="color:#F36B32;">.</span>
            </p>
            <h1 style="margin:0 0 10px;font-size:24px;line-height:31px;">%s</h1>
            <p style="margin:0 0 24px;color:#374151;font-size:15px;line-height:23px;">%s</p>

            <p style="margin:0 0 10px;">
              <span style="display:inline-block;border-left:3px solid #F36B32;padding-left:12px;font-size:40px;font-weight:700;line-height:46px;letter-spacing:3px;">%s</span>
            </p>
            <p style="margin:0 0 30px;color:#4B5563;font-size:14px;line-height:21px;">
              This code expires in 10 minutes.
            </p>

            <p style="margin:0 0 8px;font-size:14px;line-height:21px;font-weight:700;">%s</p>
            <p style="margin:0;color:#374151;font-size:14px;line-height:21px;">%s</p>

            <p style="margin:28px 0 0;border-top:1px solid #E5E7EB;padding-top:12px;color:#4B5563;font-size:13px;line-height:20px;">
              Trialog
            </p>
          </td>
        </tr>
      </table>
    </td>
  </tr>
</table>`,
		html.EscapeString(content.Title),
		html.EscapeString(content.Intro),
		html.EscapeString(code),
		html.EscapeString(content.NoticeTitle),
		html.EscapeString(content.Notice),
	)
}
