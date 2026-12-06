// Package notification holds the email texts, which match the Python version.
// It may import only value and model.
package notification

import (
	"github.com/IT-TEPPEN/auth/internal/account/domain/internal/value"
)

type Notification struct {
	to      string
	subject string
	body    string
}

func (n Notification) To() string { return n.to }

func (n Notification) Subject() string { return n.subject }

func (n Notification) Body() string { return n.body }

func ConsecutiveFailureWarning(to value.Email) Notification {
	return Notification{to: to.String(), subject: "3回連続でログインに失敗しました",
		body: "あなたのユーザーで3回連続でログインに失敗しました。\n" +
			"5回連続でログインに失敗しいた場合、アカウントがロックされます。\n" +
			"パスワードを忘れた場合は、パスワード再設定を行ってください。"}
}

func AccountLocked(to value.Email) Notification {
	return Notification{to: to.String(), subject: "アカウントがロックされました",
		body: "あなたのユーザーで5回連続でログインに失敗しました。\n" +
			"アカウントがロックされました。\n" +
			"パスワードを忘れた場合は、パスワード再設定によってアカウントロックの解除が可能です。"}
}

func NewUserCreated(to value.Email, link string) Notification {
	return Notification{to: to.String(), subject: "ユーザー作成のお知らせ",
		body: "あなたのメールアドレスで新規ユーザーが作成されました。\n" +
			"以下のリセットパスワードページでパスワードを設定してください。\n\n" +
			"リンク: " + link + "\n" +
			"※リンクの有効期限は" + value.PurposeNewUser.LifetimeText() + "です。"}
}

func PasswordResetRequested(to value.Email, link string) Notification {
	return Notification{to: to.String(), subject: "パスワード再設定",
		body: "パスワード再設定のリクエストがありました。\n" +
			"以下のリンクからパスワードを再設定してください。\n\n" +
			"リンク: " + link + "\n" +
			"※リンクの有効期限は" + value.PurposeResetPassword.LifetimeText() + "です。"}
}

func VerificationCodeIssued(to value.Email, code value.SixDigitCode) Notification {
	return Notification{to: to.String(), subject: "メールアドレスの検証用コードの通知",
		body: "あなたのメールアドレスで新規ユーザが作成されました。\n" +
			"メールアドレスの検証が必要なため、サイトで以下の6桁のコードを入力してください。\n\n" +
			"コード: [" + code.Reveal() + "]\n" +
			"有効期限は10分間です。"}
}

// PasswordSetupLink keeps the Python version's spelling.
func PasswordSetupLink(host string, code value.TokenSecret) string {
	return "http://" + host + "/vaildate-password-reset-code?code=" + code.Reveal()
}
