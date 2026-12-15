package detect

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestParseListeners(t *testing.T) {
	out := "p100\ncnode\nn*:3000\nn[::1]:3000\np200\ncpostgres\nn127.0.0.1:5432\np300\ncpython3\nn192.168.1.20:8000\nnnot-an-address\n"
	got := parseListeners(out)
	want := []listener{
		{100, "node", "localhost", 3000}, {100, "node", "localhost", 3000},
		{200, "postgres", "localhost", 5432}, {300, "python3", "192.168.1.20", 8000},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d listeners %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("listener %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseCwds(t *testing.T) {
	m := parseCwds("p100\nn/home/me/app\np200\nn/\n")
	if m[100] != "/home/me/app" || m[200] != "/" {
		t.Errorf("got %v", m)
	}
}

func TestInside(t *testing.T) {
	cases := []struct {
		project, dir string
		want         bool
	}{
		{"/p/app", "/p/app", true}, {"/p/app", "/p/app/web", true},
		{"/p/app", "/p/app2", false}, {"/p/app", "/p", false}, {"/p/app", "/other", false},
	}
	for _, c := range cases {
		if got := inside(c.project, c.dir); got != c.want {
			t.Errorf("inside(%q, %q) = %v, want %v", c.project, c.dir, got, c.want)
		}
	}
}

func TestFindsAnAppStartedFromTheProject(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("lsof is not installed")
	}
	cwd, _ := os.Getwd()
	// Find skips its own process, so serve from a child process started in this folder.
	child := exec.Command(os.Args[0], "-test.run=TestHelperServe")
	child.Env = append(os.Environ(), "DETECT_HELPER=1")
	child.Dir = cwd
	stdout, _ := child.StdoutPipe()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	buf := make([]byte, 64)
	n, _ := stdout.Read(buf)
	url := string(buf[:n])
	if url == "" {
		t.Skip("helper server did not start")
	}
	apps, err := Find(context.Background(), filepath.Dir(cwd))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range apps {
		if a.PID == child.Process.Pid {
			found = true
		}
	}
	if !found {
		t.Errorf("did not find the helper app at %s in %+v", url, apps)
	}
	other := t.TempDir()
	apps, _ = Find(context.Background(), other)
	for _, a := range apps {
		if a.PID == child.Process.Pid {
			t.Error("an app started elsewhere must not be reported for an unrelated project")
		}
	}
}

// TestHelperServe is run as a child process by TestFindsAnAppStartedFromTheProject.
func TestHelperServe(t *testing.T) {
	if os.Getenv("DETECT_HELPER") != "1" {
		t.Skip("helper only")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html></html>"))
	}))
	_, _ = os.Stdout.WriteString(srv.URL)
	select {}
}

func TestOwnProjectIsAFolderBelowTheRootWithItsOwnBoard(t *testing.T) {
	root := t.TempDir()
	web := filepath.Join(root, "web", "src")
	os.MkdirAll(web, 0o755)
	os.MkdirAll(filepath.Join(root, "web", ".fitting-room"), 0o755)
	os.MkdirAll(filepath.Join(root, ".fitting-room"), 0o755) // the root's own folder must not count
	if !ownProject(root, web) {
		t.Fatal("an app started under web/, which has its own board, is another project")
	}
	if ownProject(root, root) || ownProject(root, filepath.Join(root, "api")) {
		t.Fatal("the root and folders without their own board belong to this project")
	}
}
