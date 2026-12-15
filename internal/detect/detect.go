// Package detect finds the web app a user is running locally for a project, by looking
// for programs that listen on a port and were started from the project's folder.
package detect

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// App is a running web app that belongs to the project.
type App struct {
	URL     string `json:"url"`
	PID     int    `json:"pid"`
	Command string `json:"command"`
}

type listener struct {
	pid  int
	cmd  string
	host string
	port int
}

// parseListeners reads `lsof -Fpcn` output: p<pid>, c<command>, n<address> lines.
func parseListeners(out string) []listener {
	var res []listener
	var pid int
	var cmd string
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
			cmd = ""
		case 'c':
			cmd = line[1:]
		case 'n':
			addr := line[1:]
			i := strings.LastIndex(addr, ":")
			if i < 0 {
				continue
			}
			port, err := strconv.Atoi(addr[i+1:])
			if err != nil {
				continue
			}
			host := strings.Trim(addr[:i], "[]")
			if host == "*" || host == "::" || host == "0.0.0.0" || host == "::1" || host == "127.0.0.1" {
				host = "localhost"
			}
			res = append(res, listener{pid: pid, cmd: cmd, host: host, port: port})
		}
	}
	return res
}

// parseCwds reads `lsof -a -d cwd -Fpn` output into pid -> working directory.
func parseCwds(out string) map[int]string {
	m := map[int]string{}
	var pid int
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, _ = strconv.Atoi(line[1:])
		case 'n':
			m[pid] = line[1:]
		}
	}
	return m
}

// inside reports whether dir is project or a folder within it.
func inside(project, dir string) bool {
	rel, err := filepath.Rel(project, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func canon(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	a, _ := filepath.Abs(p)
	return a
}

// Find returns the web apps for project, best guess first. It needs lsof, which macOS
// and most Linux systems have.
func Find(ctx context.Context, project string) ([]App, error) {
	if _, err := exec.LookPath("lsof"); err != nil {
		return nil, fmt.Errorf("lsof is not installed, so the running app cannot be detected; pass --base with its address")
	}
	out, _ := exec.CommandContext(ctx, "lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-Fpcn").Output()
	ls := parseListeners(string(out))
	if len(ls) == 0 {
		return nil, nil
	}
	var pids []string
	seen := map[int]bool{}
	for _, l := range ls {
		if !seen[l.pid] {
			seen[l.pid] = true
			pids = append(pids, strconv.Itoa(l.pid))
		}
	}
	cw, _ := exec.CommandContext(ctx, "lsof", "-a", "-d", "cwd", "-Fpn", "-p", strings.Join(pids, ",")).Output()
	cwds := parseCwds(string(cw))

	root := canon(project)
	self := os.Getpid()
	var apps []App
	done := map[string]bool{}
	for _, l := range ls {
		cwd, ok := cwds[l.pid]
		if !ok || l.pid == self || !inside(root, canon(cwd)) || ownProject(root, canon(cwd)) || isOurs(l.pid) {
			continue
		}
		url := fmt.Sprintf("http://%s:%d", l.host, l.port)
		if done[url] || !servesHTML(ctx, url) {
			continue
		}
		done[url] = true
		apps = append(apps, App{URL: url, PID: l.pid, Command: l.cmd})
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].URL < apps[j].URL })
	return apps, nil
}

// ownProject reports whether cwd is in a folder below root that has its own .fitting-room: another project
// (the repo's website, say) that has its own board, not this project's app.
func ownProject(root, cwd string) bool {
	for d := cwd; d != root && inside(root, d); d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".fitting-room")); err == nil {
			return true
		}
	}
	return false
}

// isOurs skips Fitting Room's own board, which also runs from the project folder.
func isOurs(pid int) bool {
	out, err := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.Contains(filepath.Base(strings.TrimSpace(string(out))), "fitting-room")
}

func servesHTML(ctx context.Context, url string) bool {
	c, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(c, http.MethodGet, url+"/", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return strings.Contains(resp.Header.Get("Content-Type"), "text/html")
}
