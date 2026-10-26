// Package mail はメールを送る。
//
// 件名・本文の形は Python 版と同じにする:
//
//	件名: [<APP_NAME>] <件名>
//	本文: 自動送信の注意書き + 本文 + 問い合わせ先
package mail

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/domain/account"
)

// Message は送るメール。
type Message = account.Notification

var _ account.Notifier = (*SMTPSender)(nil)

// SMTPSender は account.Notifier の実装。SMTP（STARTTLS）でメールを送る。
type SMTPSender struct {
	cfg config.MailConfig
}

// NewSMTPSender は SMTPSender を作る。
func NewSMTPSender(cfg config.MailConfig) *SMTPSender {
	return &SMTPSender{cfg: cfg}
}

// Notify は account.Notifier の実装。
func (s *SMTPSender) Notify(ctx context.Context, n account.Notification) error { return s.Send(ctx, n) }

// Send はメールを送る。SMTP_HOST か MAIL_FROM が未設定なら、送らずにログに出す（Python 版と同じ）。
func (s *SMTPSender) Send(ctx context.Context, m Message) error {
	if s.cfg.SMTPHost == "" || s.cfg.From == "" {
		log.Printf("SMTP_HOST, MAIL_FROM が未設定のため、メールを送りません: to=%s subject=%s", m.To, m.Subject)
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

	// Python 版（smtplib の starttls()）は証明書を検証しないため、既定では検証しない
	if err := c.StartTLS(&tls.Config{
		ServerName:         s.cfg.SMTPHost,
		InsecureSkipVerify: !s.cfg.SMTPTLSVerify, //nolint:gosec // Python 版との互換のため。SMTP_TLS_VERIFY=true で検証する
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
	log.Printf("メールを送りました: to=%s subject=%s", m.To, m.Subject)
	return c.Quit()
}

// compose は、送信するメッセージ（ヘッダーと本文）を作る。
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
