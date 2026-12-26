package app

import (
	"strings"
	"testing"
)

func TestFailureSummary(t *testing.T) {
	tail := new(commandTail)
	tail.Write([]byte("error: TOKEN=hidden\n#11 npm error code ERESOLVE\nfailed to solve: exit code 1\n"))
	if tail.reason() != "#11 npm error code ERESOLVE" {
		t.Fatal(tail.reason())
	}
	p := Project{Name: "demo"}
	if !strings.Contains(p.diagnose("Build", tail.reason()), "Build failed for demo: #11 npm error code ERESOLVE") {
		t.Fatal("missing reason")
	}
}

func TestWebpackReason(t *testing.T) {
	tail := new(commandTail)
	tail.Write([]byte("#10 Failed to compile.\nError: TOKEN=hidden\n#10 Error: Cannot find module 'lightningcss'\n"))
	if tail.reason() != "#10 Error: Cannot find module 'lightningcss'" {
		t.Fatal(tail.reason())
	}
}
