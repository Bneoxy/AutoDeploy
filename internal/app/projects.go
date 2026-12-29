package app

import (
	"fmt"
	"net"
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
	live := read(p.file("live"))
	if live != "" {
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
	summary := fmt.Sprintf("%s   %s @ %s   port %s   %s", p.Name, cfg.Repo, cfg.Branch, port, state)
	var websites string
	if hash.MatchString(live) {
		// Discovery is best effort. A broken report must never block project management.
		_ = attempt(func() {
			websites = websiteLines(p.lastSite(live))
		})
	}
	if websites == "" {
		websites = configuredWebsite(cfg)
	}
	return summary + websites
}

func configuredWebsite(cfg Config) string {
	if lines := websiteLines(healthOrigin(cfg.Health)); lines != "" {
		return lines + " (configured)"
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return "\n     Website: unavailable (no published web port detected)"
	}
	ip := net.ParseIP(cfg.Bind)
	if ip == nil || ip.IsUnspecified() {
		ip = net.IPv4(127, 0, 0, 1)
		_ = attempt(func() { ip = net.ParseIP(serverIP()) })
	}
	addr := net.JoinHostPort(ip.String(), strconv.Itoa(cfg.Port))
	return websiteLines("Site: http://" + addr + "/") + " (unverified)"
}

func websiteLines(report string) string {
	var lines string
	seen := map[string]bool{}
	for _, line := range strings.Split(report, "\n") {
		raw, ok := strings.CutPrefix(line, "Site: ")
		if !ok {
			continue
		}
		clean := healthOrigin(raw)
		origin, _, _ := strings.Cut(clean, "\n")
		if origin == "" || seen[origin] {
			continue
		}
		seen[origin] = true
		scope := ""
		for _, label := range []string{"(VPS only)", "(private network)"} {
			if strings.Contains(clean, label) {
				scope = " " + label
			}
		}
		lines += "\n     Website: " + strings.TrimPrefix(origin, "Site: ") + scope
	}
	return lines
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
