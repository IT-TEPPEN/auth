// Package mail は、知らせをメールで送る（app.Notifier の実装）。
package mail

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	platformmail "github.com/IT-TEPPEN/auth/internal/platform/mail"
)

// MailNotifier は app.Notifier の実装。知らせをメールで送る。
type MailNotifier struct{ sender *platformmail.SMTPSender }

var _ app.Notifier = (*MailNotifier)(nil)

// NewMailNotifier は MailNotifier を作る。
func NewMailNotifier(sender *platformmail.SMTPSender) *MailNotifier {
	return &MailNotifier{sender: sender}
}

// Notify は app.Notifier の実装。
func (n *MailNotifier) Notify(ctx context.Context, msg domain.Notification) error {
	return n.sender.Send(ctx, platformmail.Message{To: msg.To(), Subject: msg.Subject(), Body: msg.Body()})
}
