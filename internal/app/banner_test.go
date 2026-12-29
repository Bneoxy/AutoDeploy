package app

import (
	"os"
	"strings"
	"testing"
)

func TestWebsiteLines(t *testing.T) {
	report := "Site: https://example.com/health?secret=1\nPort: 443\nSite: https://example.com/\nSite: http://user:pass@bad.example/\nSite: http://127.0.0.1:1111/"
	got := websiteLines(report)
	if got != "\n     Website: https://example.com/\n     Website: http://127.0.0.1:1111/ (VPS only)" {
		t.Fatal(got)
	}
}

func TestExistingProjectWebsite(t *testing.T) {
	p := Project{Name: "demo", Dir: t.TempDir()}
	sha := strings.Repeat("a", 40)
	save(p.file("config.yml"), "repo: demo/shop\nbranch: main\nport: 1111")
	save(p.file("live"), sha)
	check(os.MkdirAll(p.release(sha), 0700))
	save(p.release(sha)+"/site.txt", "Site: http://192.0.2.1:1111/")
	if !strings.Contains(p.summary(), "Website: http://192.0.2.1:1111/") {
		t.Fatal(p.summary())
	}
}

func TestHeadsetBanner(t *testing.T) {
	if !strings.Contains(headset, "AutoDeploy") || strings.Count(headset, "\n") > 9 {
		t.Fatal("expected compact branded banner")
	}
	for _, line := range strings.Split(headset, "\n") {
		if len(line) > 39 || strings.IndexFunc(line, func(r rune) bool { return r < 32 || r > 126 }) >= 0 {
			t.Fatal("banner must fit narrow ASCII terminals")
		}
	}
}

func TestMenuFallback(t *testing.T) {
	p := Project{Name: "shop", Dir: t.TempDir()}
	save(p.file("config.yml"), "repo: demo/shop\nbranch: main\nport: 1221\nbind: 192.0.2.10")
	save(p.file("live"), "legacy")
	if got := p.summary(); !strings.Contains(got, "Website: http://192.0.2.10:1221/ (unverified)") {
		t.Fatal(got)
	}
	if got := configuredWebsite(Config{Health: "https://shop.example/health?token=secret"}); got != "\n     Website: https://shop.example/ (configured)" {
		t.Fatal(got)
	}
	if got := configuredWebsite(Config{Port: 1221, Bind: "::1"}); !strings.Contains(got, "http://[::1]:1221/ (VPS only)") {
		t.Fatal(got)
	}
}
