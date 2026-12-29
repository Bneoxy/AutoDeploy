package app

import (
	"fmt"
	"os"
	"os/exec"
)

const headset = `         .-"""""""-.
       .'  .-----.  '.
      /  .'  /\   '.  \
     /  /___/  \__  \  \
    |  /  __    __'-.\  |
   [| |  'o'    'o'  | |]   AutoDeploy
   [| |   "      "   | |]   ----------
    |  \    \__/    /--o
    /   '._      _.'   \
   /___/   '-..-'   \___\`

func banner() {
	if os.Getenv("AUTODEPLOY_NO_ART") != "" {
		return
	}
	h, w := 24, 80
	size := exec.Command("stty", "size")
	size.Stdin = os.Stdin
	if b, err := size.Output(); err == nil {
		fmt.Sscan(string(b), &h, &w)
	}
	if w < 40 || h < 21 || os.Getenv("AUTODEPLOY_IMAGE") == "compact" {
		fmt.Println("AutoDeploy")
		return
	}
	fmt.Println(headset)
}
