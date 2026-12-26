package app

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

//go:embed portrait72.txt
var portrait string

//go:embed portrait46.txt
var compact string

func banner() {
	if os.Getenv("AUTODEPLOY_NO_ART") != "" {
		return
	}
	h, w := 24, 80
	size := exec.Command("stty", "size")
	size.Stdin = os.Stdin
	if b, e := size.Output(); e == nil {
		fmt.Sscan(string(b), &h, &w)
	}
	if w < 47 {
		return
	}
	art := compact
	if w >= 73 && h >= 38 {
		art = portrait
	}
	if os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb" && os.Getenv("NO_COLOR") == "" {
		fmt.Print("\033[38;5;75m", strings.TrimRight(art, "\n"), "\033[0m\n")
	} else {
		fmt.Print(art)
	}
}
