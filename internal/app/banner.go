package app

import (
	"fmt"
	"os"
)

func banner() {
	if os.Getenv("AUTODEPLOY_NO_ART") != "" {
		return
	}
	if os.Getenv("AUTODEPLOY_IMAGE") == "ascii" || os.Getenv("TERM") == "dumb" {
		fmt.Println("AutoDeploy")
		return
	}
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "" {
		fmt.Println("🚀  AutoDeploy")
		return
	}
	fmt.Println("🚀  \033[1mAuto\033[36mDeploy\033[0m")
}
