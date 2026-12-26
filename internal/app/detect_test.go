package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedWeb(t *testing.T) {
	for _, tc := range []struct {
		name, manifest, expected string
		port                     int
	}{
		{"vite", `{"scripts":{"build":"vite build"},"devDependencies":{"vite":"^7.0.4"}}`, "try_files", 80},
		{"next", `{"scripts":{"build":"next build","start":"next start"},"dependencies":{"next":"15.4.6"}}`, "npm ci", 3000},
		{"static", "", "index.html", 80},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.manifest != "" {
				save(dir+"/package.json", tc.manifest)
				save(dir+"/package-lock.json", "{}")
			} else {
				save(dir+"/index.html", "ok")
			}
			file, port := dockerfile(dir, dir+"/generated")
			if tc.name == "next" && (strings.Contains(read(file), "next@") || strings.Contains(read(file), "--no-save")) {
				t.Fatal("unexpected framework upgrade")
			}
			if port != tc.port || !strings.Contains(read(file), tc.expected) || exists(dir+"/Dockerfile") {
				t.Fatal(read(file))
			}
			if tc.manifest != "" && !strings.Contains(read(file), "npm ci") {
				t.Fatal("lockfile ignored")
			}
			save(dir+"/Dockerfile", "FROM nginx\nEXPOSE 8080")
			if path, port := dockerfile(dir, dir+"/generated"); path != "Dockerfile" || port != 8080 {
				t.Fatal("existing Dockerfile ignored")
			}
		})
	}
}
func TestDetectOutside(t *testing.T) {
	dir := t.TempDir()
	check(os.Symlink("/tmp", filepath.Join(dir, "external")))
	if attempt(func() { directory(dir, dir+"/external") }) == nil {
		t.Fatal("escaped build directory")
	}
}

// Exercise the generated Compose overrides on an isolated Docker runner.
func TestDockerGenerated(t *testing.T) {
	if os.Getenv("AUTODEPLOY_TEST_DOCKER") != "1" {
		t.Skip("requires Docker")
	}
	for _, tc := range []struct{ name, manifest string }{
		{"vite", `{"scripts":{"build":"vite build"},"devDependencies":{"vite":"7.0.4"}}`},
		{"next", `{"scripts":{"build":"next build","start":"next start"},"dependencies":{"next":"15.4.6","react":"19.1.0","react-dom":"19.1.0"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sha := strings.Repeat("a", 40)
			p := Project{Name: "autodeploy-test-" + tc.name, Dir: t.TempDir(), Config: Config{Source: ".", Bind: "127.0.0.1", Port: 18088, Compose: "generated.json"}}
			src := p.release(sha) + "/src"
			check(os.MkdirAll(src+"/pages", 0700))
			save(src+"/package.json", tc.manifest)
			run(src, nil, true, "npm", "install", "--package-lock-only", "--ignore-scripts", "--no-audit", "--no-fund")
			save(src+"/index.html", "<h1>Autodeploy fixture</h1>")
			save(src+"/pages/index.js", "export default function Page(){return <h1>Autodeploy fixture</h1>}")
			defer func() {
				if exists(p.release(sha) + "/images.json") {
					p.compose(sha, true, true, "down")
				}
			}()
			p.prepare(sha)
			p.up(sha)
			raw := p.compose(sha, true, false, "ps", "--format", "json")
			if sites := composeSites(raw); len(sites) != 1 || !strings.Contains(sites[0], p.address()) {
				t.Fatalf("missing published site: %v, ps: %s", sites, raw)
			}
			if !strings.Contains(run("", nil, false, "curl", "-fsS", p.address()), "Autodeploy fixture") {
				t.Fatal("unexpected response")
			}
		})
	}
}

func TestFrozenInstall(t *testing.T) {
	dir := t.TempDir()
	save(dir+"/package.json", `{"scripts":{"build":"vite build"},"dependencies":{"vite":"^7"}}`)
	if attempt(func() { recipe(dir) }) == nil {
		t.Fatal("accepted missing lockfile")
	}
	save(dir+"/package-lock.json", "{}")
	body, _ := recipe(dir)
	if !strings.Contains(body, nativeRepair) || strings.Contains(body, "npm install") || !strings.Contains(body, "RUN npm ci ") {
		t.Fatal(body)
	}
}

func TestNativePins(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node unavailable")
	}
	dir := t.TempDir()
	save(dir+"/package-lock.json", `{"packages":{"node_modules/pkg":{"optionalDependencies":{"foo-linux-x64-gnu":"1.0.2","bar-linux-x64":"^1","other-win32-x64":"1.0.0"}}}}`)
	stub := `const real=require("node:child_process");process.arch==="x64" || Object.defineProperty(process,"arch",{value:"x64"});
real.execFileSync=(_,args)=>{if(args[1]!=="foo-linux-x64-gnu@1.0.2")throw Error(args[1]);return JSON.stringify({name:"foo-linux-x64-gnu",version:"1.0.2",dist:{integrity:"sha512-abc",tarball:"https://example.org/foo"}})};`
	cmd := exec.Command("node", "-e", stub+strings.ReplaceAll(nativeRepair, "/tmp/native-pins.json", "pins.json"))
	cmd.Dir = dir
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("%v %s", e, b)
	}
	if read(dir+"/pins.json") != `{"node_modules/foo-linux-x64-gnu":"1.0.2"}` {
		t.Fatal(read(dir + "/pins.json"))
	}
}

func TestBuildHeap(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node unavailable")
	}
	for _, tc := range []struct{ ram, limit, heap, want string }{
		{"4096", "1024", "512", "--max-old-space-size=716"},
		{"4096", "0", "512", "--max-old-space-size=2867"},
		{"8192", "0", "512", "--max-old-space-size=3072"},
		{"4096", "512", "512", ""},
	} {
		stub := "require('node:fs').readFileSync=()=>'';require('node:fs').writeFileSync=()=>{};require('node:os').totalmem=()=>" + tc.ram + "*1048576;process.constrainedMemory=()=>" + tc.limit + "*1048576;require('node:v8').getHeapStatistics=()=>({heap_size_limit:" + tc.heap + "*1048576});"
		out, err := exec.Command("node", "-e", stub+heapProbe).Output()
		if err != nil || strings.TrimSpace(string(out)) != tc.want {
			t.Fatal(tc, string(out), err)
		}
	}
}

func TestLowMemorySwap(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node unavailable")
	}
	for _, tc := range []struct{ max, want string }{
		{"max", "1536"}, {"0", "663"}, {"536870912", "855"}, {"", "663"},
	} {
		stub := `const mock=require('node:fs');
 mock.readFileSync=p=>p.endsWith('meminfo')?'SwapFree: 2202009 kB':p.endsWith('swap.current')?'134217728':p.endsWith('swap.max')?'` + tc.max + `':'';
 mock.writeFileSync=()=>console.log("low");
 require('node:os').totalmem=()=>948*1048576;
 process.constrainedMemory=()=>0;
 require('node:v8').getHeapStatistics=()=>({heap_size_limit:487*1048576});`
		out, e := exec.Command("node", "-e", stub+heapProbe).Output()
		if e != nil || strings.TrimSpace(string(out)) != "low\n--max-old-space-size="+tc.want {
			t.Fatal(tc, string(out), e)
		}
	}
}
