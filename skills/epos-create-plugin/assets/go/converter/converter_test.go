package converter

import (
	"bytes"
	"testing"
)

func TestConvert(t *testing.T) {
	got, err := Convert([]byte("sample"))
	if err != nil || !bytes.Equal(got, []byte("sample")) {
		t.Fatalf("Convert() = %q, %v", got, err)
	}
	if _, err := Convert(nil); err == nil {
		t.Fatal("empty input must fail")
	}
}
