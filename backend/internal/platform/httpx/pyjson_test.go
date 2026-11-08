package httpx

import (
	"errors"
	"testing"
)

// The cases and answers come from json.loads of the Python version's image (CPython 3.12).
// An empty message means Python accepts the input. Positions count characters, not bytes.
func TestDecodePyJSONMatchesPython(t *testing.T) {
	cases := []struct {
		in  string
		msg string
		pos int
	}{
		{`0`, "", 0},
		{`1`, "", 0},
		{` "\u`, "Invalid \\uXXXX escape", 3},
		{`"\u1`, "Invalid \\uXXXX escape", 2},
		{`"a\u`, "Invalid \\uXXXX escape", 3},
		{`"ab\uc`, "Invalid \\uXXXX escape", 4},
		{`"{\u12`, "Invalid \\uXXXX escape", 3},
		{`"\5`, "Invalid \\escape", 1},
		{`"\d`, "Invalid \\escape", 1},
		{`"\x`, "Invalid \\escape", 1},
		{`" \0`, "Invalid \\escape", 2},
		{`"0\x`, "Invalid \\escape", 2},
		{``, "Expecting value", 0},
		{"\x01", "Expecting value", 0},
		{"\t", "Expecting value", 1},
		{"\n", "Expecting value", 1},
		{` `, "Expecting value", 1},
		{`{`, "Expecting property name enclosed in double quotes", 1},
		{"\t{", "Expecting property name enclosed in double quotes", 2},
		{`{+`, "Expecting property name enclosed in double quotes", 1},
		{`{""1`, "Expecting ':' delimiter", 3},
		{`{"a"`, "Expecting ':' delimiter", 4},
		{`{"" }`, "Expecting ':' delimiter", 4},
		{`{"a" `, "Expecting ':' delimiter", 5},
		{`{"e" 1`, "Expecting ':' delimiter", 5},
		{`[1`, "Expecting ',' delimiter", 2},
		{`[ 2`, "Expecting ',' delimiter", 3},
		{`"`, "Unterminated string starting at", 0},
		{"\t\"", "Unterminated string starting at", 1},
		{`",`, "Unterminated string starting at", 0},
		{`0"`, "Extra data", 1},
		{`01`, "Extra data", 1},
		{`0a`, "Extra data", 1},
		{"\"\t", "Invalid control character at", 1},
		{"\"\n", "Invalid control character at", 1},
		{"\"\x01é", "Invalid control character at", 1},
		{"\"\t\"", "Invalid control character at", 1},
		{`"\u12"`, "Invalid \\uXXXX escape", 2},
		{`"\u0041`, "Invalid \\uXXXX escape", 2},
		{`"\u00zz"`, "Invalid \\uXXXX escape", 2},
		{`"\ud800"`, "", 0},
		{`"\ud800\u0041"`, "", 0},
		{`"\ud83d\ude00"`, "", 0},
		{`1e`, "Extra data", 1},
		{`1e+`, "Extra data", 1},
		{`-`, "Expecting value", 0},
		{`1.`, "Extra data", 1},
		{`.5`, "Expecting value", 0},
		{`[1,]`, "Expecting value", 3},
		{`{"a":1,}`, "Expecting property name enclosed in double quotes", 7},
		{`NaN`, "", 0},
		{`-Infinity`, "", 0},
		{`[Infinity]`, "", 0},
		{`  {"a" : [ ] }  `, "", 0},
		{`é`, "Expecting value", 0},
		{`"é`, "Unterminated string starting at", 0},
		{`{"a":"b"`, "Expecting ',' delimiter", 8},
		{`"é"x`, "Extra data", 3},
		{`{"é": 1 x}`, "Expecting ',' delimiter", 8},
		{`["😀", ]`, "Expecting value", 6},
		{`{"a": [1, 2], "b": {"c": "\n\u00e9"}, "d": -0.5e-3, "e": true, "f": null}`, "", 0},
		{`"\`, "Unterminated string starting at", 0},
		{`{"a":1}{"b":2}`, "Extra data", 7},
		{`[-]`, "Expecting value", 1},
		{`1.5.5`, "Extra data", 3},
	}
	for _, c := range cases {
		_, err := decodePyJSON([]rune(c.in))
		var je *pyJSONError
		switch {
		case c.msg == "" && err != nil:
			t.Errorf("%q: Python accepts it, got %v", c.in, err)
		case c.msg != "" && (!errors.As(err, &je) || je.Msg != c.msg || je.Pos != c.pos):
			t.Errorf("%q: want %q at %d, got %v", c.in, c.msg, c.pos, err)
		}
	}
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
