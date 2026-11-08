package httpx

import (
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// This file reads request bodies the way the Python version does (json.loads of CPython 3.12,
// whose C scanner gives the error messages and positions FastAPI returns), so that invalid JSON
// gets the same 422 response. Positions count characters, not bytes.

// pyJSONError is json.JSONDecodeError: Msg and the character position Pos.
type pyJSONError struct {
	Msg string
	Pos int
}

func (e *pyJSONError) Error() string { return e.Msg + " at " + strconv.Itoa(e.Pos) }

// errNotText is a body that is not valid text; FastAPI answers 400 for it.
type errNotText struct{}

func (errNotText) Error() string { return "body is not valid text" }

// pyObject is a JSON object with its keys in their first-seen order, as a Python dict keeps them.
// It is echoed in validation errors, so the order shows.
type pyObject struct {
	keys   []string
	values map[string]any
}

func (o *pyObject) get(k string) (any, bool) {
	v, ok := o.values[k]
	return v, ok
}

func (o *pyObject) set(k string, v any) {
	if _, ok := o.values[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.values[k] = v
}

func (o *pyObject) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		key, _ := json.Marshal(k)
		b.Write(key)
		b.WriteByte(':')
		v, err := json.Marshal(o.values[k])
		if err != nil {
			return nil, err
		}
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// pyInt is a JSON integer. Python's int has no size limit, so the digits are kept.
type pyInt struct{ text string }

func (n pyInt) MarshalJSON() ([]byte, error) { return []byte(n.text), nil }

// pyFloat is a JSON number with a fraction or an exponent (or NaN or Infinity).
type pyFloat struct{ value float64 }

// MarshalJSON writes Python's repr of a float. NaN and infinities cannot be written as JSON
// (the Python version fails with 500 then); they become null here.
func (f pyFloat) MarshalJSON() ([]byte, error) {
	if math.IsNaN(f.value) || math.IsInf(f.value, 0) {
		return []byte("null"), nil
	}
	return []byte(pyFloatRepr(f.value)), nil
}

// pyFloatRepr is Python's repr(float): the shortest round-trip digits, in exponent form when
// the decimal exponent is below -4 or above 16, and with ".0" for integral values.
func pyFloatRepr(f float64) string {
	if f == 0 {
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64) // e.g. "-1.2345e+06"
	sign := ""
	if e[0] == '-' {
		sign, e = "-", e[1:]
	}
	mant, expStr, _ := strings.Cut(e, "e")
	exp, _ := strconv.Atoi(expStr)
	digits := strings.Replace(mant, ".", "", 1)
	decpt := exp + 1 // position of the decimal point relative to digits
	if decpt <= -4 || decpt > 16 {
		m := digits[:1]
		if len(digits) > 1 {
			m += "." + digits[1:]
		}
		es := strconv.Itoa(exp)
		if exp < 0 {
			es = "-" + leftPad(strconv.Itoa(-exp))
		} else {
			es = "+" + leftPad(es)
		}
		return sign + m + "e" + es
	}
	switch {
	case decpt <= 0:
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		return sign + digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	default:
		return sign + digits[:decpt] + "." + digits[decpt:]
	}
}

func leftPad(s string) string {
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

// decodePyJSONBytes is json.loads(bytes): it finds the encoding like json.detect_encoding,
// decodes the text and parses it.
func decodePyJSONBytes(raw []byte) (any, error) {
	text, ok := decodeJSONText(raw)
	if !ok {
		return nil, errNotText{}
	}
	return decodePyJSON(text)
}

// decodeJSONText follows json.detect_encoding: a BOM, or the pattern of zero bytes in the first
// four bytes, picks UTF-8, UTF-16 or UTF-32.
func decodeJSONText(b []byte) ([]rune, bool) {
	switch {
	case bytes.HasPrefix(b, []byte{0xff, 0xfe, 0, 0}), bytes.HasPrefix(b, []byte{0, 0, 0xfe, 0xff}):
		return decodeUTF32(b[4:], b[0] == 0xff)
	case bytes.HasPrefix(b, []byte{0xff, 0xfe}), bytes.HasPrefix(b, []byte{0xfe, 0xff}):
		return decodeUTF16(b[2:], b[0] == 0xff)
	case bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}):
		return decodeUTF8(b[3:])
	}
	if len(b) >= 4 {
		switch {
		case b[0] == 0 && b[1] == 0 && b[2] == 0:
			return decodeUTF32(b, false)
		case b[1] == 0 && b[2] == 0 && b[3] == 0:
			return decodeUTF32(b, true)
		case b[0] == 0 && b[2] == 0:
			return decodeUTF16(b, false)
		case b[1] == 0 && b[3] == 0:
			return decodeUTF16(b, true)
		}
	} else if len(b) == 2 {
		switch {
		case b[0] == 0:
			return decodeUTF16(b, false)
		case b[1] == 0:
			return decodeUTF16(b, true)
		}
	}
	return decodeUTF8(b)
}

// decodeUTF8 accepts lone surrogates, like Python's 'surrogatepass'.
func decodeUTF8(b []byte) ([]rune, bool) {
	out := make([]rune, 0, len(b))
	for len(b) > 0 {
		r, size := utf8.DecodeRune(b)
		if r == utf8.RuneError && size <= 1 {
			// An encoded surrogate (ED A0..BF xx) is valid with 'surrogatepass'.
			if len(b) >= 3 && b[0] == 0xed && b[1] >= 0xa0 && b[1] <= 0xbf && b[2] >= 0x80 && b[2] <= 0xbf {
				out = append(out, rune(0xd000|rune(b[1]&0x3f)<<6|rune(b[2]&0x3f)))
				b = b[3:]
				continue
			}
			return nil, false
		}
		out = append(out, r)
		b = b[size:]
	}
	return out, true
}

func decodeUTF16(b []byte, little bool) ([]rune, bool) {
	if len(b)%2 != 0 {
		return nil, false
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		if little {
			u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		} else {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		}
	}
	return utf16.Decode(u), true
}

func decodeUTF32(b []byte, little bool) ([]rune, bool) {
	if len(b)%4 != 0 {
		return nil, false
	}
	out := make([]rune, len(b)/4)
	for i := range out {
		var v uint32
		if little {
			v = uint32(b[4*i]) | uint32(b[4*i+1])<<8 | uint32(b[4*i+2])<<16 | uint32(b[4*i+3])<<24
		} else {
			v = uint32(b[4*i])<<24 | uint32(b[4*i+1])<<16 | uint32(b[4*i+2])<<8 | uint32(b[4*i+3])
		}
		if v > 0x10ffff {
			return nil, false
		}
		out[i] = rune(v)
	}
	return out, true
}

// decodePyJSON is json.loads of a str (CPython's C scanner, strict mode).
func decodePyJSON(s []rune) (any, error) {
	if len(s) > 0 && s[0] == 0xfeff {
		return nil, &pyJSONError{Msg: "Unexpected UTF-8 BOM (decode using utf-8-sig)", Pos: 0}
	}
	p := &pyScanner{s: s}
	idx := p.skipWS(0)
	v, end, err := p.scanOnce(idx)
	if err != nil {
		return nil, err
	}
	end = p.skipWS(end)
	if end != len(s) {
		return nil, &pyJSONError{Msg: "Extra data", Pos: end}
	}
	return v, nil
}

type pyScanner struct{ s []rune }

// stopIteration is the scanner's StopIteration; json.loads turns it into "Expecting value".
func stopIteration(idx int) error { return &pyJSONError{Msg: "Expecting value", Pos: idx} }

func isPyWS(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' }

func (p *pyScanner) skipWS(i int) int {
	for i < len(p.s) && isPyWS(p.s[i]) {
		i++
	}
	return i
}

func (p *pyScanner) hasAt(i int, word string) bool {
	w := []rune(word)
	if i+len(w) > len(p.s) {
		return false
	}
	for k, r := range w {
		if p.s[i+k] != r {
			return false
		}
	}
	return true
}

func (p *pyScanner) scanOnce(idx int) (any, int, error) {
	s := p.s
	if idx >= len(s) {
		return nil, 0, stopIteration(idx)
	}
	switch s[idx] {
	case '"':
		str, end, err := p.scanString(idx + 1)
		return str, end, err
	case '{':
		return p.parseObject(idx + 1)
	case '[':
		return p.parseArray(idx + 1)
	case 'n':
		if p.hasAt(idx, "null") {
			return nil, idx + 4, nil
		}
	case 't':
		if p.hasAt(idx, "true") {
			return true, idx + 4, nil
		}
	case 'f':
		if p.hasAt(idx, "false") {
			return false, idx + 5, nil
		}
	case 'N':
		if p.hasAt(idx, "NaN") {
			return pyFloat{math.NaN()}, idx + 3, nil
		}
	case 'I':
		if p.hasAt(idx, "Infinity") {
			return pyFloat{math.Inf(1)}, idx + 8, nil
		}
	case '-':
		if p.hasAt(idx, "-Infinity") {
			return pyFloat{math.Inf(-1)}, idx + 9, nil
		}
	}
	return p.matchNumber(idx)
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func (p *pyScanner) matchNumber(start int) (any, int, error) {
	s, idx, endIdx := p.s, start, len(p.s)-1
	if s[idx] == '-' {
		idx++
		if idx > endIdx {
			return nil, 0, stopIteration(start)
		}
	}
	switch {
	case s[idx] >= '1' && s[idx] <= '9':
		idx++
		for idx <= endIdx && isDigit(s[idx]) {
			idx++
		}
	case s[idx] == '0':
		idx++
	default:
		return nil, 0, stopIteration(start)
	}
	isFloat := false
	if idx < endIdx && s[idx] == '.' && isDigit(s[idx+1]) {
		isFloat = true
		idx += 2
		for idx <= endIdx && isDigit(s[idx]) {
			idx++
		}
	}
	if idx < endIdx && (s[idx] == 'e' || s[idx] == 'E') {
		eStart := idx
		idx++
		if idx < endIdx && (s[idx] == '-' || s[idx] == '+') {
			idx++
		}
		for idx <= endIdx && isDigit(s[idx]) {
			idx++
		}
		if isDigit(s[idx-1]) {
			isFloat = true
		} else {
			idx = eStart
		}
	}
	text := string(s[start:idx])
	if isFloat {
		f, _ := strconv.ParseFloat(text, 64) // overflow gives ±Inf, as float() does
		return pyFloat{f}, idx, nil
	}
	return pyInt{text: text}, idx, nil
}

func (p *pyScanner) parseObject(idx int) (any, int, error) {
	s, endIdx := p.s, len(p.s)-1
	obj := &pyObject{values: map[string]any{}}
	idx = p.skipWS(idx)
	if idx > endIdx || s[idx] != '}' {
		for {
			if idx > endIdx || s[idx] != '"' {
				return nil, 0, &pyJSONError{Msg: "Expecting property name enclosed in double quotes", Pos: idx}
			}
			key, next, err := p.scanString(idx + 1)
			if err != nil {
				return nil, 0, err
			}
			idx = p.skipWS(next)
			if idx > endIdx || s[idx] != ':' {
				return nil, 0, &pyJSONError{Msg: "Expecting ':' delimiter", Pos: idx}
			}
			idx = p.skipWS(idx + 1)
			val, next, err := p.scanOnce(idx)
			if err != nil {
				return nil, 0, err
			}
			obj.set(key, val)
			idx = p.skipWS(next)
			if idx <= endIdx && s[idx] == '}' {
				break
			}
			if idx > endIdx || s[idx] != ',' {
				return nil, 0, &pyJSONError{Msg: "Expecting ',' delimiter", Pos: idx}
			}
			idx = p.skipWS(idx + 1)
		}
	}
	return obj, idx + 1, nil
}

func (p *pyScanner) parseArray(idx int) (any, int, error) {
	s, endIdx := p.s, len(p.s)-1
	arr := []any{}
	idx = p.skipWS(idx)
	if idx > endIdx || s[idx] != ']' {
		for {
			val, next, err := p.scanOnce(idx)
			if err != nil {
				return nil, 0, err
			}
			arr = append(arr, val)
			idx = p.skipWS(next)
			if idx <= endIdx && s[idx] == ']' {
				break
			}
			if idx > endIdx || s[idx] != ',' {
				return nil, 0, &pyJSONError{Msg: "Expecting ',' delimiter", Pos: idx}
			}
			idx = p.skipWS(idx + 1)
		}
	}
	return arr, idx + 1, nil
}

func hexValue(r rune) (rune, bool) {
	switch {
	case r >= '0' && r <= '9':
		return r - '0', true
	case r >= 'a' && r <= 'f':
		return r - 'a' + 10, true
	case r >= 'A' && r <= 'F':
		return r - 'A' + 10, true
	}
	return 0, false
}

// scanString starts after the opening quote. Lone surrogates become U+FFFD: Go strings cannot hold them.
func (p *pyScanner) scanString(end int) (string, int, error) {
	s, n := p.s, len(p.s)
	begin := end - 1
	var b strings.Builder
	for {
		next := end
		var c rune
		for ; next < n; next++ {
			c = s[next]
			if c == '"' || c == '\\' {
				break
			}
			if c <= 0x1f {
				return "", 0, &pyJSONError{Msg: "Invalid control character at", Pos: next}
			}
		}
		if next >= n {
			return "", 0, &pyJSONError{Msg: "Unterminated string starting at", Pos: begin}
		}
		b.WriteString(string(s[end:next]))
		next++
		if c == '"' {
			return b.String(), next, nil
		}
		if next == n {
			return "", 0, &pyJSONError{Msg: "Unterminated string starting at", Pos: begin}
		}
		c = s[next]
		if c != 'u' {
			end = next + 1
			switch c {
			case '"', '\\', '/':
			case 'b':
				c = '\b'
			case 'f':
				c = '\f'
			case 'n':
				c = '\n'
			case 'r':
				c = '\r'
			case 't':
				c = '\t'
			default:
				return "", 0, &pyJSONError{Msg: "Invalid \\escape", Pos: end - 2}
			}
			b.WriteRune(c)
			continue
		}
		next++
		end = next + 4
		if end >= n {
			return "", 0, &pyJSONError{Msg: "Invalid \\uXXXX escape", Pos: next - 1}
		}
		c = 0
		for ; next < end; next++ {
			h, ok := hexValue(s[next])
			if !ok {
				return "", 0, &pyJSONError{Msg: "Invalid \\uXXXX escape", Pos: end - 5}
			}
			c = c<<4 | h
		}
		if c >= 0xd800 && c <= 0xdbff && end+6 < n && s[next] == '\\' && s[next+1] == 'u' {
			next += 2
			end += 6
			var c2 rune
			for ; next < end; next++ {
				h, ok := hexValue(s[next])
				if !ok {
					return "", 0, &pyJSONError{Msg: "Invalid \\uXXXX escape", Pos: end - 5}
				}
				c2 = c2<<4 | h
			}
			if c2 >= 0xdc00 && c2 <= 0xdfff {
				c = 0x10000 + (c-0xd800)<<10 | (c2 - 0xdc00)
			} else {
				end -= 6
			}
		}
		b.WriteRune(c) // a lone surrogate is written as U+FFFD
	}
}

// int64 converts a JSON integer to int64, saturating: Python accepts any size, and an ID
// beyond int64 matches nothing, so the request answers as for an unknown ID.
func (n pyInt) int64() int64 {
	v, err := strconv.ParseInt(n.text, 10, 64)
	if err == nil {
		return v
	}
	if strings.HasPrefix(n.text, "-") {
		return math.MinInt64
	}
	return math.MaxInt64
}

// bigFloat reports whether |f| is at least 2**63, where pydantic stops converting floats to int.
func bigFloat(f float64) bool {
	return new(big.Float).Abs(big.NewFloat(f)).Cmp(big.NewFloat(math.Exp2(63))) >= 0
}
