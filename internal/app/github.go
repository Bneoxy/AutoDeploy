package app

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (p Project) remote() string {
	if exists(p.file("deploy_key")) {
		return "git@github.com:" + p.Repo + ".git"
	}
	return "https://github.com/" + p.Repo + ".git"
}
func (p Project) git(args ...string) string {
	return p.gitWithToken(read(p.file("token")), args...)
}
func (p Project) gitWithToken(t string, args ...string) string {
	env := []string{"GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	if exists(p.file("deploy_key")) {
		env = append(env, "GIT_SSH_VARIANT=ssh", "GIT_SSH_COMMAND="+deploySSH,
			"DEPLOY_IDENTITY="+p.file("deploy_key"), "DEPLOY_HOSTS="+p.file("github_hosts"))
	} else if t != "" {
		env = append(env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=http.https://github.com/.extraHeader", "GIT_CONFIG_VALUE_0=Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte("x-access-token:"+t)))
	}
	return run(p.Dir, env, false, append([]string{"git", "-c", "credential.helper=", "-c", "http.followRedirects=false"}, args...)...)
}
func (p Project) tip() string {
	s := strings.Fields(p.git("ls-remote", "--exit-code", p.remote(), "refs/heads/"+p.Branch))
	must(len(s) == 2 && hash.MatchString(s[0]), "unknown branch")
	return s[0]
}

type Run struct {
	SHA                       string `json:"head_sha"`
	Branch                    string `json:"head_branch"`
	Number                    int    `json:"run_number"`
	Status, Conclusion, Event string
}

func ready(runs []Run, branch, sha string) bool {
	var last Run
	for _, r := range runs {
		if r.Branch == branch && r.SHA == sha && r.Event == "push" && r.Number > last.Number {
			last = r
		}
	}
	return last.Status == "completed" && last.Conclusion == "success"
}
func (p Project) ci(sha string) bool {
	if p.Workflow == "" {
		return true
	}
	q := url.Values{"branch": {p.Branch}, "event": {"push"}, "head_sha": {sha}, "per_page": {"100"}}
	req, e := http.NewRequest("GET", "https://api.github.com/repos/"+p.Repo+"/actions/workflows/"+url.PathEscape(p.Workflow)+"/runs?"+q.Encode(), nil)
	check(e)
	if t := read(p.file("token")); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, e := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	check(e)
	defer resp.Body.Close()
	must(resp.StatusCode == 200, "check workflow filename and Actions read permission "+resp.Status)
	var data struct {
		Runs []Run `json:"workflow_runs"`
	}
	check(json.NewDecoder(resp.Body).Decode(&data))
	return ready(data.Runs, p.Branch, sha)
}
