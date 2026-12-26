package app

import (
	"bufio"
	"os"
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
	input = bufio.NewReader(strings.NewReader("https://github.com/Test/Site.git\n\n"))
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
