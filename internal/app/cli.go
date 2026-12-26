package app

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func (p Project) action(cmd string) {
	if cmd == "add" {
		add(p)
		return
	}
	must(exists(p.file("config.yml")), "unknown project")
	if cmd == "status" {
		if failed := read(p.file("failed-sha")); failed != "" && !exists(p.file("paused")) {
			fmt.Println("Watching for commits after failed revision", failed)
		}
		if msg := read(p.file("last-error")); msg != "" {
			fmt.Println(msg)
		}
		if details := p.lastSite(read(p.file("live"))); details != "" {
			fmt.Printf("%s — last healthy release\n%s\n", p.Name, details)
		}
		fmt.Printf("%s live=%s previous=%s paused=%t pending=%s\n", p.Name, read(p.file("live")), read(p.file("previous")), exists(p.file("paused")), read(p.file("pending")))
		return
	}
	if cmd == "history" {
		fmt.Println(read(p.file("history")))
		return
	}
	l := lock(p.file("lock"))
	defer l.Close()
	switch cmd {
	case "delete":
		p.deleteProject()
		return
	case "pause":
		save(p.file("paused"), "manual")
		return
	case "resume":
		must(!exists(p.file("pending")), "inspect interrupted deployment, then run retry or rollback")
		if exists(p.file("paused")) {
			check(os.Remove(p.file("paused")))
		}
		return
	case "token":
		save(p.file("token"), token())
		return
	case "remove":
		must(exists(p.file("paused")) && !exists(p.file("pending")), "pause first and resolve pending updates")
		check(os.Rename(p.Dir, filepath.Join(root, ".archived-"+p.Name+"-"+strconv.FormatInt(time.Now().Unix(), 10))))
		fmt.Println("Archived project, credentials and releases. Containers unchanged. Revoke unused tokens.")
		return
	}
	decoder := yaml.NewDecoder(strings.NewReader(read(p.file("config.yml"))))
	decoder.KnownFields(true)
	check(decoder.Decode(&p.Config))
	p.validate()
	if cmd == "check" {
		s := p.tip()
		fmt.Println(s, "CI eligible", p.ci(s))
		return
	}
	if cmd == "rollback" {
		p.restore()
		return
	}
	must(cmd == "tick" || cmd == "deploy" || cmd == "retry", "unknown command")
	// Older releases left failed builds paused. Move those markers to the
	// failed revision record while holding the same lock as the timer.
	if reason := read(p.file("paused")); strings.HasPrefix(reason, "failed ") {
		failed := strings.TrimPrefix(reason, "failed ")
		pending := read(p.file("pending"))
		if hash.MatchString(failed) && (pending == "" || pending == failed) {
			save(p.file("failed-sha"), failed)
			if pending != "" && !strings.HasPrefix(read(p.file("last-error")), "Migration failed") {
				check(os.Remove(p.file("pending")))
			}
			check(os.Remove(p.file("paused")))
		}
	}
	if cmd == "retry" {
		save(p.file("paused"), "retry")
		if exists(p.file("pending")) {
			check(os.Remove(p.file("pending")))
		}
		check(os.Remove(p.file("paused")))
	}
	if exists(p.file("paused")) {
		must(cmd == "tick", "paused or interrupted")
		return
	}
	if cmd == "tick" {
		if st, e := os.Stat(p.file("poll")); e == nil && time.Since(st.ModTime()) < time.Duration(p.Interval)*time.Second {
			return
		}
		save(p.file("poll"), "")
	}
	sha := p.tip()
	if exists(p.file("pending")) {
		fmt.Println(p.Name, "watching", sha, "interrupted deployment requires review before switching")
		return
	}
	if cmd == "tick" && sha == read(p.file("failed-sha")) {
		return
	}
	if sha == read(p.file("live")) {
		if cmd != "tick" {
			fmt.Println("Already current")
		}
		return
	}
	if !p.ci(sha) {
		fmt.Println(p.Name, "waiting for successful push CI", sha)
		return
	}
	p.deploy(sha)
}
func Main() {
	syscall.Umask(0077)
	defer func() {
		if e := recover(); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
	}()
	check(os.MkdirAll(root, 0700))
	a := os.Args
	if len(a) == 2 && a[1] == "uninstall" {
		os.Exit(77)
	}
	if len(a) == 1 || len(a) == 2 && a[1] == "menu" {
		menu()
		return
	}
	if len(a) == 2 && a[1] == "advanced" {
		setup(Project{}, true)
		return
	}
	if len(a) == 2 && a[1] == "add" {
		add(Project{})
		return
	}
	if len(a) == 2 && (a[1] == "tick" || a[1] == "list") {
		entries, e := os.ReadDir(root)
		check(e)
		failed := false
		for _, d := range entries {
			if !d.IsDir() || !identifier.MatchString(d.Name()) {
				continue
			}
			cmd := a[1]
			if cmd == "list" {
				cmd = "status"
			}
			if err := attempt(func() { project(d.Name()).action(cmd) }); err != nil {
				fmt.Fprintln(os.Stderr, d.Name(), err)
				failed = true
			}
		}
		if failed {
			os.Exit(1)
		}
		return
	}
	if len(a) != 3 {
		fmt.Println("autodeploy list | add/check/status/deploy/history/pause/resume/retry/rollback/token/remove/delete NAME")
		return
	}
	project(a[2]).action(a[1])
}
