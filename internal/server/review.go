package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/gnxos/fittingroom/internal/capture"
	"github.com/gnxos/fittingroom/internal/overview"
)

// ReviewIssue is something already found about a screen: a fault to repair or a suggested change.
type ReviewIssue struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

// ReviewUnit is one screen in the one-by-one review.
type ReviewUnit struct {
	Key     string        `json:"key"`
	Name    string        `json:"name"`
	How     string        `json:"how"`
	Desktop string        `json:"desktop,omitempty"`
	Phone   string        `json:"phone,omitempty"`
	Purpose string        `json:"purpose,omitempty"`
	Actions []string      `json:"actions,omitempty"`
	Issues  []ReviewIssue `json:"issues"`
	Mockups []string      `json:"mockups"`
	Status  string        `json:"status"` // todo or done: reviewed
	// Complete: you are happy with its look, so no more suggestions are wanted for it.
	Complete bool   `json:"complete"`
	Note     string `json:"note"`
	// Understood is what Claude said it understood before building looks for this screen.
	Understood string `json:"understood,omitempty"`
}

type reviewState struct {
	Status string `json:"status"`
	Note   string `json:"note"`
	Seen   string `json:"seen,omitempty"` // the ids of the suggestions that were there when it was marked reviewed
	// Complete and what was there when it was marked so.
	Complete     bool   `json:"complete,omitempty"`
	CompleteSeen string `json:"completeSeen,omitempty"`
}

// reopened says whether there is an open item that was not there when the screen was marked. With faultsOnly,
// for a completed screen, Claude's own suggestions ("Suggestion: ...") do not count: there is always another idea.
// Wording suggestions do count: completing a screen is about its look.
// The picture is not compared: shared parts such as a usage bar change it on every capture.
func reopened(seen string, issues []ReviewIssue, faultsOnly bool) bool {
	for _, c := range issues {
		if faultsOnly && c.Kind != "fix" && strings.HasPrefix(c.Text, "Suggestion:") && !strings.HasPrefix(c.Text, "Suggestion: wording") {
			continue
		}
		if c.Status == "open" && !strings.Contains(" "+seen+" ", " "+c.ID+" ") {
			return true
		}
	}
	return false
}

var reviewMu sync.Mutex

var reNamedShot = regexp.MustCompile(`screen: ([^;\s]+\.png)`)

var reAfterShot = regexp.MustCompile(`(?s)(screen: [^;]+\.png);.*`)

func (s *Server) reviewFile() string { return filepath.Join(s.dataDir(), "review.json") }

func (s *Server) loadReview() map[string]reviewState {
	m, old := map[string]reviewState{}, map[string]reviewState{}
	if b, err := os.ReadFile(s.reviewFile()); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	// Marks written under a numbered key are moved to the screen's name; of several, the furthest along wins.
	rank := func(k string, st reviewState) int {
		switch {
		case k == screenID(k):
			return 3
		case st.Complete:
			return 2
		case st.Status == "done":
			return 1
		}
		return 0
	}
	from := map[string]string{}
	for k, st := range old {
		id := screenID(k)
		if prev, ok := from[id]; !ok || rank(k, st) > rank(prev, old[prev]) {
			m[id], from[id] = st, k
		}
	}
	return m
}

// screenID is a screen's name in a picture or list key, without its place in the list: adding a screen
// renumbers the ones after it.
func screenID(key string) string { return reScreenNumber.ReplaceAllString(key, "") }

var reScreenNumber = regexp.MustCompile(`^flow-\d+-`)

// firstShot picks the best picture of one screen on one device: light theme, first part.
func firstShot(shots []Screen, key, device string) string {
	best := ""
	for _, sc := range shots {
		if sc.Page != key || sc.Device != device {
			continue
		}
		if sc.Theme == "light" && sc.Part <= 1 {
			return sc.File
		}
		if best == "" {
			best = sc.File
		}
	}
	return best
}

// reviewUnits lists the screens in the order a person meets them: the click-through screens, then plain pages.
func (s *Server) reviewUnits() []ReviewUnit {
	shots := s.listScreens()
	state := s.loadReview()
	ov, _ := overview.Load(s.Project)
	related := func(u ReviewUnit, c ReviewIssue, extra string) bool {
		if m := reNamedShot.FindStringSubmatch(extra); m != nil { // it names its picture: that screen only, whatever its words say
			shot, k := screenID(m[1]), screenID(u.Key)
			return strings.HasPrefix(shot, k+"-desktop") || strings.HasPrefix(shot, k+"-mobile")
		}
		hay := strings.ToLower(c.Text + " " + extra)
		return strings.Contains(hay, strings.ToLower(u.Key)) || (len(u.Name) >= 4 && strings.Contains(hay, strings.ToLower(u.Name))) || (u.Desktop != "" && strings.Contains(hay, strings.ToLower(u.Desktop)))
	}
	type withEvidence struct {
		ReviewIssue
		hay string
	}
	var all []withEvidence
	if cs, err := s.claimStore(); err == nil {
		for _, c := range cs.List() {
			if (c.Kind != "fix" && c.Kind != "redesign") || c.Status == "fixed" || c.Status == "done" || c.Status == "struck" || strings.HasPrefix(c.Evidence, "mockup:") {
				continue
			}
			// once the evidence names its screenshot, what follows only quotes what is on it, maybe another screen's name
			evidence := reAfterShot.ReplaceAllString(c.Evidence, "$1")
			all = append(all, withEvidence{ReviewIssue{ID: c.ID, Kind: c.Kind, Text: c.Text, Status: c.Status}, evidence + " " + c.Check})
		}
	}
	mockups := s.listMockups()
	placed := map[string]bool{} // suggestions that landed under a screen
	seen := map[string]bool{}
	alias := map[string]string{} // click-through screen name -> the page it is the same screen as
	if flow, err := capture.LoadFlow(filepath.Join(s.dataDir(), "flow.json")); err == nil {
		for i, f := range flow {
			path, _, _ := strings.Cut(f.Path, "#")
			page := capture.Slug(path)
			if len(f.Actions) == 0 && !seen[page] && (page != "home" || i == 0) {
				seen[page], alias[f.Name] = true, page
			}
		}
	}
	add := func(key, name, how string, out *[]ReviewUnit) {
		u := ReviewUnit{Key: key, Name: name, How: how, Desktop: firstShot(shots, key, "desktop"), Phone: firstShot(shots, key, "mobile"), Issues: []ReviewIssue{}, Mockups: []string{}, Status: "todo"}
		if ov != nil {
			if n := ov.Screen(name); n != nil {
				u.Purpose, u.Actions = n.Purpose, n.Actions
			}
		}
		for _, c := range all {
			page := alias[name]
			if related(u, c.ReviewIssue, c.hay) || page != "" && (strings.Contains(c.hay, page+"-desktop") || strings.Contains(c.hay, page+"-mobile") || strings.Contains(c.hay, "screen:"+page+":")) {
				placed[c.ID] = true
				u.Issues = append(u.Issues, c.ReviewIssue)
			}
		}
		slug := capture.Slug(name)
		for _, m := range mockups {
			if m == slug || strings.HasPrefix(m, slug+"--") {
				u.Mockups = append(u.Mockups, m)
			}
		}
		if b, err := os.ReadFile(filepath.Join(s.dataDir(), "understanding", slug+".md")); err == nil && len(b) < 8<<10 {
			u.Understood = string(b)
		}
		if st, ok := state[screenID(key)]; ok {
			u.Note = st.Note
			u.Complete = st.Complete && !reopened(st.CompleteSeen, u.Issues, true)
			if st.Status != "" {
				u.Status = st.Status
			}
			if u.Complete { // completed counts as reviewed; reviewed is not completed
				u.Status = "done"
			} else if u.Status == "done" && reopened(st.Seen, u.Issues, false) {
				u.Status = "todo"
			}
		}
		*out = append(*out, u)
	}
	out := []ReviewUnit{}
	// A page the capture found on its own, which a click-through screen already opens without clicking
	// anything (the home page, a report), is that same screen: listed once, keeping its faults.
	for i, m := range s.screenMap() {
		key := fmt.Sprintf("flow-%02d-%s", i+1, capture.Slug(m.Name))
		// pictures taken before a screen was added or moved carry its old number
		if firstShot(shots, key, "desktop") == "" && firstShot(shots, key, "mobile") == "" {
			for _, sc := range shots {
				if sc.Page != screenID(sc.Page) && screenID(sc.Page) == capture.Slug(m.Name) {
					key = sc.Page
					break
				}
			}
		}
		seen[key] = true
		add(key, m.Name, m.How, &out)
	}
	for _, sc := range shots {
		if seen[sc.Page] {
			continue
		}
		seen[sc.Page] = true
		add(sc.Page, sc.Page, "Open /"+strings.TrimPrefix(sc.Page, "home"), &out)
	}
	// A suggestion about no screen in particular (such as one made from a point on Understand) would show nowhere.
	app := ReviewUnit{Key: "app-wide", Name: "App-wide", How: "About the whole app, not one screen", Issues: []ReviewIssue{}, Mockups: []string{}, Status: "todo"}
	for _, c := range all {
		if !placed[c.ID] {
			app.Issues = append(app.Issues, c.ReviewIssue)
		}
	}
	if len(app.Issues) > 0 {
		if st, ok := state[screenID(app.Key)]; ok {
			app.Note = st.Note
			app.Complete = st.Complete && !reopened(st.CompleteSeen, app.Issues, true)
			if st.Status != "" {
				app.Status = st.Status
			}
			if app.Complete { // completed counts as reviewed; reviewed is not completed
				app.Status = "done"
			} else if app.Status == "done" && reopened(st.Seen, app.Issues, false) {
				app.Status = "todo"
			}
		}
		out = append([]ReviewUnit{app}, out...) // first: it is about every screen below it
	}
	return out
}

func (s *Server) reviewAPI(w http.ResponseWriter, _ *http.Request) {
	units := s.reviewUnits()
	done, complete := 0, 0
	for _, u := range units {
		if u.Status == "done" {
			done++
		}
		if u.Complete {
			complete++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"units": units, "done": done, "complete": complete, "total": len(units)})
}

// setReview saves the person's note and whether they finished reviewing one screen.
func (s *Server) setReview(w http.ResponseWriter, r *http.Request) {
	if !s.writable(w, r) {
		return
	}
	var in struct {
		Key, Status, Note string
		Complete          *bool // absent leaves it as it was
	}
	if !decode(w, r, &in) {
		return
	}
	known := false
	for _, u := range s.reviewUnits() {
		known = known || u.Key == in.Key
	}
	if !known {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "that screen is not in the list"})
		return
	}
	if in.Status != "todo" && in.Status != "done" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status must be todo or done"})
		return
	}
	if len(in.Note) > 8<<10 {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "that note is too long"})
		return
	}
	reviewMu.Lock()
	defer reviewMu.Unlock()
	m := s.loadReview()
	seen := ""
	for _, u := range s.reviewUnits() {
		if u.Key == in.Key {
			var ids []string
			for _, c := range u.Issues {
				ids = append(ids, c.ID)
			}
			seen = strings.Join(ids, " ")
		}
	}
	st := m[screenID(in.Key)]
	st.Status, st.Note, st.Seen = in.Status, in.Note, seen
	if in.Complete != nil {
		st.Complete, st.CompleteSeen = *in.Complete, seen
	}
	m[screenID(in.Key)] = st
	b, _ := json.MarshalIndent(m, "", " ")
	if err := os.WriteFile(s.reviewFile(), b, 0o644); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
