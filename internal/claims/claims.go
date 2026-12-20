// Package claims keeps what Claude believes about an app's users and design, and what the
// user decided about each point. Only kept and edited claims count as facts.
package claims

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
)

// Claim is one point: a statement, the evidence behind it, and the user's verdict.
type Claim struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`               // "users", "design", "fix" (a fault to repair) or "redesign" (something the user marked to change)
	Text       string `json:"text"`               // empty while only a question is open
	Evidence   string `json:"evidence,omitempty"` // what on the page or in the code it comes from
	Confidence string `json:"confidence"`         // "high", "medium" or "low"
	Question   string `json:"question,omitempty"` // asked of the user when Claude cannot tell
	Answer     string `json:"answer,omitempty"`   // the user's answer
	Status     string `json:"status"`             // see Statuses
	Original   string `json:"original,omitempty"` // Claude's wording, kept when the user edits
	Check      string `json:"check,omitempty"`    // for a fix: how recheck can tell it is repaired, e.g. "screen:Tasks panel:mobile" or "audit:noFocus:desktop"
	Commit     string `json:"commit,omitempty"`   // the project's git commit when the user confirmed it, so the board can say the app has changed since
	Files      string `json:"files,omitempty"`    // comma-separated project files a fix or redesign should need; Aside tells Claude and flags others in the review
	Note       string `json:"note,omitempty"`     // the Aside note carrying out this fix or redesign
	Change     string `json:"change,omitempty"`   // what would be done about a fix or redesign; the user can reword it before it is sent
	At         int64  `json:"at"`
}

var (
	Kinds       = []string{"fix", "redesign", "users", "design"}
	Confidences = []string{"high", "medium", "low"}
	// unreviewed: nobody has looked. kept/edited: the user confirmed it (facts).
	// wrong: the user rejected it. unsure: the user cannot tell; needs rework.
	// struck: the user struck it off later; it stays on record but is no longer a fact.
	// For a fix: open (still to do), queued (the user asked Claude to repair it) or fixed.
	Statuses = []string{"unreviewed", "kept", "edited", "wrong", "unsure", "struck", "open", "queued", "fixed", "done"}
)

const (
	maxText     = 600
	maxQuestion = 400
)

// Confirmed reports whether the user has accepted the claim as true.
func (c Claim) Confirmed() bool { return c.Status == "kept" || c.Status == "edited" }

// Patch lists the fields to change; nil means leave it alone.
type Patch struct {
	Text, Evidence, Confidence, Question, Answer, Status, Check, Note, Files, Change *string
}

// Store is the claims file of one project.
type Store struct {
	path    string
	project string
	mu      sync.Mutex
}

// Open returns the store for a project, creating the data folder.
func Open(project string) (*Store, error) {
	dir, err := datadir.Ensure(project)
	if err != nil {
		return nil, err
	}
	return &Store{path: filepath.Join(dir, "claims.json"), project: project}, nil
}

func in(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (s *Store) load() []Claim {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return []Claim{}
	}
	var out []Claim
	if json.Unmarshal(data, &out) != nil || out == nil {
		return []Claim{}
	}
	return out
}

func (s *Store) save(list []Claim) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// List returns all claims, users first and then design, in the order they were added.
func (s *Store) List() []Claim {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.load()
	out := make([]Claim, 0, len(all))
	for _, k := range Kinds {
		for _, c := range all {
			if c.Kind == k {
				out = append(out, c)
			}
		}
	}
	return out
}

func validate(c Claim) error {
	switch {
	case !in(Kinds, c.Kind):
		return fmt.Errorf("kind must be fix, redesign, users or design, not %q", c.Kind)
	case !in(Confidences, c.Confidence):
		return fmt.Errorf("confidence must be high, medium or low, not %q", c.Confidence)
	case !in(Statuses, c.Status):
		return fmt.Errorf("status must be one of %v, not %q", Statuses, c.Status)
	case c.Text == "" && c.Question == "":
		return errors.New("a claim needs a text or a question")
	case len(c.Text) > maxText || len(c.Check) > maxText || len(c.Evidence) > maxText || len(c.Answer) > maxText || len(c.Original) > maxText || len(c.Change) > maxText:
		return fmt.Errorf("text, evidence and answer are limited to %d characters", maxText)
	case len(c.Question) > maxQuestion:
		return fmt.Errorf("a question is limited to %d characters", maxQuestion)
	}
	return nil
}

// Head says which reading of the app a point was checked against: the latest capture that changed any screen,
// or the git commit when nothing was captured yet. A confirmed point is flagged as old only when the screens
// have changed since, not on every commit.
func Head(project string) string {
	if es, err := os.ReadDir(filepath.Join(datadir.Path(project), "snapshots")); err == nil {
		last := ""
		for _, e := range es {
			if e.IsDir() && e.Name() > last {
				last = e.Name()
			}
		}
		if last != "" {
			return last
		}
	}
	return GitHead(project)
}

// GitHead is the short git commit of a project, or "" when it is not a git repository.
func GitHead(project string) string {
	out, err := exec.Command("git", "-C", project, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Add stores a new claim. Missing confidence defaults to medium and status to unreviewed.
func (s *Store) Add(c Claim) (Claim, error) {
	if c.Kind == "fix" || c.Kind == "redesign" { // the same suggestion twice is one suggestion
		for _, x := range s.List() {
			if x.Kind == c.Kind && x.Text == c.Text && (x.Status == "open" || x.Status == "queued" || x.Status == "struck") {
				return x, nil
			}
		}
	}
	if c.Confidence == "" {
		c.Confidence = "medium"
	}
	if c.Status == "" {
		c.Status = "unreviewed"
		if c.Kind == "fix" || c.Kind == "redesign" {
			c.Status = "open"
		}
	}
	if err := validate(c); err != nil {
		return Claim{}, err
	}
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	c.ID, c.At = hex.EncodeToString(b), time.Now().Unix()
	if c.Confirmed() {
		c.Commit = Head(s.project)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return c, s.save(append(s.load(), c))
}

// Update changes a claim. Editing the text keeps the original wording. Answering a question
// that had no text turns the answer into a kept claim; answering a claim that has text
// leaves it unsure until Claude reworks it.
func (s *Store) Update(id string, p Patch) (Claim, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.load()
	for i, c := range all {
		if c.ID != id {
			continue
		}
		if p.Text != nil && *p.Text != c.Text {
			if c.Original == "" {
				c.Original = c.Text
			}
			c.Text = *p.Text
		}
		set := func(dst *string, v *string) {
			if v != nil {
				*dst = *v
			}
		}
		set(&c.Evidence, p.Evidence)
		set(&c.Confidence, p.Confidence)
		set(&c.Question, p.Question)
		set(&c.Status, p.Status)
		set(&c.Check, p.Check)
		set(&c.Note, p.Note)
		set(&c.Files, p.Files)
		set(&c.Change, p.Change)
		if p.Answer != nil {
			c.Answer = *p.Answer
			if *p.Answer != "" && p.Status == nil {
				if c.Text == "" {
					c.Text, c.Status, c.Confidence = *p.Answer, "kept", "high"
				} else {
					c.Status = "unsure"
				}
			}
		}
		if err := validate(c); err != nil {
			return Claim{}, err
		}
		if c.Confirmed() && (p.Status != nil || p.Text != nil) {
			c.Commit = Head(s.project) // confirming again says "still true now"
		} else if !c.Confirmed() {
			c.Commit = ""
		}
		all[i] = c
		return c, s.save(all)
	}
	return Claim{}, fmt.Errorf("no claim with id %q", id)
}

// Remove deletes a claim. A fault or a suggestion is struck off instead: it stays on record,
// so the next check or design run does not bring it back.
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.load()
	for i, c := range all {
		if c.ID == id {
			if c.Kind == "fix" || c.Kind == "redesign" && strings.HasPrefix(c.Text, "Suggestion:") {
				all[i].Status = "struck"
				return s.save(all)
			}
			return s.save(append(all[:i], all[i+1:]...))
		}
	}
	return fmt.Errorf("no claim with id %q", id)
}

// Action is one thing the user did on the board, kept so a later run can see which choices repeat.
type Action struct {
	At       int64  `json:"at"`
	Action   string `json:"action"` // add, remove, or the new status ("kept", "struck", "done", ...); "edit" for a wording change
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`     // the point's wording, cut to 200 characters
	Evidence string `json:"evidence"` // where it points: a screen file or "mockup: NAME"
	Reason   string `json:"reason,omitempty"`
}

// LogAction appends what the user just did to actions.jsonl beside claims.json. It never fails a request.
func (s *Store) LogAction(action string, c Claim, reason string) {
	t := c.Text
	if r := []rune(t); len(r) > 200 {
		t = string(r[:200])
	}
	b, err := json.Marshal(Action{At: time.Now().Unix(), Action: action, ID: c.ID, Kind: c.Kind, Text: t, Evidence: c.Evidence, Reason: reason})
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(filepath.Dir(s.path), "actions.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}
