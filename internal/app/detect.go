package app

import (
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
func availablePort(ip string) int {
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
	for port := 18081; port <= 18999; port++ {
		if used[port] {
			continue
		}
		l, e := net.Listen("tcp4", fmt.Sprintf("%s:%d", ip, port))
		if e == nil {
			l.Close()
			return port
		}
	}
	panic("No available web port in 18081-18999")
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

const nodeBuild = `FROM node:22-bookworm-slim AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
COPY package*.json ./
RUN %s
COPY . .
RUN npm run build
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
	install := "npm install --no-audit --no-fund"
	if regular(filepath.Join(dir, "package-lock.json")) {
		// npm can omit optional Linux binaries when a lock is written on Windows.
		// Complete only affected locks in the disposable build layer.
		install = `node -e 'const p=require("./package-lock.json").packages||{};const missing=Object.values(p).some(x=>Object.keys(x.optionalDependencies||{}).some(k=>k.includes("linux-"+process.arch)&&!p["node_modules/"+k]));if(missing)console.log("repair")' > /tmp/lock-check && if [ -s /tmp/lock-check ]; then echo "Resolving missing Linux optional dependencies"; npm install --package-lock-only --ignore-scripts --no-audit --no-fund; fi && npm ci --include=optional --no-audit --no-fund`
	} else {
		for _, lock := range []string{"yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb"} {
			must(!exists(filepath.Join(dir, lock)), "Only npm projects are inferred. Supply a Dockerfile for "+lock)
		}
	}
	if pkg.Dependencies["next"] != "" || pkg.DevDependencies["next"] != "" {
		must(strings.Contains(pkg.Scripts["start"], "next start"), "Expected next start. Supply a Dockerfile for custom Next servers.")
		// Only modify the disposable image, never the application's Git checkout.
		install += ` && node -e 'const [m,n,p]=require("next/package.json").version.split(".").map(Number); if(m===15 && (n<5 || n===5&&p<31))console.log("15.5.31");else if(m===16&&(n<5||n===5&&p<2))console.log("16.5.2");else if(m<15)process.exit(1)' > /tmp/next-version && if [ -s /tmp/next-version ]; then npm install --no-save --no-audit --no-fund next@$(cat /tmp/next-version); fi`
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
	file, port := dockerfile(dir, filepath.Join(dir, "AutoDeploy.v2.Dockerfile"))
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
