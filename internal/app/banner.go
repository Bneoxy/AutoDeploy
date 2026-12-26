package app

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"image/png"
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
	if h >= 23 && w >= 38 && showImage() {
		return
	}
	if os.Getenv("AUTODEPLOY_IMAGE") != "ascii" && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb" {
		if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			if preview := blockPortrait(h, w); preview != "" {
				fmt.Print(preview)
				return
			}
		}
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

//go:embed portrait.png.b64
var pngData string

//go:embed portrait.six.b64
var sixData string

func showImage() bool {
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	mode := os.Getenv("AUTODEPLOY_IMAGE")
	if mode == "" {
		if os.Getenv("TMUX") != "" || os.Getenv("STY") != "" {
			return false
		}
		switch {
		case os.Getenv("TERM") == "xterm-kitty":
			mode = "kitty"
		case os.Getenv("TERM_PROGRAM") == "iTerm.app" || os.Getenv("TERM_PROGRAM") == "WezTerm":
			mode = "iterm"
		}
	}
	switch mode {
	case "kitty":
		prefix := "a=T,f=100,q=2,r=14,"
		for data := pngData; len(data) > 0; {
			n := min(4096, len(data))
			more := 0
			if len(data) > n {
				more = 1
			}
			fmt.Printf("\033_G%sm=%d;%s\033\\", prefix, more, data[:n])
			prefix = ""
			data = data[n:]
		}
	case "iterm":
		fmt.Printf("\033]1337;File=inline=1;height=14;preserveAspectRatio=1:%s\a", pngData)
	case "sixel":
		b, e := base64.StdEncoding.DecodeString(sixData)
		if e != nil {
			return false
		}
		fmt.Print(string(b))
	default:
		return false
	}
	fmt.Print("\r\n")
	return true
}

// Average each half-cell over its source pixels, keeping space for menu actions.
func blockPortrait(h, w int) string {
	rows := min(h-10, 36, (w-1)*3/4)
	if rows < 9 {
		return ""
	}
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(pngData)))
	if err != nil {
		return ""
	}
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	cols := min(w-1, rows*2*width/height)
	sample := func(x, y int) int {
		var r, g, b, n int
		for j := y * height / (2 * rows); j < (y+1)*height/(2*rows); j++ {
			for i := x * width / cols; i < (x+1)*width/cols; i++ {
				red, green, blue, _ := img.At(i, j).RGBA()
				r += int(red >> 8)
				g += int(green >> 8)
				b += int(blue >> 8)
				n++
			}
		}
		quant := func(v int) int { return (v/n + 25) / 51 }
		return 16 + 36*quant(r) + 6*quant(g) + quant(b)
	}
	var out strings.Builder
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			fmt.Fprintf(&out, "\033[38;5;%d;48;5;%dm▀", sample(x, 2*y), sample(x, 2*y+1))
		}
		out.WriteString("\033[0m\n")
	}
	return out.String()
}
