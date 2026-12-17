package server

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gnxos/fittingroom/internal/apply"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/docs"
	"github.com/gnxos/fittingroom/internal/fresh"
	"github.com/gnxos/fittingroom/internal/jobs"
	"github.com/gnxos/fittingroom/internal/overview"
	"github.com/gnxos/fittingroom/internal/styles"
)

func (s *Server) runner() *jobs.Runner {
	s.jobsOnce.Do(func() {
		if s.Jobs == nil {
			s.Jobs = &jobs.Runner{Project: s.Project, Claude: os.Getenv("FITTING_ROOM_CLAUDE")}
		}
	})
	return s.Jobs
}

// startJob starts one of the fixed jobs. Only the board's own page can do this (it holds the token).
func (s *Server) startJob(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var q jobs.Request
	if !decode(w, r, &q) {
		return
	}
	j, err := s.runner().Start(q)
	switch {
	case errors.Is(err, jobs.ErrBusy):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, jobs.ErrNoClaude):
		writeJSON(w, http.StatusFailedDependency, map[string]string{"error": err.Error()})
	case err != nil:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusOK, j)
	}
}

func (s *Server) listJobs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"current": s.runner().Current(), "waiting": s.runner().Waiting(), "recent": s.runner().Recent(8)})
}

func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if err := s.runner().Cancel(r.PathValue("id")); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) intentFile() string { return filepath.Join(datadir.Path(s.Project), "intent.md") }

// maxIntent keeps the saved words to a size Claude can read in one go.
const maxIntent = 20 << 10

func (s *Server) getIntent(w http.ResponseWriter, _ *http.Request) {
	b, _ := os.ReadFile(s.intentFile())
	writeJSON(w, http.StatusOK, map[string]string{"text": string(b)})
}

func (s *Server) putIntent(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct{ Text string }
	if !decode(w, r, &in) {
		return
	}
	if len(in.Text) > maxIntent {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "that is too long; keep it under 20 KB"})
		return
	}
	if _, err := datadir.Ensure(s.Project); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := os.WriteFile(s.intentFile(), []byte(in.Text), 0o644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// stylesAPI lists the design styles on the shelf and which are installed in this project.
func (s *Server) stylesAPI(w http.ResponseWriter, _ *http.Request) {
	list, err := styles.List(s.Project)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"styles": list})
}

// overviewAPI returns Claude's written understanding of the app, or why it cannot be shown.
func (s *Server) overviewAPI(w http.ResponseWriter, _ *http.Request) {
	o, err := overview.Load(s.Project)
	out := map[string]any{"overview": o}
	if err != nil {
		out["error"] = err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}

// reportAPI is the whole report as a Markdown download: what the app does, the readings, faults and decisions.
func (s *Server) reportAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="design-report.md"`)
	_, _ = w.Write([]byte(docs.Build(s.Project)))
}

// mergeApplied keeps the changes: the branch is merged into the branch it started from. The page asks first.
func (s *Server) mergeApplied(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if s.runner().Busy() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Claude is still working; wait for it to finish"})
		return
	}
	rec, err := apply.Merge(s.Project)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

// undoApplied drops the changes: the branch is deleted and the project is back as it was.
func (s *Server) undoApplied(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if s.runner().Busy() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Claude is still working; wait for it to finish"})
		return
	}
	rec, err := apply.Undo(s.Project)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

// revertApplied takes back the last kept change with a new commit.
func (s *Server) revertApplied(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	if s.runner().Busy() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Claude is still working; wait for it to finish"})
		return
	}
	m, err := apply.Revert(s.Project)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// freshAPI says whether the app's files changed after the last capture.
func (s *Server) freshAPI(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, fresh.Check(s.Project))
}
