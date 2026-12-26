package app

import (
	"bufio"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var input = bufio.NewReader(os.Stdin)

func ask(label, def string) string {
	fmt.Printf("%s [%s] ", label, def)
	v, e := input.ReadString('\n')
	check(e)
	if strings.TrimSpace(v) == "" {
		return def
	}
	return strings.TrimSpace(v)
}
func yes(label string) bool { return strings.EqualFold(ask(label, "no"), "yes") }
func token() string {
	stty := func(arg string) { cmd := exec.Command("stty", arg); cmd.Stdin = os.Stdin; check(cmd.Run()) }
	stty("-echo")
	defer stty("echo")
	defer fmt.Println()
	return ask("Fine-grained GitHub token (blank for public)", "")
}
func add(p Project) {
	must(!exists(p.Dir), "project exists")
	tmp, e := os.MkdirTemp(root, ".setup-")
	check(e)
	defer os.RemoveAll(tmp)
	dest := p.Dir
	p.Dir = tmp
	p.Repo = strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(ask("GitHub owner/repo or HTTPS URL", ""), "https://github.com/"), "/"), ".git")
	p.Branch = ask("Branch", "main")
	p.Compose = ask("Compose path in repo", "compose.yml")
	p.Env = ask("Absolute env file outside release (optional)", "")
	p.Workflow = ask("Required push workflow (type none to skip)", "ci.yml")
	if p.Workflow == "none" {
		p.Workflow = ""
	}
	p.Health = ask("HTTP health URL returning 2xx (optional)", "")
	p.Interval, e = strconv.Atoi(ask("Poll interval seconds", "60"))
	check(e)
	p.Backup = ask("Backup shell command before update (optional)", "")
	p.Migrate = ask("Migration shell command before update (optional)", "")
	p.Rollback = yes("Auto-restore last healthy containers on failed update? Only for compatible schemas. Type yes")
	p.validate()
	save(p.file("token"), token())
	sha := p.tip()
	fmt.Println("Remote", sha, "CI eligible", p.ci(sha))
	run("", nil, false, "docker", "compose", "version")
	must(run("", nil, false, "docker", "ps", "-aq", "--filter", "label=com.docker.compose.project="+p.Name) == "", "Compose project already exists. Choose a new isolated stack or plan a manual migration.")
	fmt.Println("This grants trusted branch code access to this Docker host. First deployment starts on the next timer tick when eligible.")
	must(yes("Enable automatic deployment? Type yes"), "cancelled")
	b, e := yaml.Marshal(p.Config)
	check(e)
	save(p.file("config.yml"), string(b))
	check(os.Rename(tmp, dest))
	fmt.Println("Enabled", p.Name)
}
