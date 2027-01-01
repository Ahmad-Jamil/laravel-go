package mails

import (
	"context"
	"net"
	"net/smtp"
	"slices"

	"go.laravel.com/mail"
)

type SMTP struct{ Host, Port, Username, Password string }

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	msg, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var to []string
	for _, a := range slices.Concat(email.To, email.CC, email.BCC) {
		to = append(to, a.Email)
	}

	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	}
	return smtp.SendMail(net.JoinHostPort(s.Host, s.Port), auth, email.From.Email, to, msg)
}
