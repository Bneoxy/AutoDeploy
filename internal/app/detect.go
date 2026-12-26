package app

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Never publish an arbitrary source tree as a static site.
func candidates(files map[string]bool) []string {
	dirs := map[string]bool{}
	for f := range files {
		if filepath.Base(f) != "package.json" && filepath.Base(f) != "Dockerfile" && filepath.Base(f) != "index.html" {
			continue
		}
		d := filepath.Dir(f)
		if strings.Contains("/"+d+"/", "/node_modules/") {
			continue
		}
		if filepath.Base(f) == "index.html" && d != "." {
			continue
		}
		dirs[d] = true
	}
	var result []string
	for d := range dirs {
		result = append(result, d)
	}
	sort.Strings(result)
	return result
}
func (p *Project) auto(files map[string]bool) {
	choices := composeChoices(files)
	for _, path := range []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"} {
		if files[path] {
			p.Compose = path
			return
		}
	}
	dirs := candidates(files)
	if files["Dockerfile"] || files["package.json"] || files["index.html"] {
		dirs = []string{"."}
	} else if len(choices) == 1 {
		p.Compose = choices[0]
		return
	} else if len(choices) > 1 {
		panic("Multiple Compose files found. Choose one in Advanced setup.")
	}
	must(len(dirs) == 1, "No unique application found. Use Advanced setup for multiple apps or supply a Compose file.")
	p.Source = dirs[0]
	p.Compose = "generated.json"
	p.Bind = serverIP()
	p.Port = availablePort(p.Bind)
	fmt.Printf("Preparing web stack for %s...\n", p.Source)
}
func serverIP() string {
	// UDP route selection does not transmit a packet.
	c, e := net.Dial("udp4", "192.0.2.1:80")
	if e == nil {
		defer c.Close()
		ip := c.LocalAddr().(*net.UDPAddr).IP
		if ip.IsGlobalUnicast() {
			return ip.String()
		}
	}
	panic("Cannot determine a server IPv4 address. Configure networking or use an explicit Compose file.")
}
func reservedPorts() map[int]bool {
	entries, e := os.ReadDir(root)
	check(e)
	used := map[int]bool{}
	for _, d := range entries {
		if !d.IsDir() || !identifier.MatchString(d.Name()) {
			continue
		}
		for _, line := range strings.Split(read(filepath.Join(root, d.Name(), "config.yml")), "\n") {
			if strings.HasPrefix(line, "port: ") {
				n, _ := strconv.Atoi(strings.TrimPrefix(line, "port: "))
				used[n] = true
			}
		}
	}
	return used
}
func portFree(ip string, n int, used map[int]bool) bool {
	if n < 1 || n > 65535 || used[n] {
		return false
	}
	l, e := net.Listen("tcp4", fmt.Sprintf("%s:%d", ip, n))
	if e != nil {
		return false
	}
	l.Close()
	return true
}
func availablePort(ip string) int {
	used := reservedPorts()
	for n := 18081; n <= 65535; n++ {
		if portFree(ip, n, used) {
			return n
		}
	}
	return 0
}
func (p Project) address() string { return fmt.Sprintf("http://%s:%d/", p.Bind, p.Port) }
func directory(src, dir string) string {
	path, e := filepath.EvalSymlinks(dir)
	check(e)
	rel, e := filepath.Rel(src, path)
	check(e)
	must(filepath.IsLocal(rel), "build directory outside release")
	return path
}
func regular(path string) bool {
	st, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return false
	}
	check(e)
	must(st.Mode().IsRegular(), "expected a regular file: "+path)
	return true
}

//go:embed native.cjs
var nativeRepair string

//go:embed heap.cjs
var heapProbe string

var nodeBuild = `# syntax=docker/dockerfile:1
FROM node:22-bookworm-slim AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
COPY package*.json ./
RUN node <<'NATIVE'
` + nativeRepair + `NATIVE
RUN %s
RUN node -e 'for(const [key,v] of Object.entries(require("/tmp/native-pins.json"))) if(require("./"+key+"/package.json").version!==v)throw Error("Expected "+key+"@"+v)'
COPY . .
RUN <<'BUILD'
set -eu
node > /tmp/heap-options <<'HEAP'
` + heapProbe + `HEAP
if [ -f /tmp/autodeploy-low-memory ]; then
  export CIRCLE_NODE_TOTAL=1 RAYON_NUM_THREADS=1 UV_THREADPOOL_SIZE=1 GOMAXPROCS=1
fi
NODE_OPTIONS="$(cat /tmp/heap-options)" npm run build
BUILD
`

const staticServer = `FROM nginx:alpine
RUN printf '%s\n' 'server { listen 80; root /usr/share/nginx/html; location / { try_files $uri $uri/ /index.html; } }' > /etc/nginx/conf.d/default.conf
`
const nextServer = `ENV NODE_ENV=production
RUN chown -R node:node /app/.next && chmod -R a+rX /app
USER node
EXPOSE 3000
CMD ["npm","run","start","--","-H","0.0.0.0","-p","3000"]
`
const ignore = `.git
**/.env*
**/.npmrc
**/*.pem
**/*.key
**/node_modules
**/.next
**/dist
**/.git
`

func recipe(dir string) (string, int) {
	manifest := filepath.Join(dir, "package.json")
	if !regular(manifest) {
		must(regular(filepath.Join(dir, "index.html")), "No supported build recipe. Supply a Dockerfile.")
		return staticServer + "COPY --chmod=0644 index.html /usr/share/nginx/html/index.html\n", 80
	}
	var pkg struct {
		Scripts                       map[string]string
		Dependencies, DevDependencies map[string]string
	}
	check(json.Unmarshal([]byte(read(manifest)), &pkg))
	must(pkg.Scripts["build"] != "", "Missing npm build script. Supply a Dockerfile.")
	must(regular(filepath.Join(dir, "package-lock.json")), "Commit package-lock.json next to package.json for exact npm installs, or provide a Dockerfile.")
	const install = "npm ci --include=dev --include=optional --no-audit --no-fund"
	if pkg.Dependencies["next"] != "" || pkg.DevDependencies["next"] != "" {
		must(strings.Contains(pkg.Scripts["start"], "next start"), "Expected next start. Supply a Dockerfile for custom Next servers.")
		return fmt.Sprintf(nodeBuild, install) + nextServer, 3000
	}
	must((pkg.Dependencies["vite"] != "" || pkg.DevDependencies["vite"] != "") && strings.Contains(pkg.Scripts["build"], "vite build"), "Expected Vite or Next.js. Supply a Dockerfile for other stacks.")
	return fmt.Sprintf(nodeBuild, install) + staticServer + "COPY --from=build /app/dist/ /usr/share/nginx/html/\nRUN chmod -R a+rX /usr/share/nginx/html\n", 80
}
func dockerfile(dir, target string) (string, int) {
	existing := filepath.Join(dir, "Dockerfile")
	if regular(existing) {
		m := regexp.MustCompile(`(?im)^\s*EXPOSE\s+([0-9]+)(?:/tcp)?\s*$`).FindAllStringSubmatch(read(existing), -1)
		must(len(m) > 0, "Dockerfile needs a numeric EXPOSE port or a Compose file")
		port, e := strconv.Atoi(m[len(m)-1][1])
		check(e)
		must(port > 0 && port <= 65535, "invalid EXPOSE port")
		return "Dockerfile", port
	}
	return generatedFile(dir, target)
}
func generatedFile(dir, target string) (string, int) {
	body, port := recipe(dir)
	writeGenerated(target, body)
	exclusions := ""
	if regular(filepath.Join(dir, ".dockerignore")) {
		exclusions = read(filepath.Join(dir, ".dockerignore")) + "\n"
	}
	writeGenerated(target+".dockerignore", exclusions+ignore)
	return target, port
}
func (p Project) generate(sha string) {
	release := p.release(sha)
	src := release + "/src"
	dir := directory(src, filepath.Join(src, p.Source))
	file, port := dockerfile(dir, filepath.Join(dir, "AutoDeploy.v7.Dockerfile"))
	service := map[string]any{"build": map[string]string{"context": dir, "dockerfile": file}, "restart": "unless-stopped", "ports": []string{fmt.Sprintf("%s:%d:%d", p.Bind, p.Port, port)}}
	if p.Env != "" {
		service["env_file"] = []string{p.Env}
	}
	data, e := json.Marshal(map[string]any{"services": map[string]any{"web": service}})
	check(e)
	save(release+"/generated.json", string(data))
}

func writeGenerated(path, body string) {
	if regular(path) {
		must(read(path) == strings.TrimSpace(body), "AutoDeploy build filename already exists. Supply an explicit Dockerfile.")
		return
	}
	save(path, body)
}
