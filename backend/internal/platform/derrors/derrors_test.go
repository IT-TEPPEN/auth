package derrors

import (
	"errors"
	"testing"
)

var errCause = errors.New("cause")

func op(fail bool) (err error) {
	defer Wrap(&err, "Op(%d)", 7)
	if fail {
		return errCause
	}
	return nil
}

func TestWrap(t *testing.T) {
	if err := op(false); err != nil {
		t.Errorf("nil が包まれました: %v", err)
	}
	err := op(true)
	if err == nil || err.Error() != "Op(7): cause" || !errors.Is(err, errCause) {
		t.Errorf("err = %v", err)
	}
}
