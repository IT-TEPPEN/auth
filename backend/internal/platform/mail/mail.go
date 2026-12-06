// Package mail sends emails. Subject and body follow the Python version:
//
//	subject: [<APP_NAME>] <subject>
//	body:    automatic-email notice + body + contact
package mail

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SMTPSender sends emails over SMTP with STARTTLS.
type SMTPSender struct {
	cfg config.MailConfig
}

func NewSMTPSender(cfg config.MailConfig) *SMTPSender {
	return &SMTPSender{cfg: cfg}
}

// Without SMTP_HOST or MAIL_FROM, Send logs the email instead (as the Python version does).
func (s *SMTPSender) Send(ctx context.Context, m Message) error {
	if s.cfg.SMTPHost == "" || s.cfg.From == "" {
		slog.InfoContext(ctx, "SMTP_HOST, MAIL_FROM が未設定のため、メールを送りません", slog.String("to", m.To), slog.String("subject", m.Subject))
		return nil
	}
	addr := net.JoinHostPort(s.cfg.SMTPHost, s.cfg.SMTPPort)
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("SMTP サーバーに接続できません: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	}
	c, err := smtp.NewClient(conn, s.cfg.SMTPHost)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()

	// The Python version (smtplib starttls()) does not verify certificates, so verification is off by default.
	if err := c.StartTLS(&tls.Config{
		ServerName:         s.cfg.SMTPHost,
		InsecureSkipVerify: !s.cfg.SMTPTLSVerify, //nolint:gosec // see above; SMTP_TLS_VERIFY=true enables it
		MinVersion:         tls.VersionTLS12,
	}); err != nil {
		return fmt.Errorf("STARTTLS に失敗しました: %w", err)
	}
	if err := c.Mail(s.cfg.From); err != nil {
		return err
	}
	if err := c.Rcpt(m.To); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(s.compose(m, time.Now())); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	slog.InfoContext(ctx, "メールを送りました", slog.String("to", m.To), slog.String("subject", m.Subject))
	return c.Quit()
}

func (s *SMTPSender) compose(m Message, now time.Time) []byte {
	body := "※本メールはシステムからの自動返信です。返信はできません。\n\n" +
		m.Body + "\n\n" +
		fmt.Sprintf("本メールに心当たりがない場合は、%sに連絡ください。\n", s.cfg.AdminContact)

	var b strings.Builder
	header := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	header("Content-Type", `text/plain; charset="utf-8"`)
	header("MIME-Version", "1.0")
	header("Content-Transfer-Encoding", "base64")
	header("Subject", mime.BEncoding.Encode("utf-8", fmt.Sprintf("[%s] %s", s.cfg.AppName, m.Subject)))
	header("From", s.cfg.From)
	header("To", m.To)
	header("Date", now.Format(time.RFC1123Z))
	b.WriteString("\r\n")

	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	for len(encoded) > 76 {
		b.WriteString(encoded[:76] + "\r\n")
		encoded = encoded[76:]
	}
	b.WriteString(encoded + "\r\n")
	return []byte(b.String())
}
