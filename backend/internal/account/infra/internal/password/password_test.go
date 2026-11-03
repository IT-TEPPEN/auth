package password

import (
	"strings"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	h, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash = %s", h)
	}
	if ok, rehash, err := Verify(h, "correct horse"); !ok || rehash || err != nil {
		t.Errorf("正しいパスワード: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	if ok, _, err := Verify(h, "wrong"); ok || err != nil {
		t.Errorf("誤ったパスワード: ok=%v err=%v", ok, err)
	}
}

func TestHashUsesRandomSalt(t *testing.T) {
	a, _ := Hash("same")
	b, _ := Hash("same")
	if a == b {
		t.Error("同じパスワードから同じハッシュができました")
	}
}

// Python version: hashlib.sha256((salt + password).encode()).hexdigest()
func TestVerifyLegacyPythonHash(t *testing.T) {
	// python3 -c 'import hashlib;print(hashlib.sha256(("aB3dE5gH7j"+"パスワード123").encode()).hexdigest())'
	legacy := Legacy("aB3dE5gH7j", "74676e5985e488f1b22ff868b8dace8130efa2aa180df869a6167b0e6f601196")

	if ok, rehash, err := Verify(legacy, "パスワード123"); !ok || !rehash || err != nil {
		t.Errorf("正しいパスワード: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	if ok, rehash, err := Verify(legacy, "パスワード124"); ok || rehash || err != nil {
		t.Errorf("誤ったパスワード: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

func TestVerifyUnknownFormat(t *testing.T) {
	if _, _, err := Verify("plain", "plain"); err != ErrUnknownFormat {
		t.Errorf("err = %v", err)
	}
}
