package app

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"strings"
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

func TestBlockPortrait(t *testing.T) {
	for _, size := range [][2]int{{24, 80}, {32, 30}, {60, 120}} {
		out := blockPortrait(size[0], size[1])
		if !strings.Contains(out, "▀") || strings.Count(out, "\n") > size[0]-10 || !strings.HasSuffix(out, "\033[0m\n") {
			t.Fatal(size)
		}
	}
	if blockPortrait(8, 20) != "" {
		t.Fatal("too small")
	}
}
