package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSite(t *testing.T) {
	if s := healthOrigin("https://shop.example.org/health?token=hidden"); s != "Site: https://shop.example.org/\nPort: 443 (configured host)" {
		t.Fatal(s)
	}
	if s := healthOrigin("https://user:pass@shop.example.org/"); s != "" {
		t.Fatal(s)
	}
	p := Project{Dir: t.TempDir(), Config: Config{Source: ".", Bind: "192.0.2.10", Port: 18081}}
	if got := p.siteReport(""); got != "Site: http://192.0.2.10:18081/\nIP:   192.0.2.10\nPort: 18081" {
		t.Fatal(got)
	}
	if p.lastSite("") != "" {
		t.Fatal("unconfirmed release")
	}
}
func TestComposeSite(t *testing.T) {
	code := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
	defer srv.Close()
	port := strings.Split(srv.URL, ":")[2]
	row := fmt.Sprintf(`{"State":"running","Service":"web","Publishers":[{"Protocol":"tcp","URL":"127.0.0.1","PublishedPort":%s,"TargetPort":80}]}`, port)
	for _, raw := range []string{"[" + row + "]", row + "\n" + row} {
		s := composeSites(raw)
		if len(s) != 1 || !strings.Contains(s[0], srv.URL) || !strings.Contains(s[0], "VPS only") {
			t.Fatal(s)
		}
	}
	code = 403
	if len(composeSites(row)) != 0 {
		t.Fatal("403 advertised as success")
	}
}
