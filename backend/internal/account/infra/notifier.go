package infra

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/mail"
)

// MailNotifier は app.Notifier の実装。知らせをメールで送る。
type MailNotifier struct{ sender *mail.SMTPSender }

var _ app.Notifier = (*MailNotifier)(nil)

// NewMailNotifier は MailNotifier を作る。
func NewMailNotifier(sender *mail.SMTPSender) *MailNotifier { return &MailNotifier{sender: sender} }

// Notify は app.Notifier の実装。
func (n *MailNotifier) Notify(ctx context.Context, msg domain.Notification) error {
	return n.sender.Send(ctx, mail.Message{To: msg.To(), Subject: msg.Subject(), Body: msg.Body()})
}
