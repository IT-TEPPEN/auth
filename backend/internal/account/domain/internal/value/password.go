package value

// パスワードの文字数
const (
	PasswordMinLength = 8
	PasswordMaxLength = 50
)

// Password は、文字数の決まりを満たした、平文のパスワード。保存はしない。
type Password struct{ value string }

// NewPassword は、パスワードの文字数を確かめる。
func NewPassword(s string) (Password, error) {
	if err := checkLength(s, PasswordMinLength, PasswordMaxLength); err != nil {
		return Password{}, err
	}
	return Password{value: s}, nil
}

// Plain は平文を返す（ハッシュを作るときだけ使う）。
func (p Password) Plain() string { return p.value }

// PasswordHash は、保存するパスワードのハッシュ。方式を含む文字列（例: $argon2id$...）。
type PasswordHash string
