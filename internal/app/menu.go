package app

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func menu() {
	var notice string
	for {
		banner()
		fmt.Println("\nAutoDeploy  |  Projects")
		entries, e := os.ReadDir(root)
		check(e)
		var projects []Project
		for _, d := range entries {
			if d.IsDir() && identifier.MatchString(d.Name()) && exists(project(d.Name()).file("config.yml")) {
				p := project(d.Name())
				projects = append(projects, p)
				fmt.Printf("  %d. %s\n", len(projects), p.summary())
			}
		}
		fmt.Println("1 Add project    2 Advanced setup    3 Check GitHub   4 Deploy")
		fmt.Println("5 History        6 Pause             7 Resume         8 Retry")
		fmt.Println("9 Rollback       T Replace existing project token     U Update AutoDeploy    X Uninstall      0 Exit")
		fmt.Println("P Projects and ports / Remove project")
		if notice != "" {
			fmt.Println(notice)
			notice = ""
		}
		choice := strings.ToLower(ask("Action", "0"))
		// The installing user's launcher confirms and performs removal.
		if choice == "u" || choice == "update" {
			os.Exit(78)
		}
		if choice == "x" || choice == "uninstall" {
			os.Exit(77)
		}
		if choice == "0" || choice == "q" {
			return
		}
		err := attempt(func() {
			if choice == "p" {
				manageProjects(projects)
				return
			}
			if choice == "1" || choice == "2" {
				setup(Project{}, choice == "2")
				return
			}
			cmd := map[string]string{"3": "check", "4": "deploy", "5": "history", "6": "pause", "7": "resume", "8": "retry", "9": "rollback", "t": "token"}[choice]
			must(cmd != "", "Unknown action")
			must(len(projects) > 0, "Add a project first")
			n := 1
			if len(projects) > 1 {
				n, _ = strconv.Atoi(ask("Project number", ""))
			}
			must(n >= 1 && n <= len(projects), "Invalid selection")
			p := projects[n-1]
			if (cmd == "rollback" || cmd == "retry") && !yes(cmd+" "+p.Name+"?") {
				return
			}
			p.action(cmd)
			if cmd == "token" {
				notice = "Updated credentials for " + p.Name + ". Use 1 to add a new repository."
			}
		})
		if err == io.EOF {
			return
		}
		if err != nil {
			notice = fmt.Sprint("Action stopped: ", err)
		}
	}
}
