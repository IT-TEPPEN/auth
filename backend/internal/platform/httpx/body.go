package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes bounds a /api/v3 request body.
const MaxBodyBytes = 64 << 10

// Body is the JSON object of a /api/v3 request (ADR-018). Its fields are read one by one, and every
// field of the wrong shape is kept, so that the handler answers them all at once (ADR-008 §6). The
// values themselves are checked by the domain.
type Body struct {
	path   string // "" for the body, "scopes.0" for an element
	fields map[string]any
	errs   *[]InputError
}

// ReadBody answers 400 and returns false unless the body is one JSON object of at most MaxBodyBytes.
func ReadBody(c *gin.Context) (*Body, bool) {
	raw, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteInputErrors(c, []InputError{{In: "body", Code: InputTooLarge, Message: "本文は " + strconv.Itoa(MaxBodyBytes>>10) + " KiB までにしてください。"}})
		return nil, false
	}
	if err != nil {
		writeV3ServerError(c)
		return nil, false
	}
	var fields map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil || fields == nil || decoder.More() {
		WriteInputErrors(c, []InputError{{In: "body", Code: InputInvalidType, Message: "本文は JSON のオブジェクトにしてください。"}})
		return nil, false
	}
	return &Body{fields: fields, errs: &[]InputError{}}, true
}

func (b *Body) field(name string) string {
	if b.path == "" {
		return name
	}
	return b.path + "." + name
}

func (b *Body) wrong(name, code, message string) {
	*b.errs = append(*b.errs, InputError{In: "body", Field: b.field(name), Code: code, Message: message})
}

// String is the field's string; a missing or null field is "" and, if required, an error.
func (b *Body) String(name string, required bool) string {
	switch v := b.fields[name].(type) {
	case string:
		return v
	case nil:
		if required {
			b.wrong(name, InputMissing, "入力してください。")
		}
	default:
		b.wrong(name, InputInvalidType, "文字列にしてください。")
	}
	return ""
}

// Has reports whether the field is there and not null: PATCH changes only those.
func (b *Body) Has(name string) bool { return b.fields[name] != nil }

// Int is the field's integer; a missing or null field is 0 and, if required, an error.
func (b *Body) Int(name string, required bool) int64 {
	switch v := b.fields[name].(type) {
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		b.wrong(name, InputInvalidType, "整数にしてください。")
	case nil:
		if required {
			b.wrong(name, InputMissing, "入力してください。")
		}
	default:
		b.wrong(name, InputInvalidType, "整数にしてください。")
	}
	return 0
}

// Bool is the field's boolean; a missing or null field is false and, if required, an error.
func (b *Body) Bool(name string, required bool) bool {
	switch v := b.fields[name].(type) {
	case bool:
		return v
	case nil:
		if required {
			b.wrong(name, InputMissing, "入力してください。")
		}
	default:
		b.wrong(name, InputInvalidType, "true か false にしてください。")
	}
	return false
}

// Strings are the elements of an array of strings; a missing or null field is none.
func (b *Body) Strings(name string) []string {
	switch v := b.fields[name].(type) {
	case []any:
		out := make([]string, 0, len(v))
		for i, element := range v {
			s, ok := element.(string)
			if !ok {
				*b.errs = append(*b.errs, InputError{In: "body", Field: b.field(name) + "." + strconv.Itoa(i), Code: InputInvalidType, Message: "文字列にしてください。"})
				continue
			}
			out = append(out, s)
		}
		return out
	case nil:
	default:
		b.wrong(name, InputInvalidType, "配列にしてください。")
	}
	return nil
}

// StringMap is an object whose values are all strings; a missing or null field is empty.
func (b *Body) StringMap(name string) map[string]string {
	switch v := b.fields[name].(type) {
	case map[string]any:
		out := make(map[string]string, len(v))
		for key, element := range v {
			s, ok := element.(string)
			if !ok {
				*b.errs = append(*b.errs, InputError{In: "body", Field: b.field(name) + "." + key, Code: InputInvalidType, Message: "文字列にしてください。"})
				continue
			}
			out[key] = s
		}
		return out
	case nil:
	default:
		b.wrong(name, InputInvalidType, "オブジェクトにしてください。")
	}
	return map[string]string{}
}

// Time is the field's RFC 3339 time; a missing or null field is nil.
func (b *Body) Time(name string) *time.Time {
	switch v := b.fields[name].(type) {
	case string:
		t, err := time.Parse(time.RFC3339, v)
		if err == nil {
			return &t
		}
		b.wrong(name, InputInvalidFormat, "日時（RFC 3339）にしてください。")
	case nil:
	default:
		b.wrong(name, InputInvalidType, "日時（RFC 3339）の文字列にしてください。")
	}
	return nil
}

// Objects are the elements of an array of objects; a missing or null field is none.
func (b *Body) Objects(name string) []*Body {
	switch v := b.fields[name].(type) {
	case []any:
		out := make([]*Body, 0, len(v))
		for i, element := range v {
			path := b.field(name) + "." + strconv.Itoa(i)
			object, ok := element.(map[string]any)
			if !ok {
				*b.errs = append(*b.errs, InputError{In: "body", Field: path, Code: InputInvalidType, Message: "オブジェクトにしてください。"})
				continue
			}
			out = append(out, &Body{path: path, fields: object, errs: b.errs})
		}
		return out
	case nil:
	default:
		b.wrong(name, InputInvalidType, "配列にしてください。")
	}
	return nil
}

// Answered answers 400 with every field of the wrong shape, if there is one.
func (b *Body) Answered(c *gin.Context) bool {
	if len(*b.errs) == 0 {
		return false
	}
	WriteInputErrors(c, *b.errs)
	return true
}
