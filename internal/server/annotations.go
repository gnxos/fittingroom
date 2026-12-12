package server

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

var annotationName = regexp.MustCompile(`^[0-9a-f]{16}\.png$`)

// maxDrawing is the largest picture accepted: a screenshot with marks drawn on it.
const maxDrawing = 10 << 20

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

func (s *Server) annotationsDir() string {
	return filepath.Join(datadir.Path(s.Project), "annotations")
}

// saveAnnotation stores a screenshot with the person's drawing on it, and what they meant, as a point for Claude to read.
func (s *Server) saveAnnotation(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct {
		File, Note, PNG string
		Attach          bool // only keep the picture, to hand to Aside; no point is added to the reading
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxDrawing*4/3+4096)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	if shotName.FindString(in.File) != in.File {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "that is not a screenshot"})
		return
	}
	note := strings.TrimSpace(in.Note)
	if len(note) > 2000 {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "that note is too long"})
		return
	}
	png, err := base64.StdEncoding.DecodeString(in.PNG)
	if err != nil || !bytes.HasPrefix(png, pngSignature) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "the drawing is not a picture"})
		return
	}
	if len(png) > maxDrawing {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "that drawing is too large"})
		return
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	if err := os.MkdirAll(s.annotationsDir(), 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := os.WriteFile(filepath.Join(s.annotationsDir(), id+".png"), png, 0o644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if in.Attach {
		rel, err := filepath.Rel(s.Project, filepath.Join(s.annotationsDir(), id+".png"))
		if err != nil || strings.HasPrefix(rel, "..") {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "the drawing is saved outside the project, so Aside cannot read it"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"id": id, "path": rel})
		return
	}
	text := "Drawing on " + in.File
	if note != "" {
		text = "Drawing: " + note
	}
	cs, err := s.claimStore()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if _, err := cs.Add(claims.Claim{Kind: "redesign", Text: text, Evidence: "drawing: " + id + " on " + in.File, Confidence: "high", Status: "open"}); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *Server) annotationFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if !annotationName.MatchString(name) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(s.annotationsDir(), name))
}
