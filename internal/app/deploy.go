package app

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"gopkg.in/yaml.v3"
	"strings"
	"time"
)

func (p Project) release(sha string) string {
	must(hash.MatchString(sha), "no valid release")
	return p.file("releases/" + sha)
}
func (p Project) checkout(sha string) {
	dir := p.release(sha)
	if exists(dir) {
		must(read(dir+"/commit") == sha, "incomplete release")
		return
	}
	check(os.MkdirAll(p.file("releases"), 0700))
	tmp, e := os.MkdirTemp(p.file("releases"), ".new-")
	check(e)
	defer os.RemoveAll(tmp)
	p.git("clone", "--no-tags", "--single-branch", "--depth=1", "--branch", p.Branch, "--", p.remote(), tmp+"/src")
	must(p.git("-C", tmp+"/src", "rev-parse", "HEAD") == sha, "release superseded")
	check(os.RemoveAll(tmp + "/src/.git"))
	must(!exists(tmp+"/src/.gitmodules"), "submodules unsupported")
	save(tmp+"/commit", sha)
	check(os.Rename(tmp, dir))
}
func (p Project) environment(sha string) []string {
	return []string{"DEPLOY_OVERRIDE=" + p.release(sha) + "/images.json", "IMAGE_TAG=sha-" + sha, "DEPLOY_SHA=" + sha, "COMPOSE_PROJECT_NAME=" + p.Name, "DEPLOY_ENV_FILE=" + p.Env, "DEPLOY_COMPOSE_FILE=" + p.Compose, "COMPOSE_PARALLEL_LIMIT=1"}
}
func (p Project) compose(sha string, pinned bool, show bool, args ...string) string {
	dir := p.release(sha)
	compose := p.Compose
	if p.Source != "" {
		compose = dir + "/generated.json"
	}
	a := []string{"docker", "compose", "-p", p.Name, "-f", compose}
	if exists(dir + "/app-profile") {
		a = append(a, "--profile", "app")
	}
	if pinned {
		a = append(a, "-f", dir+"/images.json")
		if p.Source == "" && p.Port > 0 {
			a = append(a, "-f", dir+"/port.yaml")
		}
	}
	if p.Env != "" {
		a = append(a, "--env-file", p.Env)
	}
	return run(dir+"/src", p.environment(sha), show, append(a, args...)...)
}
func (p Project) hook(sha, cmd string) {
	if cmd != "" {
		run(p.release(sha)+"/src", p.environment(sha), true, "bash", "-euo", "pipefail", "-c", cmd)
	}
}
func (p Project) prepare(sha string) {
	if p.Source != "" {
		p.generate(sha)
	}
	if p.Source == "" && p.Port > 0 && frontendAppProfile(read(p.release(sha)+"/src/"+p.Compose)) {
		save(p.release(sha)+"/app-profile", "app")
		fmt.Println("Enabled Compose app profile for frontend deployment")
	}
	var cfg struct {
		Services map[string]struct {
			Image    string
			Build    any
			Profiles []string
			Ports    []map[string]any
		}
	}
	check(json.Unmarshal([]byte(p.compose(sha, false, false, "config", "--format", "json")), &cfg))
	must(len(cfg.Services) > 0, "no services")
	if p.Source == "" && p.Port > 0 {
		ports := map[string][]map[string]any{}
		for name, s := range cfg.Services {
			ports[name] = s.Ports
		}
		save(p.release(sha)+"/port.yaml", portOverride(ports, p.Port))
	}
	pins := map[string]map[string]any{}
	owner := read(p.file("owner"))
	if owner == "" {
		var b [16]byte
		_, e := rand.Read(b[:])
		check(e)
		owner = fmt.Sprintf("%x", b)
		save(p.file("owner"), owner)
	}
	for name, s := range cfg.Services {
		must(len(s.Profiles) == 0 || (exists(p.release(sha)+"/app-profile") && slices.Contains(s.Profiles, "app")), "unsupported Compose profile for "+name)
		image := "autodeploy-local/" + p.Name + ":" + sha + "-" + fmt.Sprintf("%x", []byte(name))
		must(len(strings.Split(image, ":")[1]) <= 128, "service name too long")
		pins[name] = map[string]any{"image": image, "pull_policy": "never", "labels": map[string]string{"io.autodeploy.owner": owner}}
		if build, ok := s.Build.(map[string]any); ok && build["dockerfile_inline"] == nil && p.Source == "" {
			context, _ := build["context"].(string)
			if filepath.IsAbs(context) {
				file, _ := build["dockerfile"].(string)
				if file == "" {
					file = "Dockerfile"
				}
				if !filepath.IsAbs(file) {
					file = filepath.Join(context, file)
				}
				if !exists(file) {
					dir := directory(p.release(sha)+"/src", context)
					df, _ := generatedFile(dir, filepath.Join(dir, "AutoDeploy.v7.Dockerfile"))
					pins[name]["build"] = map[string]string{"dockerfile": df}
				}
			}
		}
		if s.Build == nil {
			must(s.Image != "", "missing service image")
			p.compose(sha, false, true, "pull", name)
			run("", nil, true, "docker", "image", "tag", s.Image, image)
		}
	}
	data, e := json.Marshal(map[string]any{"services": pins})
	check(e)
	save(p.release(sha)+"/images.json", string(data))
	p.compose(sha, true, true, "config", "-q")
	p.compose(sha, true, true, "build")
}
func (p Project) up(sha string) {
	p.compose(sha, true, true, "up", "-d", "--no-build", "--pull", "never", "--wait", "--wait-timeout", "180", "--remove-orphans")
	if p.Source != "" && p.Health == "" {
		p.Health = p.address()
	}
	if p.Health == "" {
		return
	}
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	reason := "no HTTP response"
	for i := 0; i < 6; i++ {
		res, e := client.Get(p.Health)
		if e == nil {
			res.Body.Close()
			reason = res.Status
			if res.StatusCode >= 200 && res.StatusCode < 300 {
				return
			}
		}
		time.Sleep(5 * time.Second)
	}
	panic("HTTP health check failed: " + reason)
}
func (p Project) mark(sha, old string) {
	if old != "" && old != sha {
		save(p.file("previous"), old)
	}
	save(p.file("live"), sha)
	_ = os.Remove(p.file("last-error"))
	_ = os.Remove(p.file("failed-sha"))
	p.event("healthy " + sha)
	check(os.Remove(p.file("pending")))
	p.announce(sha)
}
func (p Project) restore() {
	old := read(p.file("live"))
	target := read(p.file("previous"))
	if exists(p.file("pending")) {
		target = old
	}
	must(hash.MatchString(target) && exists(filepath.Join(p.release(target), "images.json")), "no saved release")
	save(p.file("paused"), "manual rollback")
	save(p.file("pending"), target)
	p.event("restoring " + target)
	p.up(target)
	p.mark(target, old)
}
func (p Project) deploy(sha string) {
	old := read(p.file("live"))
	p.event("starting " + sha)
	save(p.file("pending"), sha)
	switched := false
	stage := "Checkout"
	failure := attempt(func() {
		p.checkout(sha)
		stage = "Build"
		p.prepare(sha)
		stage = "Recheck"
		must(p.tip() == sha && p.ci(sha), "release superseded")
		stage = "Startup"
		if old == "" {
			for _, id := range strings.Fields(run("", nil, false, "docker", "ps", "-aq", "--filter", "label=com.docker.compose.project="+p.Name)) {
				actual := run("", nil, false, "docker", "inspect", "--format", `{{index .Config.Labels "io.autodeploy.owner"}}`, id)
				must(actual != "" && actual == read(p.file("owner")), "existing containers require review")
			}
		}
		stage = "Backup"
		p.hook(sha, p.Backup)
		stage = "Migration"
		p.hook(sha, p.Migrate)
		stage = "Startup"
		switched = true
		p.up(sha)
	})
	if failure != nil {
		if failure == "release superseded" {
			check(os.Remove(p.file("pending")))
			p.event("skipped superseded release " + sha)
			return
		}
		save(p.file("failed-sha"), sha)
		if stage != "Migration" {
			check(os.Remove(p.file("pending")))
		}
		report := p.diagnose(stage, failure)
		save(p.file("last-error"), report)
		p.event(fmt.Sprint("failed ", sha, " ", report))
		if switched && p.Rollback && old != "" {
			p.event("restoring " + old)
			p.up(old)
			p.event("restored " + old)
			p.announce(old)
		}
		panic(report)
	}
	p.mark(sha, old)
}

func frontendAppProfile(raw string) bool {
	var doc struct {
		Services map[string]struct {
			Profiles []string
		}
	}
	return yaml.Unmarshal([]byte(raw), &doc) == nil && slices.Contains(doc.Services["frontend"].Profiles, "app")
}
