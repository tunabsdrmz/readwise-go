package mailer

import (
	"bytes"
	"fmt"
	"html/template"
	"readwise-go/internal/types"
	"path/filepath"
	"runtime"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

var FromName = "Notebase"

type SendGridMailer struct {
	FromEmail string
	Client    *sendgrid.Client
}

func NewSendGridMailer(apiKey, fromEmail string) *SendGridMailer {
	client := sendgrid.NewSendClient(apiKey)

	return &SendGridMailer{
		FromEmail: fromEmail,
		Client:    client,
	}
}

func (m *SendGridMailer) SendInsights(insights []*types.DailyInsight, u *types.User) error {
	if u.Email == "" {
		return fmt.Errorf("user has no email")
	}

	from := mail.NewEmail(FromName, m.FromEmail)
	subject := "Daily Insight(s)"
	userName := fmt.Sprintf("%v %v", u.FirstName, u.LastName)

	to := mail.NewEmail(userName, u.Email)

	html := BuildInsightsMailTemplate(u, insights)

	message := mail.NewSingleEmail(from, subject, to, "", html)
	_, err := m.Client.Send(message)
	if err != nil {
		return err
	}

	return nil
}

func BuildInsightsMailTemplate(u *types.User, ins []*types.DailyInsight) string {
	// Parse template relative to this source file so `go run` working directory
	// doesn't break template loading.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		panic("failed to resolve current file path")
	}
	templatePath := filepath.Join(filepath.Dir(thisFile), "..", "templates", "daily.templ")

	templ, err := template.ParseFiles(templatePath)
	if err != nil {
		panic(err)
	}

	payload := struct {
		User     *types.User
		Insights []*types.DailyInsight
	}{
		User:     u,
		Insights: ins,
	}

	var out bytes.Buffer
	err = templ.Execute(&out, payload)
	if err != nil {
		panic(err)
	}

	return out.String()
}