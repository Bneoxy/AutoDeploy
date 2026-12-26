package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func (p Project) summary() string {
	var cfg Config
	if yaml.Unmarshal([]byte(read(p.file("config.yml"))), &cfg) != nil {
		return p.Name + " (unreadable config)"
	}
	port := "Compose"
	if cfg.Port != 0 {
		port = strconv.Itoa(cfg.Port)
	}
	state := "waiting"
	if read(p.file("live")) != "" {
		state = "deployed"
	}
	if exists(p.file("failed-sha")) {
		state = "failed, watching"
	}
	if exists(p.file("pending")) {
		state = "pending"
	}
	if exists(p.file("paused")) {
		state = "paused"
	}
	return fmt.Sprintf("%s   %s @ %s   port %s   %s", p.Name, cfg.Repo, cfg.Branch, port, state)
}

func manageProjects(projects []Project) {
	if len(projects) == 0 {
		fmt.Println("No projects yet.")
		return
	}
	for i, p := range projects {
		fmt.Printf("%d. %s\n", i+1, p.summary())
		if sha := read(p.file("live")); hash.MatchString(sha) {
			if site := read(p.release(sha) + "/site.txt"); site != "" {
				fmt.Println(site)
			}
		}
	}
	n, e := strconv.Atoi(ask("Select project to remove (0 back)", "0"))
	if e == nil && n == 0 {
		return
	}
	must(e == nil && n > 0 && n <= len(projects), "Invalid selection")
	projects[n-1].action("delete")
}

// Called under the project lock. Only touch containers with both ownership labels.
func (p Project) deleteProject() {
	fmt.Println(p.summary())
	fmt.Println("Stops and removes this project's containers. Unsaved container files will be lost. Volumes, images and archived settings (including tokens) remain.")
	if !confirmRemoval(p.Name) {
		fmt.Println("Cancelled.")
		return
	}
	owner := read(p.file("owner"))
	ids := strings.Fields(run("", nil, false, "docker", "ps", "-aq", "--no-trunc", "--filter", "label=com.docker.compose.project="+p.Name))
	for _, id := range ids {
		actual := run("", nil, false, "docker", "inspect", "--format", `{{index .Config.Labels "io.autodeploy.owner"}}`, id)
		must(owner != "" && actual == owner, "Container ownership mismatch. Nothing removed.")
	}
	save(p.file("paused"), "removal")
	if len(ids) > 0 {
		run("", nil, true, append([]string{"docker", "stop"}, ids...)...)
		run("", nil, true, append([]string{"docker", "rm"}, ids...)...)
	}
	dest := filepath.Join(root, ".archived-"+p.Name+"-"+strconv.FormatInt(time.Now().UnixNano(), 10))
	check(os.Rename(p.Dir, dest))
	fmt.Printf("Removed %s. Its port reservation is free. Archived files: %s\n", p.Name, dest)
}

func confirmRemoval(name string) bool {
	for {
		switch strings.ToLower(ask(name+"  R Remove / C Cancel", "C")) {
		case "r", "remove", "yes", "y":
			return true
		case "c", "cancel", "n", "no":
			return false
		default:
			fmt.Println("Choose R to remove or C to cancel.")
		}
	}
}
