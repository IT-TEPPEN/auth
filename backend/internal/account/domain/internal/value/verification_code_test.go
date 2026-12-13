package value

import (
	"errors"
	"testing"
	"time"
)

func TestVerificationCode(t *testing.T) {
	if _, err := NewVerificationCode(SixDigitCode{}, time.Now()); !errors.Is(err, ErrInvalidSixDigitCode) {
		t.Errorf("NewVerificationCode: err = %v", err)
	}
	now := time.Now()
	c, err := NewVerificationCode(RestoreSixDigitCode("123456"), now)
	if err != nil {
		t.Fatal(err)
	}
	wrong, right := "000000", "123456"

	// A missing code is not an attempt.
	if r, next := c.Check(nil, now); r != CodeMissing || next.FailedCount() != 0 {
		t.Fatal("a missing code must not count")
	}
	var results []CheckResult
	for range 3 {
		var r CheckResult
		r, c = c.Check(&wrong, now)
		results = append(results, r)
	}
	if results[0] != CodeMismatch || results[1] != CodeMismatch || results[2] != CodeReissue {
		t.Fatalf("results = %v", results)
	}
	c = c.Reissued(RestoreSixDigitCode("654321"), now)
	if r, _ := c.Check(&right, now); c.FailedCount() != 0 || r != CodeMismatch {
		t.Error("作り直した後は、新しいコードだけが一致する")
	}
	right = "654321"
	if r, _ := c.Check(&right, now.Add(VerificationCodeLifetime+time.Second)); r == CodeVerified {
		t.Error("期限切れのコードで検証できました")
	}
}

func TestTokenDigest(t *testing.T) {
	a, _ := NewTokenSecret("a")
	b, _ := NewTokenSecret("b")
	// The stored digests of existing links are SHA-256 in hex.
	if got := a.Digest().String(); got != "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb" {
		t.Errorf("digest = %s", got)
	}
	if a.Digest() == b.Digest() {
		t.Error("different secrets share a digest")
	}
}
