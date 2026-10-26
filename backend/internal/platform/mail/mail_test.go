package mail

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/IT-TEPPEN/auth/internal/platform/config"
)

func TestComposeMatchesPythonFormat(t *testing.T) {
	s := NewSMTPSender(config.MailConfig{AppName: "共通認証アプリ", From: "no-reply@example.com", AdminContact: "admin@example.com"})

	raw := s.compose(Message{To: "user@example.com", Subject: "パスワード再設定", Body: "本文1\n本文2"}, time.Unix(0, 0))

	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || subject != "[共通認証アプリ] パスワード再設定" {
		t.Errorf("subject = %q, err = %v", subject, err)
	}
	if msg.Header.Get("To") != "user@example.com" || msg.Header.Get("From") != "no-reply@example.com" {
		t.Errorf("header = %v", msg.Header)
	}
	b64, _ := io.ReadAll(msg.Body)
	body, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(b64), "\r\n", ""))
	if err != nil {
		t.Fatal(err)
	}
	want := "※本メールはシステムからの自動返信です。返信はできません。\n\n本文1\n本文2\n\n本メールに心当たりがない場合は、admin@example.comに連絡ください。\n"
	if string(body) != want {
		t.Errorf("body = %q", body)
	}
}
