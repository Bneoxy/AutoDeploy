package app

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"testing"
)

func TestImageAssets(t *testing.T) {
	b, e := base64.StdEncoding.DecodeString(pngData)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = png.Decode(bytes.NewReader(b)); e != nil {
		t.Fatal(e)
	}
	b, e = base64.StdEncoding.DecodeString(sixData)
	if e != nil || !bytes.HasPrefix(b, []byte("\033P")) || !bytes.HasSuffix(b, []byte("\033\\")) {
		t.Fatal("invalid SIXEL frame")
	}
}
