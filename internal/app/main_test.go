package app

import (
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGate(t *testing.T) {
	good := Run{"abc", "main", 1, "completed", "success", "push"}
	if !ready([]Run{good}, "main", "abc") {
		t.Fatal()
	}
	for _, r := range []Run{{"other", "main", 2, "completed", "success", "push"}, {"abc", "dev", 2, "completed", "success", "push"}, {"abc", "main", 2, "completed", "success", "pull_request"}} {
		if ready([]Run{r}, "main", "abc") {
			t.Fatal()
		}
	}
	bad := good
	bad.Number++
	bad.Conclusion = "failure"
	if ready([]Run{bad, good}, "main", "abc") {
		t.Fatal()
	}
}
func TestGuards(t *testing.T) {
	for _, s := range []string{"../me", "/tmp", "bad name", "-bad"} {
		if attempt(func() { project(s) }) == nil {
			t.Fatal(s)
		}
	}
	p := t.TempDir() + "/lock"
	defer lock(p).Close()
	if attempt(func() { lock(p) }) == nil {
		t.Fatal()
	}
}
func TestDeployment(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PATH", tmp+":"+os.Getenv("PATH"))
	p := Project{Name: "demo", Dir: tmp, Config: Config{Repo: "test/repo", Branch: "main", Compose: "compose.yml", Rollback: true}}
	check(os.WriteFile(tmp+"/git", []byte(`#!/bin/bash
case " $* " in
 *" check-ref-format "*) exit 0;;
 *" ls-remote "*) echo "$TIP refs/heads/main";;
 *" clone "*) mkdir -p "${!#}/.git";;
 *" rev-parse "*) echo "$TIP";;
 *) exit 2;;
esac
`), 0700))
	check(os.WriteFile(tmp+"/docker", []byte(`#!/bin/bash
case " $* " in
 *" config --format json "*) echo '{"services":{"app":{"build":{}},"db":{"image":"postgres:18"}}}';;
 *" up "*) echo "$DEPLOY_SHA" >> "$TRACE"; [[ "$FAIL" != "$DEPLOY_SHA" ]];;
 *) exit 0;;
esac
`), 0700))
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	t.Setenv("TRACE", tmp+"/trace")
	t.Setenv("TIP", a)
	p.deploy(a)
	t.Setenv("TIP", b)
	t.Setenv("FAIL", b)
	if attempt(func() { p.deploy(b) }) == nil {
		t.Fatal()
	}
	if read(tmp+"/trace") != a+"\n"+b+"\n"+a || exists(tmp+"/paused") || read(tmp+"/failed-sha") != b || read(tmp+"/live") != a || exists(tmp+"/pending") {
		t.Fatal("restore")
	}
	t.Setenv("FAIL", "")
	p.Migrate = "exit 9"
	if attempt(func() { p.deploy(b) }) == nil || !exists(tmp+"/pending") || read(filepath.Join(tmp, "live")) != a {
		t.Fatal("migration failure")
	}
	p.Migrate = ""
	p.Interval = 60
	cfg, e := yaml.Marshal(p.Config)
	check(e)
	save(p.file("config.yml"), string(cfg))
	save(p.file("last-error"), "Build failed for demo")
	save(p.file("paused"), "failed "+b)
	save(p.file("pending"), b)
	p.action("tick")
	if exists(p.file("paused")) || exists(p.file("pending")) || read(p.file("live")) != a {
		t.Fatal("retry loop or stale pause")
	}
	check(os.Remove(p.file("poll")))
	c := strings.Repeat("c", 40)
	t.Setenv("TIP", c)
	p.action("tick")
	if read(p.file("live")) != c || exists(p.file("failed-sha")) {
		t.Fatal("new commit not deployed")
	}
	p.action("pause")
	t.Setenv("TIP", a)
	p.action("tick")
	if read(p.file("live")) != c {
		t.Fatal("ignored manual pause")
	}
}

func TestExampleSettings(t *testing.T) {
	var c Config
	decoder := yaml.NewDecoder(strings.NewReader(read("../../docs/config.example.yml")))
	decoder.KnownFields(true)
	if err := decoder.Decode(&c); err != nil {
		t.Fatal(err)
	}
	c.validate()
	c.Compose = "../escape.yml"
	if attempt(c.validate) == nil {
		t.Fatal("escaped release directory")
	}
}
