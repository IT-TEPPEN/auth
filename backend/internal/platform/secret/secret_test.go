package secret

import (
	"regexp"
	"testing"
)

func TestRandom(t *testing.T) {
	a, _ := RandomString(32)
	b, _ := RandomString(32)
	if len(a) != 32 || a == b || !regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(a) {
		t.Errorf("a=%q b=%q", a, b)
	}
	d, _ := RandomDigits(6)
	if !regexp.MustCompile(`^\d{6}$`).MatchString(d) {
		t.Errorf("digits = %q", d)
	}
}

func TestHash(t *testing.T) {
	// echo -n abc | sha256sum
	if got := Hash("abc"); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("got %s", got)
	}
}
