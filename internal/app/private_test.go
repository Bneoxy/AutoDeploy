package app

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestPrivateDiscoveryRetry(t *testing.T) {
	dir := t.TempDir()
	p := Project{Dir: dir, Config: Config{Repo: "owner/private"}}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("EXPECTED", "Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte("x-access-token:valid")))
	t.Setenv("TIP", strings.Repeat("a", 40))
	check(os.WriteFile(dir+"/git", []byte(`#!/bin/sh
[ "$GIT_CONFIG_VALUE_0" = "$EXPECTED" ] || exit 128
case "$*" in
  *--symref*) printf 'ref: refs/heads/dev\tHEAD\n%s\tHEAD\n' "$TIP";;
  *--exit-code*) echo "$TIP refs/heads/dev";;
  *) exit 2;;
esac
`), 0700))
	tries := 0
	p.Branch = p.discoverWith(func() string {
		if exists(p.file("token")) {
			t.Fatal("saved unverified token")
		}
		tries++
		switch tries {
		case 1:
			return "invalid"
		case 2:
			return "Bearer valid"
		default:
			t.Fatal("unexpected retry")
			return ""
		}
	})
	if tries != 2 || p.Branch != "dev" || read(p.file("token")) != "valid" || p.tip() != os.Getenv("TIP") {
		t.Fatal("private branch lookup failed")
	}
}
