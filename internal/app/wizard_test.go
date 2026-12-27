package app

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestQuickSetup(t *testing.T) {
	prevRoot, prevInput := root, input
	defer func() { root = prevRoot; input = prevInput }()
	root = t.TempDir()
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	run(root, nil, false, "git", "init", "-b", "trunk", "source")
	save(root+"/source/compose.yaml", "services: {}")
	run(root+"/source", nil, false, "git", "add", ".")
	run(root+"/source", nil, false, "git", "-c", "user.name=Demo", "-c", "user.email=demo@example.org", "commit", "-qm", "fixture")
	t.Setenv("SOURCE", root+"/source")
	check(os.WriteFile(root+"/git", []byte(`#!/bin/bash
args=()
for arg in "$@"; do
 if [[ "$arg" == https://github.com/Test/Site.git ]]; then arg="$SOURCE"; fi
 args+=("$arg")
done
exec /usr/bin/git "${args[@]}"
`), 0700))
	check(os.WriteFile(root+"/docker", []byte(`#!/bin/bash
if [[ " $* " == *" config --format json "* ]]; then echo '{"services":{"web":{"build":{}}}}'; fi
`), 0700))
	input = bufio.NewReader(strings.NewReader("https://github.com/Test/Site.git\n\n\n"))
	add(Project{})
	cfg := read(root + "/site/config.yml")
	for _, expected := range []string{"repo: Test/Site", "branch: trunk", "compose: compose.yaml", "interval: 60", "rollback: false"} {
		if !strings.Contains(cfg, expected) {
			t.Fatal(cfg)
		}
	}
}
func TestMenu(t *testing.T) {
	old := input
	defer func() { input = old }()
	input = bufio.NewReader(strings.NewReader("a\nnone\n\n90\n\n\ny\nn\nyes\n"))
	p := Project{Config: Config{Workflow: "ci.yml", Interval: 60}}
	p.confirm()
	if !p.Rollback || p.Workflow != "" || p.Interval != 90 {
		t.Fatal(p.Config)
	}
}
func TestComposeChoices(t *testing.T) {
	paths := composeChoices(map[string]bool{"example/compose.yml": true, "docker-compose.yaml": true, "ignore.txt": true})
	if strings.Join(paths, ",") != "docker-compose.yaml,example/compose.yml" {
		t.Fatal(paths)
	}
}

func TestManageProjects(t *testing.T) {
	old, reader := root, input
	defer func() { root = old; input = reader }()
	root = t.TempDir()
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	t.Setenv("LOG", root+"/calls")
	check(os.WriteFile(root+"/docker", []byte(`#!/bin/sh
case "$1" in
 ps) echo container1 ;;
 inspect) echo "$OWNER" ;;
 *) echo "$*" >>"$LOG" ;;
esac
`), 0700))
	for i, name := range []string{"site", "site-2"} {
		p := project(name)
		check(os.Mkdir(p.Dir, 0700))
		save(p.file("config.yml"), "port: "+[]string{"18081", "18082"}[i])
		save(p.file("owner"), "test")
	}
	if nextName("site") != "site-3" {
		t.Fatal("duplicate name")
	}
	input = bufio.NewReader(strings.NewReader("18081\n65536\n18083\n"))
	p := Project{Config: Config{Source: ".", Bind: "127.0.0.1"}}
	p.choosePort()
	if p.Port != 18083 {
		t.Fatal(p.Port)
	}
	sites := []Project{project("site"), project("site-2")}
	input = bufio.NewReader(strings.NewReader("1\n\n1\nr\n1\nR\n"))
	manageProjects(sites)
	t.Setenv("OWNER", "foreign")
	if attempt(func() { manageProjects(sites) }) == nil || exists(root+"/calls") || exists(sites[0].file("paused")) {
		t.Fatal("ownership check")
	}
	t.Setenv("OWNER", "test")
	manageProjects(sites)
	if read(root+"/calls") != "stop container1\nrm container1" || reservedPorts()[18081] || !reservedPorts()[18082] {
		t.Fatal("wrong project removed")
	}
}
func TestPortOverride(t *testing.T) {
	m := map[string]any{"published": "8000", "host_ip": "127.0.0.1", "target": 80, "protocol": "tcp"}
	ports := map[string][]map[string]any{"web": {m}}
	result := portOverride(ports, 9000)
	if !strings.Contains(result, "127.0.0.1") || strings.Contains(result, "8000") || !strings.Contains(result, "9000") {
		t.Fatal(result)
	}
	ports["db"] = []map[string]any{m}
	if attempt(func() { portOverride(ports, 9001) }) == nil {
		t.Fatal("ambiguous mapping")
	}
}

func TestDockerGeneratedPorts(t *testing.T) {
	if os.Getenv("AUTODEPLOY_TEST_DOCKER") != "1" {
		t.Skip("requires Docker")
	}
	old, reader := root, input
	defer func() { root = old; input = reader }()
	root = t.TempDir()
	sha := strings.Repeat("c", 40)
	for i, name := range []string{"ad-port-test", "ad-port-test-2"} {
		p := project(name)
		p.Compose = "compose.yaml"
		p.Port = 18101 + i
		src := p.release(sha) + "/src"
		check(os.MkdirAll(src, 0700))
		save(p.file("config.yml"), "port: "+strconv.Itoa(p.Port))
		save(src+"/compose.yaml", "services:\n  web:\n    image: nginx:alpine\n    ports: ['127.0.0.1:18100:80']")
		defer func() {
			if exists(p.file("config.yml")) && exists(p.release(sha)+"/images.json") {
				p.compose(sha, true, true, "down")
			}
		}()
		p.prepare(sha)
		p.up(sha)
		run("", nil, false, "curl", "--retry", "5", "--retry-connrefused", "-fsS", fmt.Sprintf("http://127.0.0.1:%d/", p.Port))
	}
	input = bufio.NewReader(strings.NewReader("r\n"))
	project("ad-port-test").action("delete")
	run("", nil, false, "curl", "-fsS", "http://127.0.0.1:18102/")
	if !portFree("127.0.0.1", 18101, reservedPorts()) {
		t.Fatal("port not released")
	}
}

func TestRemovalChoices(t *testing.T) {
	old := input
	defer func() { input = old }()
	for answer, want := range map[string]bool{"R": true, "r": true, "Yes": true, "YES": true, "yes": true, "C": false, "c": false, "": false, "invalid\nC": false, "No": false} {
		input = bufio.NewReader(strings.NewReader(answer + "\n"))
		if confirmRemoval("demo") != want {
			t.Errorf("unexpected result for %q", answer)
		}
	}
}

func TestFrontendStackPort(t *testing.T) {
	ports := map[string][]map[string]any{
		"frontend": {{"target": 3000, "published": "3000", "protocol": "tcp"}},
		"backend":  {{"target": 8080, "published": "5000"}},
		"postgres": {{"target": 5432, "published": "5432"}},
		"mailpit":  {{"target": 1025}, {"target": 8025}},
	}
	result := portOverride(ports, 1111)
	for _, want := range []string{`"published":"1111"`, `"target":3000`, `"frontend":`} {
		if !strings.Contains(result, want) {
			t.Fatal(result)
		}
	}
	if strings.Count(result, "ports: !override []") != 3 {
		t.Fatal(result)
	}
}

const profileStack = `services:
  db:
    image: nginx:alpine
    ports: ["5432:80"]
  backend:
    image: nginx:alpine
    profiles: ["app"]
    ports: ["5000:80"]
  frontend:
    image: nginx:alpine
    profiles: ["app"]
    depends_on: [backend]
    ports: ["127.0.0.1:3000:80"]
`

func TestAppProfile(t *testing.T) {
	if !frontendAppProfile(profileStack) || frontendAppProfile(strings.ReplaceAll(profileStack, "app", "debug")) {
		t.Fatal("wrong frontend profile")
	}
}

func TestDockerGeneratedAppProfile(t *testing.T) {
	if os.Getenv("AUTODEPLOY_TEST_DOCKER") != "1" {
		t.Skip("requires Docker")
	}
	p := Project{Name: "ad-profile-test", Dir: t.TempDir()}
	p.Compose, p.Port = "compose.yaml", 18103
	sha := strings.Repeat("a", 40)
	src := p.release(sha) + "/src"
	check(os.MkdirAll(src, 0700))
	save(src+"/compose.yaml", profileStack)
	p.prepare(sha)
	defer p.compose(sha, true, true, "down")
	p.up(sha)
	run("", nil, false, "curl", "--retry", "5", "--retry-connrefused", "-fsS", "http://127.0.0.1:18103/")
}
