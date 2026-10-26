package domain

// Notification は、アカウントの持ち主に送る知らせ（メール）。文面は Python 版と同じ。
type Notification struct {
	to      string
	subject string
	body    string
}

// To は宛先。
func (n Notification) To() string { return n.to }

// Subject は件名。
func (n Notification) Subject() string { return n.subject }

// Body は本文。
func (n Notification) Body() string { return n.body }

// ConsecutiveFailureWarning は、3 回続けてサインインに失敗したときの知らせ。
func ConsecutiveFailureWarning(to Email) Notification {
	return Notification{to: to.String(), subject: "3回連続でログインに失敗しました",
		body: "あなたのユーザーで3回連続でログインに失敗しました。\n" +
			"5回連続でログインに失敗しいた場合、アカウントがロックされます。\n" +
			"パスワードを忘れた場合は、パスワード再設定を行ってください。"}
}

// AccountLocked は、アカウントをロックしたときの知らせ。
func AccountLocked(to Email) Notification {
	return Notification{to: to.String(), subject: "アカウントがロックされました",
		body: "あなたのユーザーで5回連続でログインに失敗しました。\n" +
			"アカウントがロックされました。\n" +
			"パスワードを忘れた場合は、パスワード再設定によってアカウントロックの解除が可能です。"}
}

// NewUserCreated は、管理者がユーザーを作ったときの、パスワード設定の案内。
func NewUserCreated(to Email, link string) Notification {
	return Notification{to: to.String(), subject: "ユーザー作成のお知らせ",
		body: "あなたのメールアドレスで新規ユーザーが作成されました。\n" +
			"以下のリセットパスワードページでパスワードを設定してください。\n\n" +
			"リンク: " + link + "\n" +
			"※リンクの有効期限は" + PurposeNewUser.LifetimeText() + "です。"}
}

// PasswordResetRequested は、パスワード再設定の案内。
func PasswordResetRequested(to Email, link string) Notification {
	return Notification{to: to.String(), subject: "パスワード再設定",
		body: "パスワード再設定のリクエストがありました。\n" +
			"以下のリンクからパスワードを再設定してください。\n\n" +
			"リンク: " + link + "\n" +
			"※リンクの有効期限は" + PurposeResetPassword.LifetimeText() + "です。"}
}

// VerificationCodeIssued は、メールアドレス検証用のコードの知らせ。
func VerificationCodeIssued(to Email, code string) Notification {
	return Notification{to: to.String(), subject: "メールアドレスの検証用コードの通知",
		body: "あなたのメールアドレスで新規ユーザが作成されました。\n" +
			"メールアドレスの検証が必要なため、サイトで以下の6桁のコードを入力してください。\n\n" +
			"コード: [" + code + "]\n" +
			"有効期限は10分間です。"}
}

// PasswordSetupLink は、パスワード設定ページのリンク（綴りも Python 版と同じ）。
func PasswordSetupLink(host, code string) string {
	return "http://" + host + "/vaildate-password-reset-code?code=" + code
}
