package server

import (
	"net/http"

	"github.com/gnxos/fittingroom/internal/apply"
)

// appliedAPI reports the branch holding design changes and what it changed, so the user can review it on the board.
func (s *Server) appliedAPI(w http.ResponseWriter, _ *http.Request) {
	r, ok := apply.Load(s.Project)
	if !ok {
		out := map[string]any{"open": false}
		if m, kept := apply.LastKept(s.Project); kept {
			out["kept"] = m
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	diff, err := apply.Diff(s.Project)
	if err != nil {
		diff = err.Error()
	}
	writeJSON(w, http.StatusOK, map[string]any{"open": true, "branch": r.Branch, "base": r.Base, "diff": diff})
}
