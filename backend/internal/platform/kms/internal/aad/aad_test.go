package aad

import (
	"bytes"
	"testing"
)

func TestEncodeIsUnambiguous(t *testing.T) {
	if bytes.Equal(Encode(map[string]string{"a": "bc"}), Encode(map[string]string{"ab": "c"})) {
		t.Error("different contexts encode the same")
	}
	if !bytes.Equal(Encode(map[string]string{"x": "1", "y": "2"}), Encode(map[string]string{"y": "2", "x": "1"})) {
		t.Error("the order of the map changes the encoding")
	}
}
