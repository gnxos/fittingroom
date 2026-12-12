package daemon

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func board(t *testing.T, project string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"project":"` + project + `"}`))
	}))
}

func TestRunningWhenProcessAndStatusMatch(t *testing.T) {
	proj := t.TempDir()
	srv := board(t, proj)
	defer srv.Close()
	if err := Write(proj, Info{PID: os.Getpid(), URL: srv.URL + "/", Project: proj}); err != nil {
		t.Fatal(err)
	}
	in, ok := Running(proj)
	if !ok || in.URL != srv.URL+"/" {
		t.Fatalf("got %+v %v, want running", in, ok)
	}
}

func TestNotRunningWhenStatusIsForAnotherProject(t *testing.T) {
	proj := t.TempDir()
	srv := board(t, t.TempDir())
	defer srv.Close()
	_ = Write(proj, Info{PID: os.Getpid(), URL: srv.URL + "/", Project: proj})
	if _, ok := Running(proj); ok {
		t.Fatal("a board serving a different project must not count")
	}
	if _, err := os.Stat(file(proj)); err == nil {
		t.Fatal("stale record should be removed")
	}
}

func TestNotRunningWhenProcessIsGone(t *testing.T) {
	proj := t.TempDir()
	srv := board(t, proj)
	defer srv.Close()
	_ = Write(proj, Info{PID: 2147483646, URL: srv.URL + "/", Project: proj})
	if _, ok := Running(proj); ok {
		t.Fatal("dead pid must not count as running")
	}
}

func TestWriteKeepsDataFolderOutOfGit(t *testing.T) {
	proj := t.TempDir()
	if err := Write(proj, Info{PID: 1, URL: "http://x/", Project: proj}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(proj, ".fitting-room", ".gitignore"))
	if err != nil || string(b) != "*\n" {
		t.Fatalf("gitignore = %q, %v", b, err)
	}
}

func TestRemoveOnlyOwnRecord(t *testing.T) {
	proj := t.TempDir()
	_ = Write(proj, Info{PID: 111, URL: "http://x/", Project: proj})
	Remove(proj, 222)
	if _, ok := read(proj); !ok {
		t.Fatal("another process's record must be kept")
	}
	Remove(proj, 111)
	if _, ok := read(proj); ok {
		t.Fatal("own record should be removed")
	}
}

func TestStaleWhenTheBoardRunsAnotherBuild(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "tool")
	if err := os.WriteFile(exe, []byte("build one"), 0o755); err != nil {
		t.Fatal(err)
	}
	in := Info{Build: BuildID(exe)}
	if Stale(in, exe) {
		t.Fatal("a board started by this exact build is not stale")
	}
	if err := os.WriteFile(exe, []byte("build two"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !Stale(in, exe) {
		t.Fatal("after the binary changes, the running board is stale")
	}
	if !Stale(Info{}, exe) {
		t.Fatal("a board with no recorded build (older tool) is stale")
	}
}
