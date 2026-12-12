// Package daemon keeps track of a project's running board so "start" can reuse it
// instead of launching a second one.
package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Info describes a running board. It is stored in <project>/.fitting-room/server.json.
type Info struct {
	PID     int    `json:"pid"`
	URL     string `json:"url"`
	Project string `json:"project"`
}

func dir(project string) string  { return filepath.Join(project, ".fitting-room") }
func file(project string) string { return filepath.Join(dir(project), "server.json") }

// Write records the running board and keeps the data folder out of the project's git history.
func Write(project string, in Info) error {
	if err := os.MkdirAll(dir(project), 0o755); err != nil {
		return err
	}
	gi := filepath.Join(dir(project), ".gitignore")
	if _, err := os.Stat(gi); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(gi, []byte("*\n"), 0o644); err != nil {
			return err
		}
	}
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return os.WriteFile(file(project), data, 0o644)
}

// Remove deletes the record, but only if it still belongs to pid.
func Remove(project string, pid int) {
	if in, ok := read(project); ok && in.PID == pid {
		_ = os.Remove(file(project))
	}
}

func read(project string) (Info, bool) {
	data, err := os.ReadFile(file(project))
	if err != nil {
		return Info{}, false
	}
	var in Info
	if json.Unmarshal(data, &in) != nil || in.PID <= 0 || in.URL == "" {
		return Info{}, false
	}
	return in, true
}

func canon(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	a, _ := filepath.Abs(p)
	return a
}

func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// Running reports whether this project's board is up: the recorded process exists and its
// status endpoint answers for this same project. A stale record is removed.
func Running(project string) (Info, bool) {
	in, ok := read(project)
	if !ok {
		return Info{}, false
	}
	if alive(in.PID) && answers(in, project) {
		return in, true
	}
	_ = os.Remove(file(project))
	return Info{}, false
}

func answers(in Info, project string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(in.URL + "api/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var st struct {
		Project string `json:"project"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&st) != nil {
		return false
	}
	return canon(st.Project) == canon(project)
}

// Start returns the running board, or launches one detached from the caller and waits
// until it answers. started is false when a board was already running.
func Start(project, exe string, port int) (in Info, started bool, err error) {
	if in, ok := Running(project); ok {
		return in, false, nil
	}
	if err := os.MkdirAll(dir(project), 0o755); err != nil {
		return Info{}, false, err
	}
	logf, err := os.OpenFile(filepath.Join(dir(project), "server.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return Info{}, false, err
	}
	defer logf.Close()
	cmd := exec.Command(exe, "serve", "--project", project, "--port", fmt.Sprint(port))
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return Info{}, false, err
	}
	_ = cmd.Process.Release()
	for i := 0; i < 50; i++ {
		time.Sleep(200 * time.Millisecond)
		if in, ok := Running(project); ok {
			return in, true, nil
		}
	}
	return Info{}, false, fmt.Errorf("the board did not start; see %s", filepath.Join(dir(project), "server.log"))
}

// Stop ends this project's board. It reports whether one was running.
func Stop(project string) (bool, error) {
	in, ok := Running(project)
	if !ok {
		return false, nil
	}
	if err := syscall.Kill(in.PID, syscall.SIGTERM); err != nil {
		return false, err
	}
	for i := 0; i < 25; i++ {
		if !alive(in.PID) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	_ = os.Remove(file(project))
	return true, nil
}
