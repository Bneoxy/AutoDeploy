package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func siteLine(origin, host, port string) string {
	scope := ""
	if ip := net.ParseIP(host); ip != nil {
		switch {
		case ip.IsLoopback():
			scope = "  (VPS only)"
		case ip.IsPrivate() || ip.IsLinkLocalUnicast():
			scope = "  (private network)"
		}
	}
	return fmt.Sprintf("Site: %s\nIP:   %s%s\nPort: %s", origin, host, scope, port)
}

// Only report the origin, never the health path, credentials or query string.
func healthOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	origin := u.Scheme + "://" + u.Host + "/"
	if net.ParseIP(u.Hostname()) != nil {
		return siteLine(origin, u.Hostname(), port)
	}
	return "Site: " + origin + "\nPort: " + port + " (configured host)"
}

type publisher struct {
	URL, Protocol             string
	PublishedPort, TargetPort int
}
type containerInfo struct {
	State, Service string
	Publishers     []publisher
}

func published(raw string) []publisher {
	raw = strings.TrimSpace(raw)
	var rows []containerInfo
	if strings.HasPrefix(raw, "[") {
		if json.Unmarshal([]byte(raw), &rows) != nil {
			return nil
		}
	} else {
		dec := json.NewDecoder(strings.NewReader(raw))
		for dec.More() {
			var row containerInfo
			if dec.Decode(&row) != nil {
				return nil
			}
			rows = append(rows, row)
		}
	}
	var result []publisher
	for _, row := range rows {
		if row.State != "running" {
			continue
		}
		for _, pub := range row.Publishers {
			if pub.Protocol != "tcp" || pub.PublishedPort < 1 || pub.PublishedPort > 65535 {
				continue
			}
			switch pub.TargetPort {
			case 80, 443, 3000, 4000, 5000, 5173, 8000, 8080, 8443:
			default:
				if row.Service != "web" && row.Service != "frontend" {
					continue
				}
			}
			result = append(result, pub)
		}
	}
	return result
}

// Check the local published socket. Never follow redirects or assume HTTPS.
func composeSites(raw string) []string {
	seen := map[string]bool{}
	var lines []string
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, pub := range published(raw) {
		ip := net.ParseIP(pub.URL)
		if ip == nil {
			continue
		}
		if ip.IsUnspecified() {
			if ip.To4() == nil {
				ip = net.IPv6loopback
			} else if attempt(func() { ip = net.ParseIP(serverIP()) }) != nil {
				ip = net.IPv4(127, 0, 0, 1)
			}
		}
		port := strconv.Itoa(pub.PublishedPort)
		scheme := "http"
		if pub.TargetPort == 443 || pub.TargetPort == 8443 {
			scheme = "https"
		}
		origin := scheme + "://" + net.JoinHostPort(ip.String(), port) + "/"
		if seen[origin] {
			continue
		}
		if len(seen) >= 6 {
			break
		}
		seen[origin] = true
		resp, err := client.Get(origin)
		if err != nil {
			continue
		}
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			lines = append(lines, siteLine(origin, ip.String(), port))
		}
	}
	return lines
}

func (p Project) siteReport(sha string) string {
	var lines []string
	if p.Health != "" {
		if s := healthOrigin(p.Health); s != "" {
			if u, err := url.Parse(p.Health); err == nil && net.ParseIP(u.Hostname()) == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				if ips, err := net.DefaultResolver.LookupHost(ctx, u.Hostname()); err == nil && len(ips) > 0 {
					s += "\nDNS IP: " + strings.Join(ips, ", ")
				}
			}
			lines = append(lines, s)
		}
	}
	if p.Source != "" && p.Health == "" {
		return siteLine(p.address(), p.Bind, strconv.Itoa(p.Port))
	}
	// A reporting error must never cause a rollback of a successful release.
	_ = attempt(func() {
		raw := p.compose(sha, true, false, "ps", "--format", "json")
		for _, s := range composeSites(raw) {
			if len(lines) == 0 || s != lines[0] {
				lines = append(lines, s)
			}
		}
	})
	return strings.Join(lines, "\n")
}
func (p Project) announce(sha string) {
	report := p.siteReport(sha)
	if report == "" {
		fmt.Println("Deployment healthy. No verified web address found.")
		return
	}
	fmt.Printf("\nYour site passed its checks on the VPS.\n%s\n\n", report)
	if err := attempt(func() { save(p.release(sha)+"/site.txt", report) }); err != nil {
		fmt.Fprintln(os.Stderr, "Could not save site details:", err)
	}
}
func (p Project) lastSite(sha string) string {
	if !hash.MatchString(sha) {
		return ""
	}
	file := p.release(sha) + "/site.txt"
	if details := read(file); details != "" {
		return details
	}
	// Support healthy releases installed before site reporting was introduced.
	var details string
	_ = attempt(func() {
		check(yaml.Unmarshal([]byte(read(p.file("config.yml"))), &p.Config))
		details = p.siteReport(sha)
		if details != "" {
			save(file, details)
		}
	})
	return details
}
