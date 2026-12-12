package server

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"

	"github.com/gnxos/fittingroom/internal/design"
)

// designInfo lists the design systems, the one chosen, and which have a preview capture.
func (s *Server) designInfo(w http.ResponseWriter, _ *http.Request) {
	previews := map[string][]string{}
	for _, sys := range design.Systems {
		entries, _ := os.ReadDir(filepath.Join(design.PreviewDir(s.Project, sys.Name), "screens"))
		files := []string{}
		for _, e := range entries {
			if shotName.MatchString(e.Name()) {
				files = append(files, e.Name())
			}
		}
		sort.Strings(files)
		if len(files) > 0 {
			previews[sys.Name] = files
		}
	}
	chosen, _ := design.Chosen(s.Project)
	writeJSON(w, http.StatusOK, map[string]any{"systems": design.Systems, "chosen": chosen.System, "previews": previews})
}

// previewFile serves one screenshot from a design-system preview. Only library names and capture file names pass.
func (s *Server) previewFile(w http.ResponseWriter, r *http.Request) {
	sys, file := r.PathValue("system"), r.PathValue("file")
	if _, err := design.Get(sys); err != nil || shotName.FindString(file) != file {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(design.PreviewDir(s.Project, sys), "screens", file))
}
