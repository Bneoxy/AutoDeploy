package app

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Config struct {
	Source, Bind                                 string `yaml:",omitempty"`
	Port                                         int    `yaml:",omitempty"`
	Repo, Branch, Compose, Env, Workflow, Health string
	Interval                                     int
	Backup, Migrate                              string
	Rollback                                     bool
}

var home, _ = os.UserHomeDir()
var root = filepath.Join(home, ".local/share/autodeploy")
var identifier = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,47}$")
var repoPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_][A-Za-z0-9_.-]*$")
var hash = regexp.MustCompile("^[0-9a-f]{40}$")

func (c Config) validate() {
	if c.Source != "" {
		must(filepath.IsLocal(c.Source) && c.Port > 0 && c.Port <= 65535, "invalid generated project")
	}
	must(repoPattern.MatchString(c.Repo), "Use owner/repository")
	must(!strings.HasPrefix(c.Branch, "-") && c.Branch != "", "invalid branch")
	run("", nil, false, "git", "check-ref-format", "refs/heads/"+c.Branch)
	must(filepath.IsLocal(c.Compose) && c.Compose != ".", "Compose path must be relative")
	must(c.Interval >= 60, "minimum interval 60 seconds")
	if c.Env != "" {
		must(filepath.IsAbs(c.Env), "use an absolute env file path")
		st, e := os.Stat(c.Env)
		check(e)
		must(st.Mode().IsRegular(), "expected env file")
	}
	if c.Health != "" {
		u, e := url.Parse(c.Health)
		check(e)
		must(u.Host != "" && u.User == nil && (u.Scheme == "http" || u.Scheme == "https"), "invalid health URL")
	}
}

type Project struct {
	Name, Dir string
	Config
}

func project(n string) Project {
	must(identifier.MatchString(n), "use lowercase project name, digits, _ or -")
	return Project{Name: n, Dir: filepath.Join(root, n)}
}
