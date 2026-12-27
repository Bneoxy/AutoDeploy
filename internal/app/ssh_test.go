package app

import (
	"os"
	"testing"
)

func TestDeploySSH(t *testing.T) {
	dir := t.TempDir()
	repo := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SOURCE_REPO", repo)
	check(os.WriteFile(dir+"/ssh", []byte(`#!/bin/bash
set -eu
test -f "$DEPLOY_IDENTITY"
test -f "$DEPLOY_HOSTS"
[[ "$*" == *"StrictHostKeyChecking=yes"* ]]
[[ "$*" == *"git@github.com git-upload-pack 'owner/private.git'"* ]]
exec git-upload-pack "$SOURCE_REPO"
`), 0700))
	git := func(args ...string) string {
		return run(repo, nil, false, append([]string{"git", "-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)...)
	}
	git("init", "-b", "main")
	save(repo+"/index.html", "hello")
	git("add", ".")
	git("commit", "-m", "initial")
	p := Project{Name: "demo", Dir: dir + "/setup", Config: Config{Repo: "owner/private", Branch: "main"}}
	check(os.Mkdir(p.Dir, 0700))
	p.generateSSH()
	info, err := os.Stat(p.file("deploy_key"))
	check(err)
	if info.Mode().Perm()&0077 != 0 || !p.paths()["index.html"] {
		t.Fatal("unsafe key mode or inspection failed")
	}
	check(os.Rename(p.Dir, dir+"/registered"))
	p.Dir = dir + "/registered"
	first := p.tip()
	git("commit", "--allow-empty", "-m", "next")
	if next := p.tip(); next == first || next != git("rev-parse", "HEAD") {
		t.Fatal("missed update")
	}
}
