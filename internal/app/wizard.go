package app

import (
	"bufio"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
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
func yes(label string) bool { v := strings.ToLower(ask(label, "no")); return v == "yes" || v == "y" }
func token() string {
	stty := func(arg string) { cmd := exec.Command("stty", arg); cmd.Stdin = os.Stdin; check(cmd.Run()) }
	stty("-echo")
	defer stty("echo")
	defer fmt.Println()
	return ask("Fine-grained GitHub token (blank for public)", "")
}

func repoName(s string) string {
	s = strings.TrimSuffix(strings.TrimSpace(s), "/")
	for _, prefix := range []string{"https://github.com/", "git@github.com:"} {
		s = strings.TrimPrefix(s, prefix)
	}
	return strings.TrimSuffix(s, ".git")
}
func defaultName(repo string) string {
	name := regexp.MustCompile("[^a-z0-9_-]+").ReplaceAllString(strings.ToLower(filepath.Base(repo)), "-")
	name = strings.TrimLeft(name, "-_")
	if len(name) > 48 {
		name = name[:48]
	}
	return name
}

// Query HEAD before asking for a branch. Public projects need no credential.
func (p Project) discover() string {
	return p.discoverWith(func() string {
		for {
			switch strings.ToLower(ask("Private repository access: S SSH deploy key / T token / C cancel", "s")) {
			case "s", "ssh":
				p.prepareSSH()
				return ""
			case "t", "token":
				fmt.Println("Grant Contents: Read for " + p.Repo + ". Enter cancels.")
				return token()
			case "c", "cancel":
				panic("cancelled")
			}
		}
	})
}

func (p Project) discoverWith(prompt func() string) string {
	var refs, candidate string
	for {
		err := attempt(func() {
			refs = p.gitWithToken(candidate, "ls-remote", "--symref", p.remote(), "HEAD")
		})
		if err == nil {
			must(refs != "", "No default branch found. Push a commit and set the default branch on GitHub.")
			if candidate != "" {
				save(p.file("token"), candidate)
				fmt.Println("Verified access to " + p.Repo)
			}
			break
		}
		if exists(p.file("deploy_key")) {
			fmt.Println("SSH access failed. Check the key and repository, then retry with the same key.")
			p.confirmSSH()
			continue
		}
		if candidate == "" {
			fmt.Println("Cannot read " + p.Repo + " anonymously. Check the URL and network.")
		} else {
			fmt.Printf("Cannot read %s with that token. Check the URL, network, token expiration and organization approval.\n", p.Repo)
		}

		candidate = strings.TrimSpace(prompt())
		if exists(p.file("deploy_key")) {
			continue
		}
		must(candidate != "", "cancelled")
		if fields := strings.Fields(candidate); len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
			candidate = fields[1]
		}
	}
	f := strings.Fields(refs)
	if len(f) > 2 && f[0] == "ref:" {
		return strings.TrimPrefix(f[1], "refs/heads/")
	}
	return "main"
}
func (p Project) paths() map[string]bool {
	// Only fetch the commit and tree. Do not execute or check out application code here.
	p.git("clone", "--quiet", "--no-tags", "--filter=blob:none", "--no-checkout", "--single-branch", "--depth=1", "--branch", p.Branch, "--", p.remote(), "inspect")
	defer os.RemoveAll(p.file("inspect"))
	files := map[string]bool{}
	for _, line := range strings.Split(p.git("-C", "inspect", "ls-tree", "-r", "HEAD"), "\n") {
		meta, name, ok := strings.Cut(line, "\t")
		if ok && strings.HasPrefix(meta, "100") {
			files[name] = true
		}
	}
	return files
}
func composeChoices(files map[string]bool) []string {
	var choices []string
	for path := range files {
		name := strings.ToLower(filepath.Base(path))
		if (strings.HasPrefix(name, "compose.") || strings.HasPrefix(name, "docker-compose.") || strings.HasPrefix(name, "docker-compose-")) && (strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml")) {
			choices = append(choices, path)
		}
	}
	sort.Strings(choices)
	return choices
}
func (p *Project) advanced() {
	p.Workflow = ask("Required push workflow (none to disable)", p.Workflow)
	if strings.EqualFold(p.Workflow, "none") {
		p.Workflow = ""
	}
	p.Health = ask("HTTP health URL (optional)", p.Health)
	for {
		n, e := strconv.Atoi(ask("Poll interval in seconds", strconv.Itoa(p.Interval)))
		if e == nil && n >= 60 {
			p.Interval = n
			break
		}
		fmt.Println("Enter at least 60 seconds.")
	}
	p.Backup = ask("Backup command (optional)", p.Backup)
	p.Migrate = ask("Migration command (optional)", p.Migrate)
	p.Rollback = yes("Restore previous containers on failure? Only for compatible schemas")
	if yes("Set or replace the GitHub token?") {
		save(p.file("token"), token())
	}
}
func (p *Project) confirm() {
	for {
		ci := p.Workflow
		if ci == "" {
			ci = "off"
		}
		fmt.Printf("\n%s  |  %s @ %s  |  %s\nCI: %s  |  Poll: %ds  |  Rollback: %t\n", p.Name, p.Repo, p.Branch, p.Compose, ci, p.Interval, p.Rollback)
		fmt.Println("Only enable trusted code. The next eligible commit can control this Docker host.")
		switch strings.ToLower(ask("Enable? (y)es / (a)dvanced / (n)o", "n")) {
		case "yes", "y":
			return
		case "advanced", "a":
			p.advanced()
		case "no", "n":
			panic("cancelled")
		default:
			fmt.Println("Use y, a or n.")
		}
	}
}
func add(p Project) { setup(p, false) }
func setup(p Project, advanced bool) {
	fmt.Println("AutoDeploy  /  Add trusted repository")
	fmt.Println("Submitting the port enables automatic deployment. Trusted code has Docker access.")
	fmt.Println("Generated sites publish HTTP on this server. Press Ctrl+C to cancel.")
	for {
		p.Repo = repoName(ask("1/3  GitHub repository", ""))
		if repoPattern.MatchString(p.Repo) {
			break
		}
		fmt.Println("Example: Bneoxy/AutoDeploy")
	}
	if p.Name == "" {
		p.Name = nextName(defaultName(p.Repo))
	}
	dest := project(p.Name).Dir
	must(!exists(dest), "project exists. Use autodeploy add NAME with a unique name")
	tmp, e := os.MkdirTemp(root, ".setup-")
	check(e)
	defer os.RemoveAll(tmp)
	p.Dir = tmp
	branch := p.discover()
	for {
		p.Branch = ask("2/3  Branch", branch)
		if !strings.HasPrefix(p.Branch, "-") && attempt(func() { p.tip() }) == nil {
			break
		}
		fmt.Println("Branch unavailable. Try " + branch + " or press Ctrl+C to cancel.")
	}
	files := p.paths()
	if !advanced {
		p.auto(files)
		p.choosePort()
	} else {
		choices := composeChoices(files)
		def := ""
		if len(choices) == 1 {
			def = choices[0]
		} else if len(choices) > 1 {
			for i, c := range choices {
				fmt.Printf("  %d. %s\n", i+1, c)
			}
			fmt.Println("Enter the number or path of the intended Compose file.")
		}
		for {
			p.Compose = filepath.Clean(ask("Compose path (auto to generate)", def))
			if p.Compose == "auto" {
				d := filepath.Clean(ask("Application directory", "."))
				must(filepath.IsLocal(d) && (files[filepath.Join(d, "Dockerfile")] || files[filepath.Join(d, "package.json")] || files[filepath.Join(d, "index.html")]), "application directory not found")
				p.Source = d
				p.Compose = "generated.json"
				p.Bind = serverIP()
				p.Port = availablePort(p.Bind)
				p.choosePort()
				break
			}
			if n, e := strconv.Atoi(p.Compose); e == nil && n > 0 && n <= len(choices) {
				p.Compose = choices[n-1]
			}
			if files[p.Compose] && filepath.IsLocal(p.Compose) {
				break
			}
			fmt.Println("File missing from this branch. Enter its repository path.")
		}
		for {
			p.Env = ask("Environment file on VPS (Enter to skip)", "")
			if p.Env == "" {
				break
			}
			if strings.HasPrefix(p.Env, "~/") {
				p.Env = filepath.Join(home, p.Env[2:])
			}
			st, err := os.Stat(p.Env)
			if filepath.IsAbs(p.Env) && err == nil && st.Mode().IsRegular() {
				break
			}
			fmt.Println("Enter an existing absolute path or ~/filename.")
		}
	}
	p.Interval = 60
	p.detectWorkflow(files)
	run("", nil, false, "docker", "compose", "version")
	must(run("", nil, false, "docker", "ps", "-aq", "--filter", "label=com.docker.compose.project="+p.Name) == "", "existing Docker project, automatic takeover refused")
	if advanced {
		p.confirm()
	} else {
		fmt.Printf("Project %s, branch %s, Compose %s, CI workflow %q\n", p.Name, p.Branch, p.Compose, p.Workflow)
	}
	p.validate()
	if p.Workflow != "" && exists(p.file("deploy_key")) && read(p.file("token")) == "" {
		panic("Private Actions checks require a separate Actions read token. Leave the workflow disabled for SSH-only deployment.")
	}
	if p.Workflow != "" && !p.ci(p.tip()) {
		fmt.Println("Waiting for successful push CI.")
	}
	b, e := yaml.Marshal(p.Config)
	check(e)
	save(p.file("config.yml"), string(b))

	func() {
		guard := lock(filepath.Join(root, ".registration.lock"))
		defer guard.Close()
		must(!exists(dest), "Project name just taken. Add again.")
		if p.Port != 0 {
			must(portFree(p.Bind, p.Port, reservedPorts()), "Port just taken. Add again with another port.")
		}
		check(os.Rename(tmp, dest))
	}()
	fmt.Println("Registered", p.Name)
	project(p.Name).action("deploy")

}

func nextName(base string) string {
	name := base
	for i := 2; exists(project(name).Dir); i++ {
		suffix := "-" + strconv.Itoa(i)
		name = base[:min(len(base), 48-len(suffix))] + suffix
	}
	return name
}

func (p *Project) choosePort() {
	def := strconv.Itoa(p.Port)
	if p.Source == "" {
		fmt.Println("Enter keeps Compose ports. A custom port publishes only frontend on multi-service stacks with one frontend TCP mapping.")
		def = "compose"
	} else if p.Port == 0 {
		def = ""
	}
	for {
		value := ask("3/3  VPS port", def)
		if p.Source == "" && value == "compose" {
			return
		}
		n, e := strconv.Atoi(value)
		if e != nil || n < 1 || n > 65535 {
			fmt.Println("Enter a port from 1 to 65535.")
			continue
		}
		if !portFree(p.Bind, n, reservedPorts()) {
			fmt.Printf("Port %d is reserved or unavailable. Choose another.\n", n)
			continue
		}
		p.Port = n
		return
	}
}

func (p *Project) detectWorkflow(files map[string]bool) {
	if p.Workflow != "" {
		return
	}
	for _, w := range []string{"ci.yml", "ci.yaml"} {
		if !files[".github/workflows/"+w] {
			continue
		}
		if exists(p.file("deploy_key")) && read(p.file("token")) == "" {
			fmt.Println("SSH setup: deploying without waiting for GitHub Actions. Advanced setup can enable checks with an Actions read token.")
			return
		}
		p.Workflow = w
		return
	}
}
