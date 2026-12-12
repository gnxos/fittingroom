package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// shotName matches the file names capture writes: <page>-<device>-<theme>[-<part>].png
var shotName = regexp.MustCompile(`^(.+?)-(desktop|mobile)-(light|dark)(?:-(\d+))?\.png$`)

// Screen is one captured screenshot.
type Screen struct {
	File   string `json:"file"`
	Page   string `json:"page"`
	Device string `json:"device"`
	Theme  string `json:"theme"`
	Part   int    `json:"part,omitempty"`
}

// Facts are the audit findings for one page on one device that the board shows.
type Facts struct {
	Page         string   `json:"page"`
	Device       string   `json:"device"`
	Title        string   `json:"title"`
	Fonts        []string `json:"fonts"`
	Emoji        int      `json:"emoji"`
	OverflowX    int      `json:"overflowX"`
	H1           int      `json:"h1"`
	Favicon      bool     `json:"favicon"`
	Description  bool     `json:"description"`
	ShareImage   bool     `json:"shareImage"`
	BrokenImages int      `json:"brokenImages"`
	NoFocus      int      `json:"noFocus"`
}

func (s *Server) dataDir() string { return datadir.Path(s.Project) }

func (s *Server) listScreens() []Screen {
	entries, err := os.ReadDir(filepath.Join(s.dataDir(), "screens"))
	out := []Screen{}
	if err != nil {
		return out
	}
	for _, e := range entries {
		m := shotName.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		part, _ := strconv.Atoi(m[4])
		out = append(out, Screen{File: e.Name(), Page: m[1], Device: m[2], Theme: m[3], Part: part})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// readFacts summarises audit.json: one Facts per page and device, plus how many
// errors the browser logged for each device and theme.
func (s *Server) readFacts() ([]Facts, map[string]int) {
	facts, errs := []Facts{}, map[string]int{}
	data, err := os.ReadFile(filepath.Join(s.dataDir(), "audit.json"))
	if err != nil {
		return facts, errs
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return facts, errs
	}
	for key, val := range raw {
		if strings.HasPrefix(key, "errors-") {
			var list []string
			_ = json.Unmarshal(val, &list)
			errs[strings.TrimPrefix(key, "errors-")] = len(list)
			continue
		}
		var a struct {
			Title string            `json:"title"`
			Fam   map[string]int    `json:"fam"`
			Emoji int               `json:"emoji"`
			OvX   int               `json:"overflowX"`
			H1    int               `json:"h1"`
			Icons []json.RawMessage `json:"icons"`
			Meta  map[string]string `json:"meta"`
			Imgs  []struct {
				Broken bool `json:"broken"`
			} `json:"imgs"`
			NoFocus int `json:"noFocus"`
		}
		if json.Unmarshal(val, &a) != nil {
			continue
		}
		i := strings.LastIndex(key, "-")
		if i < 0 {
			continue
		}
		f := Facts{Page: key[:i], Device: key[i+1:], Title: a.Title, Emoji: a.Emoji, OverflowX: a.OvX, H1: a.H1,
			Favicon: len(a.Icons) > 0, Description: a.Meta["description"] != "", ShareImage: a.Meta["og:image"] != "", NoFocus: a.NoFocus}
		for name := range a.Fam {
			f.Fonts = append(f.Fonts, name)
		}
		sort.Strings(f.Fonts)
		for _, im := range a.Imgs {
			if im.Broken {
				f.BrokenImages++
			}
		}
		facts = append(facts, f)
	}
	sort.Slice(facts, func(i, j int) bool {
		return facts[i].Page+facts[i].Device < facts[j].Page+facts[j].Device
	})
	return facts, errs
}

// FlowResult is what capture recorded for one click-through screen on one device.
type FlowResult struct {
	Name   string `json:"name"`
	Device string `json:"device"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}

// readFlow returns what happened to each click-through screen, so skipped ones are visible.
func (s *Server) readFlow() []FlowResult {
	out := []FlowResult{}
	data, err := os.ReadFile(filepath.Join(s.dataDir(), "flows.json"))
	if err != nil {
		return out
	}
	var f struct {
		Screens []FlowResult `json:"screens"`
	}
	if json.Unmarshal(data, &f) == nil && f.Screens != nil {
		out = f.Screens
	}
	return out
}

func (s *Server) screens(w http.ResponseWriter, _ *http.Request) {
	facts, errs := s.readFacts()
	writeJSON(w, http.StatusOK, map[string]any{"screens": s.listScreens(), "facts": facts, "errors": errs, "flow": s.readFlow()})
}

func (s *Server) screenFile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if shotName.FindString(name) != name {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	w.Header().Set("Content-Type", "image/png")
	http.ServeFile(w, r, filepath.Join(s.dataDir(), "screens", name))
}
