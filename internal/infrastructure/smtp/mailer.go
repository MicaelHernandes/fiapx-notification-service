package smtp

import (
	"context"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
)

type Mailer struct {
	addr string
	from *mail.Address
	auth smtp.Auth
}

func NewMailer(host string, port int, from, username, password string) (*Mailer, error) {
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("invalid sender %q: %w", from, err)
	}
	var auth smtp.Auth
	if username != "" {
		auth = smtp.PlainAuth("", username, password, host)
	}
	return &Mailer{addr: net.JoinHostPort(host, fmt.Sprint(port)), from: sender, auth: auth}, nil
}

func (m *Mailer) Send(_ context.Context, to, subject, body string) error {
	message := BuildMessage(m.from.String(), to, subject, body, time.Now())
	return smtp.SendMail(m.addr, m.auth, m.from.Address, []string{to}, message)
}

func BuildMessage(from, to, subject, body string, date time.Time) []byte {
	headers := []string{
		"From: " + from,
		"To: " + to,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"Date: " + date.Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"Content-Transfer-Encoding: 8bit",
	}
	return []byte(strings.Join(headers, "\r\n") + "\r\n\r\n" + strings.ReplaceAll(body, "\n", "\r\n"))
}
