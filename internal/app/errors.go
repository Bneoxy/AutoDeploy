package app

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
)

// Keep only recent output. Never capture config stdout, which can include secrets.
type commandTail struct {
	mu   sync.Mutex
	data string
}

func (t *commandTail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data += string(b)
	if len(t.data) > 32768 {
		t.data = t.data[len(t.data)-32768:]
	}
	return len(b), nil
}

var ansi = regexp.MustCompile("\\x1b\\[[0-9;?]*[a-zA-Z]")
var sensitive = regexp.MustCompile(`(?i)(password|passwd|secret|token|authorization|api[_-]?key|private key|://[^ /]+@|gh[pousr]_|github_pat_|bearer |[a-zA-Z_]+=[^ ]+)`)

func (t *commandTail) reason() string {
	var fallback string
	for _, line := range strings.Split(ansi.ReplaceAllString(t.data, ""), "\n") {
		line = strings.TrimSpace(line)
		low := strings.ToLower(line)
		if line == "" || sensitive.MatchString(line) || strings.ContainsAny(line, "\x1b\r") || len(line) > 300 {
			continue
		}
		for _, hint := range []string{"no space left", "port is already allocated", "address already in use", "permission denied", "cannot find module", "module not found", "could not resolve", "not found", "unhealthy", "type error", "error ts", "npm error code", "npm err! code", "error:", "cannot find native binding", "can't resolve", "out of memory", "no such file", "connection refused", "is required", "failed to fetch", "invalid reference"} {
			if strings.Contains(low, hint) {
				return line
			}
		}
		if strings.Contains(low, "failed to compile") {
			fallback = line
			continue
		}
		if fallback == "" && (strings.Contains(low, "error") || strings.Contains(low, "failed")) {
			fallback = line
		}
	}
	return fallback
}
func (t *commandTail) result(err error) {
	if err == nil {
		return
	}
	if detail := t.reason(); detail != "" {
		panic(fmt.Errorf("%s (%w)", detail, err))
	}
	panic(err)
}
func (p Project) diagnose(stage string, failure any) string {
	tip := map[string]string{
		"Checkout":  "Check the GitHub branch and read permissions.",
		"Build":     "Check the Dockerfile, build context and dependency lockfile.",
		"Backup":    "Verify the backup command and available storage.",
		"Migration": "Check the database state before retrying.",
		"Startup":   "Check port conflicts and container health.",
		"Recheck":   "Check GitHub connectivity and CI.",
	}[stage]
	if strings.Contains(strings.ToLower(fmt.Sprint(failure)), "heap out of memory") {
		tip = "Node exhausted its heap. Check the Build memory line and available RAM with free -h. Check usable swap in the build output and avoid running simultaneous builds."
	}
	logs := "journalctl --user -u autodeploy.service -n 80 --no-pager"
	if os.Getenv("HOME") == "/var/lib/autodeploy" {
		logs = "journalctl -u autodeploy-system.service -n 80 --no-pager"
	}
	return fmt.Sprintf("%s failed for %s: %v\n%s\nHistory: autodeploy history %s\nBackground logs: %s", stage, p.Name, failure, tip, p.Name, logs)
}
