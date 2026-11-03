package mail

import (
	"context"

	"github.com/IT-TEPPEN/auth/internal/account/app"
	"github.com/IT-TEPPEN/auth/internal/account/domain"
	"github.com/IT-TEPPEN/auth/internal/platform/derrors"
	platformmail "github.com/IT-TEPPEN/auth/internal/platform/mail"
)

type MailNotifier struct{ sender *platformmail.SMTPSender }

var _ app.Notifier = (*MailNotifier)(nil)

func NewMailNotifier(sender *platformmail.SMTPSender) *MailNotifier {
	return &MailNotifier{sender: sender}
}

func (n *MailNotifier) Notify(ctx context.Context, msg domain.Notification) (err error) {
	defer derrors.Wrap(&err, "account.MailNotifier.Notify")
	return n.sender.Send(ctx, platformmail.Message{To: msg.To(), Subject: msg.Subject(), Body: msg.Body()})
}
