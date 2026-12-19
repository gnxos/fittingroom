// Package server serves the board on the loopback interface only.
package server

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gnxos/aside/queue"
	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/doctor"
	"github.com/gnxos/fittingroom/internal/jobs"
	"github.com/gnxos/fittingroom/internal/readlog"
	"github.com/gnxos/fittingroom/internal/status"
)

// The page's source is split by area under web/css and web/js; it is served as one page, as if written in one file.
//
//go:embed web/index.html web/css web/js
var pageFiles embed.FS

var indexHTML = assemblePage()

// assemblePage puts the files, in name order, where the page's two markers are.
func assemblePage() []byte {
	page, err := pageFiles.ReadFile("web/index.html")
	if err != nil {
		panic(err)
	}
	for marker, pattern := range map[string]string{"/*@css*/\n": "web/css/*.css", "/*@js*/\n": "web/js/*.js"} {
		names, err := fs.Glob(pageFiles, pattern)
		if err != nil || len(names) == 0 || bytes.Count(page, []byte(marker)) != 1 {
			panic("the board page cannot be put together: " + pattern)
		}
		var all []byte
		for _, name := range names {
			b, err := pageFiles.ReadFile(name)
			if err != nil {
				panic(err)
			}
			all = append(all, b...)
		}
		page = bytes.Replace(page, []byte(marker), all, 1)
	}
	return page
}

// fonts holds the board's typeface (Atkinson Hyperlegible, SIL Open Font License) so the board needs no network.
//
//go:embed web/fonts
var fonts embed.FS

// Server holds what the board needs to answer requests.
type Server struct {
	Project string
	Version string
	port    int
	token   string // required on every change, known only to the page this server serves
	// Jobs runs Claude for the board; tests may set it, otherwise one is made for the project on first use.
	Jobs      *jobs.Runner
	archiveMu sync.Mutex
	jobsOnce  sync.Once
	// The side panel (aside), when it is running: where it is, and the queue the board hands fixes to.
	AsideURL   string
	AsideQueue *queue.Manager
}

// New returns a server for a project directory.
func New(project, version string) *Server {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	return &Server{Project: project, Version: version, token: base64.RawURLEncoding.EncodeToString(b)}
}

// Listen binds the first free loopback port at or after start.
func (s *Server) Listen(start int) (net.Listener, error) {
	for p := start; p < start+20; p++ {
		if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); err == nil {
			s.port = p
			return l, nil
		}
	}
	return nil, fmt.Errorf("no free port between %d and %d", start, start+19)
}

// Port is the bound port once Listen has succeeded.
func (s *Server) Port() int { return s.port }

// URL is the board address once Listen has succeeded.
func (s *Server) URL() string { return fmt.Sprintf("http://127.0.0.1:%d/", s.port) }

// Serve answers requests on l until it is closed.
func (s *Server) Serve(l net.Listener) error {
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	return srv.Serve(l)
}

// Handler returns the board's routes behind the local-only guard.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(bytes.Replace(indexHTML, []byte("@@TOKEN@@"), []byte(s.token), 1))
	})
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /fonts/{file}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		b, err := fonts.ReadFile("web/fonts/" + name) // an embedded FS has no path escape, and only the files listed there exist
		if err != nil || strings.Contains(name, "/") {
			http.NotFound(w, r)
			return
		}
		if strings.HasSuffix(name, ".woff2") {
			w.Header().Set("Content-Type", "font/woff2")
		} else {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		}
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("GET /api/aside", s.asideAPI)
	mux.HandleFunc("GET /report", s.reportHTML)
	mux.HandleFunc("GET /api/screens", s.screens)
	mux.HandleFunc("GET /api/next", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, status.Compute(s.Project)) })
	mux.HandleFunc("GET /api/claims", s.listClaims)
	mux.HandleFunc("POST /api/claims", s.addClaim)
	mux.HandleFunc("POST /api/claims/{id}", s.updateClaim)
	mux.HandleFunc("GET /api/usage", s.usage)
	mux.HandleFunc("POST /api/claims/{id}/make", s.makeChange)
	mux.HandleFunc("GET /screens/{file}", s.screenFile)
	mux.HandleFunc("GET /api/design", s.designInfo)
	mux.HandleFunc("POST /api/design/done", s.designDone)
	mux.HandleFunc("POST /api/design/look", s.saveLook)
	mux.HandleFunc("POST /api/design/look/delete", s.deleteLook)
	mux.HandleFunc("GET /themes/{file}", s.themeFile)
	mux.HandleFunc("GET /api/readlog", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"log": readlog.List(s.Project), "pending": readlog.Pending(s.Project)})
	})
	mux.HandleFunc("POST /api/jobs", s.startJob)
	mux.HandleFunc("GET /api/jobs", s.listJobs)
	mux.HandleFunc("POST /api/jobs/{id}/cancel", s.cancelJob)
	mux.HandleFunc("POST /api/annotations", s.saveAnnotation)
	mux.HandleFunc("GET /annotations/{file}", s.annotationFile)
	mux.HandleFunc("GET /api/fresh", s.freshAPI)
	mux.HandleFunc("GET /api/review", s.reviewAPI)
	mux.HandleFunc("POST /api/review", s.setReview)
	mux.HandleFunc("GET /api/overview", s.overviewAPI)
	mux.HandleFunc("GET /api/report", s.reportAPI)
	mux.HandleFunc("GET /api/styles", s.stylesAPI)
	mux.HandleFunc("GET /api/intent", s.getIntent)
	mux.HandleFunc("PUT /api/intent", s.putIntent)
	mux.HandleFunc("GET /api/changed", s.changedAPI)
	mux.HandleFunc("GET /api/history", s.historyAPI)
	mux.HandleFunc("GET /api/applied", s.appliedAPI)
	mux.HandleFunc("POST /api/applied/merge", s.mergeApplied)
	mux.HandleFunc("POST /api/applied/undo", s.undoApplied)
	mux.HandleFunc("POST /api/applied/revert", s.revertApplied)
	mux.HandleFunc("GET /snapshots/{snap}/{file}", s.snapshotFile)
	mux.HandleFunc("GET /api/features", s.featuresAPI)
	mux.HandleFunc("GET /api/chat", s.chatAPI)
	mux.HandleFunc("POST /api/chat", s.chatAsk)
	mux.HandleFunc("GET /api/mockups", s.mockupsAPI)
	mux.HandleFunc("POST /api/mockups/archive", s.archiveMockup)
	mux.HandleFunc("GET /mockups/{file}", s.mockupFile)
	mux.HandleFunc("GET /previews/{system}/{file}", s.previewFile)
	return s.guard(mux)
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	branch, _ := exec.Command("git", "-C", s.Project, "rev-parse", "--abbrev-ref", "HEAD").Output()
	writeJSON(w, http.StatusOK, map[string]any{
		"version": s.Version,
		"project": s.Project,
		"branch":  strings.TrimSpace(string(branch)),
		"commit":  claims.Head(s.Project),
		"checks":  doctor.Run(),
	})
}

// guard refuses any request whose Host or Origin is not this server's own loopback address,
// which blocks DNS-rebinding and cross-site requests from web pages.
func (s *Server) guard(next http.Handler) http.Handler {
	allowed := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", s.port): true,
		fmt.Sprintf("localhost:%d", s.port): true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimPrefix(strings.TrimPrefix(r.Header.Get("Origin"), "http://"), "https://")
		if !allowed[r.Host] || (r.Header.Get("Origin") != "" && !allowed[origin]) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "not a local request"})
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-src "+s.frameSrc()+"; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
