package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/gnxos/fittingroom/internal/design"
)

// designInfo lists the design systems, the one chosen, and which have a preview capture.
func (s *Server) designInfo(w http.ResponseWriter, _ *http.Request) {
	previews := map[string][]string{}
	themes := design.Themes(s.Project)
	all := append([]design.System{}, design.Systems...)
	for _, t := range themes {
		all = append(all, t.System)
	}
	looks := append([]design.Look{}, design.Looks(s.Project)...)
	for _, l := range looks {
		all = append(all, design.System{Name: l.Name, Tokens: l.Tokens})
	}
	custom, hasCustom := design.CustomSystem(s.Project)
	if hasCustom {
		all = append(all, custom)
	}
	for _, sys := range all {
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
	out := map[string]any{}
	if sug, ok := design.LoadSuggestions(s.Project); ok {
		picks := []map[string]any{}
		for _, p := range sug.Picks {
			for _, t := range themes {
				if t.Name == p.Theme {
					picks = append(picks, map[string]any{"name": t.Name, "feel": t.Feel, "tokens": t.Tokens, "why": p.Why})
				}
			}
		}
		if hasCustom {
			picks = append(picks, map[string]any{"name": custom.Name, "feel": custom.Feel, "tokens": custom.Tokens, "why": sug.Custom.Why})
		}
		out["suggested"] = map[string]any{"view": sug.View, "picks": picks, "none": sug.None, "stale": sug.Points != design.PointsStamp(s.Project)}
	}
	for k, v := range map[string]any{"systems": design.Systems, "chosen": chosen.System, "done": design.Done(s.Project), "previews": previews, "themes": themes, "looks": looks} {
		out[k] = v
	}
	writeJSON(w, http.StatusOK, out)
}

// designDone records that the design system is settled, or that it is open again.
func (s *Server) designDone(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct{ Done bool }
	if !decode(w, r, &in) {
		return
	}
	if err := design.SetDone(s.Project, in.Done); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"done": in.Done})
}

var themePicture = regexp.MustCompile(`^[a-z0-9-]+\.jpg$`)

// themeFile serves one theme picture from the installed Hallmark style.
func (s *Server) themeFile(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if !themePicture.MatchString(file) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, filepath.Join(design.ThemeDir(s.Project), file))
}

// previewFile serves one screenshot from a design-system preview. Only library names and capture file names pass.
func (s *Server) previewFile(w http.ResponseWriter, r *http.Request) {
	sys, file := r.PathValue("system"), r.PathValue("file")
	if _, err := design.Find(s.Project, sys); err != nil || shotName.FindString(file) != file {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(design.PreviewDir(s.Project, sys), "screens", file))
}

// saveLook keeps a look made on the board: values are checked as plain colours, fonts and lengths, and nothing
// else is written. It costs nothing because Claude is not involved.
func (s *Server) saveLook(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var l design.Look
	if !decode(w, r, &l) {
		return
	}
	sys, err := design.SaveLook(s.Project, l)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": sys.Name})
}

func (s *Server) deleteLook(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct{ Name string }
	if !decode(w, r, &in) {
		return
	}
	if err := design.DeleteLook(s.Project, in.Name); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
