package httpx

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

// testdata/python_json_errors.json holds what json.loads of the Python version's image
// (CPython 3.12) answered for valid and broken JSON; each must give the same message and position.
func TestDecodePyJSONMatchesPython(t *testing.T) {
	raw, err := os.ReadFile("testdata/python_json_errors.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		In  string `json:"in"`
		OK  bool   `json:"ok"`
		Msg string `json:"msg"`
		Pos int    `json:"pos"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	failed := 0
	for _, c := range cases {
		_, err := decodePyJSON([]rune(c.In))
		var je *pyJSONError
		switch {
		case c.OK && err != nil:
			failed++
			t.Errorf("%q: Python accepts it, got %v", c.In, err)
		case !c.OK && (!errors.As(err, &je) || je.Msg != c.Msg || je.Pos != c.Pos):
			failed++
			t.Errorf("%q: want %q at %d, got %v", c.In, c.Msg, c.Pos, err)
		}
		if failed > 20 {
			t.Fatal("too many failures")
		}
	}
	t.Logf("%d cases", len(cases))
}

func TestPyFloatRepr(t *testing.T) {
	// repr(float) of the Python version
	for f, want := range map[float64]string{
		1: "1.0", 1.5: "1.5", -0.5: "-0.5", 1e16: "1e+16", 1e15: "1000000000000000.0", 1.5e-5: "1.5e-05",
		0.0001: "0.0001", 123456789.125: "123456789.125", 1e20: "1e+20", 2.5e-300: "2.5e-300", 0.1: "0.1",
	} {
		if got := pyFloatRepr(f); got != want {
			t.Errorf("repr(%v) = %q, want %q", f, got, want)
		}
	}
}

func TestDecodeJSONText(t *testing.T) {
	for name, c := range map[string]struct {
		in   []byte
		want string
		ok   bool
	}{
		"utf-8":         {[]byte(`{"a":"é"}`), `{"a":"é"}`, true},
		"utf-8 BOM":     {append([]byte{0xef, 0xbb, 0xbf}, `{}`...), `{}`, true},
		"utf-16 LE":     {[]byte{'{', 0, '}', 0}, `{}`, true},
		"utf-16 BE BOM": {[]byte{0xfe, 0xff, 0, '{', 0, '}'}, `{}`, true},
		"invalid utf-8": {[]byte{0xff, '{'}, ``, false},
		"truncated":     {[]byte{0xff, 0xfe, '{'}, ``, false},
	} {
		got, ok := decodeJSONText(c.in)
		if ok != c.ok || (ok && string(got) != c.want) {
			t.Errorf("%s: got %q %v", name, string(got), ok)
		}
	}
}
