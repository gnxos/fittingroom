package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/gnxos/fittingroom/internal/claims"
)

var (
	claimsMu sync.Mutex
	claimsBy = map[string]*claims.Store{}
)

// claimStore returns one shared store per project, so concurrent requests are serialised.
func (s *Server) claimStore() (*claims.Store, error) {
	claimsMu.Lock()
	defer claimsMu.Unlock()
	if cs, ok := claimsBy[s.Project]; ok {
		return cs, nil
	}
	cs, err := claims.Open(s.Project)
	if err != nil {
		return nil, err
	}
	claimsBy[s.Project] = cs
	return cs, nil
}

func (s *Server) listClaims(w http.ResponseWriter, _ *http.Request) {
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	notes := s.syncNotes(cs)
	writeJSON(w, http.StatusOK, map[string]any{"claims": cs.List(), "notes": notes})
}

// writable checks the per-run token, which only the board page this server served knows.
func (s *Server) writable(w http.ResponseWriter, r *http.Request) bool {
	if s.token == "" || r.Header.Get("X-FR-Token") != s.token {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "The board was restarted, so this tab can no longer make changes. Reload the tab to fix it."})
		return false
	}
	return true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return false
	}
	return true
}

// addClaim is how the user adds a point of their own: it is confirmed from the start.
func (s *Server) addClaim(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct{ Kind, Text, Evidence string }
	if !decode(w, r, &in) {
		return
	}
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	status := "kept" // a point the user writes is confirmed from the start
	if in.Kind == "redesign" {
		status = "open" // a mark to change something: still to do
	}
	c, err := cs.Add(claims.Claim{Kind: in.Kind, Text: in.Text, Evidence: in.Evidence, Confidence: "high", Status: status})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cs.LogAction("add", c, "")
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) updateClaim(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct {
		Status, Text, Answer, Change *string
		Delete                       bool
	}
	if !decode(w, r, &in) {
		return
	}
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	id := r.PathValue("id")
	if in.Delete || (in.Status != nil && *in.Status == "open") {
		if err := s.dropNote(cs, id); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
	}
	if in.Delete {
		for _, c := range cs.List() {
			if c.ID == id {
				cs.LogAction("remove", c, "")
			}
		}
		var turnedDown *claims.Claim // a fault or suggestion not wanted: it also shows under Denied in Aside
		for _, c := range cs.List() {
			if c.ID == id && (c.Kind == "fix" || c.Kind == "redesign" && strings.HasPrefix(c.Text, "Suggestion:")) {
				turnedDown = &c
			}
		}
		if err := cs.Remove(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if turnedDown != nil && s.AsideQueue != nil {
			if err := s.AsideQueue.Decline(noteText(*turnedDown)); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "removed, but not filed in Aside: " + err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"id": id})
		return
	}
	c, err := cs.Update(id, claims.Patch{Status: in.Status, Text: in.Text, Answer: in.Answer, Change: in.Change})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	switch {
	case in.Status != nil:
		cs.LogAction(*in.Status, c, "")
	case in.Text != nil:
		cs.LogAction("edit", c, "")
	}
	writeJSON(w, http.StatusOK, c)
}
