package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/gnxos/fittingroom/internal/fresh"
	"github.com/gnxos/fittingroom/internal/snapshot"
)

// A name Claude gives a feature note or a mock-up: lower case words joined by dashes.
var slugName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}$`)

// Feature is one feature-redesign note written to .fitting-room/features/<slug>.md.
type Feature struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Date  string `json:"date"`
	Old   bool   `json:"old"` // written before the latest capture, so its steps and pain points may no longer be true
}

func (s *Server) listFeatures() []Feature {
	out := []Feature{}
	captured := fresh.Check(s.Project).CapturedAt
	files, _ := filepath.Glob(filepath.Join(s.dataDir(), "features", "*.md"))
	sort.Strings(files)
	for _, f := range files {
		slug := strings.TrimSuffix(filepath.Base(f), ".md")
		data, err := os.ReadFile(f)
		if err != nil || !slugName.MatchString(slug) {
			continue
		}
		text := string(data)
		title := slug
		if first, _, _ := strings.Cut(text, "\n"); strings.HasPrefix(first, "#") {
			title = strings.TrimSpace(strings.TrimLeft(first, "# "))
		}
		ft := Feature{Slug: slug, Title: title, Text: text}
		if st, err := os.Stat(f); err == nil {
			ft.Date, ft.Old = st.ModTime().Format("2006-01-02"), st.ModTime().Unix() < captured
		}
		out = append(out, ft)
	}
	return out
}

func (s *Server) featuresAPI(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"features": s.listFeatures()})
}

func (s *Server) listMockups() []string {
	out := []string{}
	files, _ := filepath.Glob(filepath.Join(s.dataDir(), "mockups", "*.html"))
	sort.Strings(files)
	for _, f := range files {
		if n := strings.TrimSuffix(filepath.Base(f), ".html"); slugName.MatchString(n) {
			out = append(out, n)
		}
	}
	return out
}

func (s *Server) mockupsAPI(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"mockups": s.listMockups(), "archived": s.archived()})
}

// archived are the designs put away to clear the view. The files stay where they are.
func (s *Server) archived() []string {
	out := []string{}
	if b, err := os.ReadFile(filepath.Join(s.dataDir(), "archived.json")); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

func (s *Server) archiveMockup(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct {
		Name     string
		Archived bool
	}
	if !decode(w, r, &in) {
		return
	}
	if !slugName.MatchString(in.Name) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "no such design"})
		return
	}
	s.archiveMu.Lock()
	defer s.archiveMu.Unlock()
	list := slices.DeleteFunc(s.archived(), func(n string) bool { return n == in.Name })
	if in.Archived {
		list = append(list, in.Name)
	}
	b, _ := json.Marshal(list)
	if err := os.WriteFile(filepath.Join(s.dataDir(), "archived.json"), b, 0o644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// mockupFile serves a mock-up page Claude wrote. It cannot run scripts, load anything from the
// network or be framed by another site, so a mock-up can only ever look like something.
func (s *Server) mockupFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("file"), ".html")
	if !strings.HasSuffix(r.PathValue("file"), ".html") || !slugName.MatchString(name) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; frame-ancestors 'self'")
	http.ServeFile(w, r, filepath.Join(s.dataDir(), "mockups", name+".html"))
}

func (s *Server) changedAPI(w http.ResponseWriter, _ *http.Request) {
	d := snapshot.Changed(s.Project)
	writeJSON(w, http.StatusOK, map[string]any{"diff": d, "label": snapshot.Label(d.Snapshot)})
}

// historyAPI lists how one screenshot looked in each kept capture, so the board can show every change to it.
func (s *Server) historyAPI(w http.ResponseWriter, r *http.Request) {
	file := r.URL.Query().Get("file")
	if shotName.FindString(file) != file {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "not a screenshot"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": snapshot.History(s.Project, file)})
}

// snapshotFile serves one screenshot from a kept snapshot. The snapshot must exist in the list, so no path can escape.
func (s *Server) snapshotFile(w http.ResponseWriter, r *http.Request) {
	snap, file := r.PathValue("snap"), r.PathValue("file")
	known := false
	for _, n := range snapshot.List(s.Project) {
		known = known || n == snap
	}
	if !known || shotName.FindString(file) != file {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(snapshot.Dir(s.Project, snap), file))
}
