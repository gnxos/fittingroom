// Package jobs lets the board run Claude Code for the user: a click starts one fixed kind of job, the board shows
// what Claude is doing, and the user can cancel it. Jobs run on the user's own machine with their own Claude login.
// A job may write only inside .fitting-room/ unless it is an apply, which the user must confirm.
package jobs

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gnxos/aside"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/design"
	"github.com/gnxos/fittingroom/internal/fresh"
	"github.com/gnxos/fittingroom/internal/styles"
)

// Job is one run, saved to .fitting-room/jobs/<id>.json so the board can show it after a restart.
type Job struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	Title    string  `json:"title"`
	Status   string  `json:"status"` // running, done, failed or cancelled
	Started  int64   `json:"started"`
	Ended    int64   `json:"ended,omitempty"`
	Activity string  `json:"activity,omitempty"` // the latest thing Claude did, in a few words
	Summary  string  `json:"summary,omitempty"`  // Claude's closing message
	CostUSD  float64 `json:"costUsd,omitempty"`
	Skipped  bool    `json:"skipped,omitempty"` // a capture that was not needed: no file changed, so Claude was not run
	Err      string  `json:"error,omitempty"`
	Screen   string  `json:"screen,omitempty"`
	Blocked  bool    `json:"blocked,omitempty"` // a capture stopped by the personal-data check
}

// BlockedFile is written by a capture that the personal-data check stopped, and removed by one that works.
const BlockedFile = "capture-blocked"

// Request says what to run. Every field is checked before anything starts.
type Request struct {
	Kind    string `json:"kind"`
	Screen  string `json:"screen"`  // for a redesign: the screen name; empty uses the marked screens
	Style   string `json:"style"`   // for a redesign: a style name, "compare", or empty for the default
	Words   string `json:"words"`   // for a redesign: what the person wants, in their words
	Area    string `json:"area"`    // for a redesign: "left,top,width,height" in percent, to change only that part
	Fresh   bool   `json:"fresh"`   // for a redesign: start from a blank page, not from today's layout
	Point   string `json:"point"`   // for a redesign: the id of one "more like this" or "tweak" point to do
	System  string `json:"system"`  // for a preview: the design system to try
	Confirm bool   `json:"confirm"` // required for an apply, which changes the user's project
}

var (
	// ErrBusy means a job is already running; the board runs one at a time so two Claudes never edit the same files.
	// Others wait their turn; ErrBusy is only for asking the same thing twice.
	ErrBusy = errors.New("that job is already running or waiting")
	// ErrNoClaude means the Claude Code command-line tool was not found.
	ErrNoClaude = errors.New("Claude Code isn't installed on this machine, so the job can't run. Install it so the `claude` command works, then try again.")

	areaRe   = regexp.MustCompile(`^(\d{1,3},){3}\d{1,3}$`)
	screenRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._ -]{0,80}$`)
	pointRe  = regexp.MustCompile(`^[0-9a-f]{8}$`)
	kinds    = map[string]string{"preview": "Preview a design system", "look": "Write a look from a style", "scan": "Scan the whole app", "overview": "Explain what this app does", "redesign": "Design a screen", "understand": "Understand what I meant", "read": "Read the app", "recheck": "Capture the app", "recapture": "Capture anyway", "capture-data": "Capture with personal data", "rework": "Rework the points", "suggest": "Suggest improvements", "apply": "Apply the chosen look to my project"}
)

// Runner runs jobs for one project.
type Runner struct {
	Project string
	Claude  string // path to the claude tool; found on PATH when empty
	Timeout time.Duration

	mu  sync.Mutex
	cur *run
	// shortcut: the waiting list lives in memory, so a board restart drops it; save it if that starts to hurt
	waiting []waiting
	lastID  int64
}

type waiting struct {
	job Job
	req Request
}

type run struct {
	req    Request
	job    Job
	cancel context.CancelFunc
	cmd    *exec.Cmd
	killed bool
}

func dir(project string) string { return filepath.Join(datadir.Path(project), "jobs") }

func (r *Runner) claudePath() (string, error) {
	if r.Claude != "" {
		return r.Claude, nil
	}
	if p, err := aside.Find(); err == nil {
		return p, nil
	}
	return "", ErrNoClaude
}

// prompt turns a validated request into the text Claude is given and the tools it may use.
func prompt(project string, q Request) (title, text string, tools []string, err error) {
	title, ok := kinds[q.Kind]
	if !ok {
		return "", "", nil, fmt.Errorf("unknown job %q", q.Kind)
	}
	if q.Screen != "" && !screenRe.MatchString(q.Screen) {
		return "", "", nil, fmt.Errorf("not a screen name: %q", q.Screen)
	}
	if q.Style != "" && q.Style != "compare" {
		all, _ := styles.Registry()
		found := false
		for _, s := range all {
			found = found || s.Name == q.Style
		}
		if !found {
			return "", "", nil, fmt.Errorf("no style named %q", q.Style)
		}
	}
	// Claude may run only fitting-room, read files, and write inside .fitting-room: nothing else, no prompts.
	tools = []string{"Bash(fitting-room:*)", "Read", "Glob", "Grep", "Write(.fitting-room/**)", "Edit(.fitting-room/**)", "Skill(fitting-room:*)"} // only this plugin's own skills
	inBoard := " You are running inside the Fitting Room board and I am looking at it now: do not start, stop or restart the board, and give no board address."
	notes := inBoard + " My words are in .fitting-room/intent.md, my notes for each screen are in .fitting-room/review.json, and my drawings are pictures in .fitting-room/annotations/; read them first if they exist."
	// the jobs that edit the project, each only after the person has confirmed it
	edits := []string{"Bash(fitting-room:*)", "Bash(git:*)", "Bash(npm test:*)", "Bash(go test:*)", "Bash(pytest:*)", "Bash(make test:*)", "Read", "Glob", "Grep", "Write", "Edit"}
	switch q.Kind {
	case "redesign":
		if q.Point != "" {
			if !pointRe.MatchString(q.Point) {
				return "", "", nil, fmt.Errorf("not a point id: %q", q.Point)
			}
			text = "/fitting-room:design screen." + notes + " Do only step 0b, for the point with id " + q.Point + "."
			break
		}
		args := strings.TrimSpace(q.Screen + " " + q.Style)
		text = "/fitting-room:design screen " + args + "." + notes
		if len([]rune(q.Words)) > 600 || q.Area != "" && !areaRe.MatchString(q.Area) {
			return "", "", nil, errors.New("keep your words under 600 characters, and mark the part on the picture")
		}
		switch {
		case q.Fresh:
			text += " Start from a blank page (step 0a)."
		case q.Area != "":
			text += " Change only this part of the screen (step 0a), as left,top,width,height in percent: " + q.Area + "."
		}
		if w := strings.TrimSpace(q.Words); w != "" {
			text += " What I want (step 0a): " + w
		}
	case "look": // Claude reads one style and writes a look (tokens) for this app; nothing in the project changes
		if q.Style == "" || q.Style == "compare" {
			return "", "", nil, errors.New("pick one style to write a look from")
		}
		title = "Write a look from " + q.Style
		text = "/fitting-room:design system-from " + q.Style + "." + inBoard
	case "preview": // screenshots with the look injected; the project's files are not touched
		sys, err := design.Find(project, q.System)
		if err != nil {
			return "", "", nil, err
		}
		title = "Preview " + sys.Name
		text = "/fitting-room:design system " + sys.Name + ". Preview only: map the variables and run the preview (steps 2 and 3), and do not apply it." + inBoard
	case "scan":
		text = "/fitting-room:fitting-room." + inBoard
	case "overview":
		text = "/fitting-room:capture-app." + inBoard
	case "understand":
		text = "/fitting-room:understand." + notes
	case "read":
		text = "/fitting-room:capture-app." + inBoard
	case "recheck":
		text = "/fitting-room:capture-app." + inBoard
	case "recapture": // the capture was skipped because no project file changed, but the app's data may have
		text = "/fitting-room:capture-app --force. Capture even though no project file changed: add --force to the capture command." + inBoard
	case "capture-data": // only after the person has said yes to personal data in the screenshots
		if !q.Confirm {
			return "", "", nil, errors.New("screenshots may show personal data: confirm it first")
		}
		text = "/fitting-room:capture-app --force --allow-user-data. I typed --allow-user-data: I pressed the button on the board and confirmed that the screenshots may show personal data." + inBoard
	case "rework": // the points I marked wrong or not sure; no new capture
		text = "/fitting-room:capture-app. Do only part C4 (rework): fix the points I marked wrong or not sure from my words, and do not capture again or write other new points." + inBoard
	case "suggest":
		text = "/fitting-room:design." + inBoard
	case "apply":
		if !q.Confirm {
			return "", "", nil, errors.New("applying changes your project: confirm it first")
		}
		text = strings.TrimSpace("/fitting-room:apply "+q.Screen) + "." + inBoard + " I confirmed in the board that you may edit my project on a new git branch."
		tools = edits
	}
	return title, text, tools, nil
}

// Start begins a job in the background, or puts it in line behind the running one.
func (r *Runner) Start(q Request) (Job, error) {
	title, _, _, err := prompt(r.Project, q)
	if err != nil {
		return Job{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cur == nil || r.cur.job.Status != "running" {
		return r.launch(q)
	}
	if r.cur.req == q || slices.ContainsFunc(r.waiting, func(w waiting) bool { return w.req == q }) {
		return Job{}, ErrBusy
	}
	j := Job{ID: r.newID(), Kind: q.Kind, Title: title, Screen: q.Screen, Status: "queued"}
	r.waiting = append(r.waiting, waiting{j, q})
	return j, nil
}

func (r *Runner) newID() string {
	r.lastID = max(time.Now().UnixMilli(), r.lastID+1)
	return fmt.Sprintf("%d", r.lastID)
}

// launch starts q now. The caller holds r.mu and nothing is running.
func (r *Runner) launch(q Request) (Job, error) {
	title, text, tools, err := prompt(r.Project, q)
	if err != nil {
		return Job{}, err
	}
	if q.Kind == "recheck" { // nothing changed: the same pictures and reading, so do not pay for a Claude run
		if f := fresh.Check(r.Project); f.CapturedAt != 0 && !f.Changed {
			return r.skip(title, time.Unix(f.CapturedAt, 0).Format("2 Jan 15:04"))
		}
	}
	claude, err := r.claudePath()
	if err != nil {
		return Job{}, err
	}
	if _, err := datadir.Ensure(r.Project); err != nil {
		return Job{}, err
	}
	if err := os.MkdirAll(dir(r.Project), 0o755); err != nil {
		return Job{}, err
	}
	timeout := r.Timeout
	if timeout == 0 {
		timeout = 25 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	id := r.newID()
	args := []string{"-p", text, "--output-format", "stream-json", "--verbose", "--permission-mode", "acceptEdits", "--allowedTools"}
	args = append(args, tools...)
	cmd := exec.CommandContext(ctx, claude, args...)
	cmd.Dir = r.Project
	cmd.Env = append(os.Environ(), "FITTING_ROOM_JOB=1") // tells fitting-room it runs inside the board
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) } // the whole group, so no stray child keeps writing
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return Job{}, err
	}
	logf, _ := os.Create(filepath.Join(dir(r.Project), id+".log"))
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		cancel()
		return Job{}, err
	}
	rn := &run{req: q, job: Job{ID: id, Kind: q.Kind, Title: title, Screen: q.Screen, Status: "running", Started: time.Now().Unix(), Activity: "Starting"}, cancel: cancel, cmd: cmd}
	r.cur = rn
	r.save(rn.job)
	go r.watch(rn, stdout, logf)
	return rn.job, nil
}

// skip records a capture that was not needed, as a finished job that cost nothing.
func (r *Runner) skip(title, at string) (Job, error) {
	if err := os.MkdirAll(dir(r.Project), 0o755); err != nil {
		return Job{}, err
	}
	now := time.Now()
	j := Job{ID: r.newID(), Kind: "recheck", Title: title, Status: "done", Started: now.Unix(), Ended: now.Unix(), Skipped: true,
		Summary: "Nothing in the project changed since the last capture (" + at + "), so no new screenshots were taken."}
	r.cur = &run{job: j, cancel: func() {}}
	r.save(j)
	return j, nil
}

// watch reads Claude's stream, keeps the job's latest activity, and records how it ended.
func (r *Runner) watch(rn *run, stdout io.Reader, logf *os.File) {
	defer logf.Close()
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	var written int64
	for sc.Scan() {
		line := sc.Bytes()
		if written += int64(len(line)); written < 5<<20 {
			_, _ = logf.Write(append(line, '\n'))
		}
		r.apply(rn, line)
	}
	err := rn.cmd.Wait()
	rn.cancel()
	r.mu.Lock()
	defer r.mu.Unlock()
	rn.job.Ended = time.Now().Unix()
	// fitting-room leaves this file when the check stops a capture; Claude's words are not relied on
	if st, err := os.Stat(filepath.Join(datadir.Path(r.Project), BlockedFile)); err == nil && st.ModTime().Unix() >= rn.job.Started {
		rn.job.Blocked = true
	}
	switch {
	case rn.killed:
		rn.job.Status = "cancelled"
	case err != nil && rn.job.Status == "running":
		rn.job.Status, rn.job.Err = "failed", err.Error()
	case rn.job.Status == "running":
		rn.job.Status = "done"
	}
	r.save(rn.job)
	r.next()
}

// next starts the first waiting job that can start. The caller holds r.mu.
func (r *Runner) next() {
	for len(r.waiting) > 0 && r.cur.job.Status != "running" {
		w := r.waiting[0]
		r.waiting = r.waiting[1:]
		if _, err := r.launch(w.req); err != nil {
			w.job.Status, w.job.Err, w.job.Ended = "failed", err.Error(), time.Now().Unix()
			r.save(w.job)
		}
	}
}

// Waiting lists the jobs in line, first one next.
func (r *Runner) Waiting() []Job {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []Job{}
	for _, w := range r.waiting {
		out = append(out, w.job)
	}
	return out
}

// apply folds one stream event into the job.
func (r *Runner) apply(rn *run, line []byte) {
	var ev struct {
		Type    string  `json:"type"`
		Result  string  `json:"result"`
		IsError bool    `json:"is_error"`
		Cost    float64 `json:"total_cost_usd"`
		Message struct {
			Content []struct {
				Type  string `json:"type"`
				Name  string `json:"name"`
				Text  string `json:"text"`
				Input struct {
					FilePath    string `json:"file_path"`
					Command     string `json:"command"`
					Description string `json:"description"`
				} `json:"input"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	switch ev.Type {
	case "assistant":
		for _, c := range ev.Message.Content {
			switch c.Type {
			case "tool_use":
				what := c.Input.FilePath
				if what == "" {
					what = c.Input.Description
				}
				if what == "" {
					what = c.Input.Command
				}
				rn.job.Activity = short(c.Name + ": " + what)
			case "text":
				if t := strings.TrimSpace(c.Text); t != "" {
					rn.job.Activity = short(t)
				}
			}
		}
	case "result":
		rn.job.Summary, rn.job.CostUSD = ev.Result, ev.Cost
		if ev.IsError {
			rn.job.Status, rn.job.Err = "failed", short(ev.Result)
		}
	default:
		return
	}
	r.save(rn.job)
}

func short(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 110 {
		s = s[:107] + "..."
	}
	return s
}

func (r *Runner) save(j Job) {
	b, _ := json.Marshal(j)
	_ = os.WriteFile(filepath.Join(dir(r.Project), j.ID+".json"), b, 0o644)
}

// Cancel stops the running job, or takes a waiting one out of the line.
func (r *Runner) Cancel(id string) error {
	r.mu.Lock()
	if i := slices.IndexFunc(r.waiting, func(w waiting) bool { return w.job.ID == id }); i >= 0 {
		r.waiting = slices.Delete(r.waiting, i, i+1)
		r.mu.Unlock()
		return nil
	}
	rn := r.cur
	if rn == nil || rn.job.ID != id || rn.job.Status != "running" {
		r.mu.Unlock()
		return errors.New("that job is not running")
	}
	rn.killed = true
	r.mu.Unlock()
	rn.cancel()
	return nil
}

// Current is the running job, or the last one that ran in this session.
func (r *Runner) Current() *Job {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cur == nil {
		return nil
	}
	j := r.cur.job
	return &j
}

// Recent lists the latest saved jobs, newest first.
func (r *Runner) Recent(n int) []Job {
	files, _ := filepath.Glob(filepath.Join(dir(r.Project), "*.json"))
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	out := []Job{}
	for _, f := range files {
		if len(out) == n {
			break
		}
		var j Job
		if b, err := os.ReadFile(f); err == nil && json.Unmarshal(b, &j) == nil {
			r.mu.Lock()
			live := r.cur != nil && r.cur.job.ID == j.ID
			r.mu.Unlock()
			if j.Status == "running" && !live { // the board was restarted while it ran
				j.Status, j.Err = "failed", "interrupted: the board was restarted"
			}
			out = append(out, j)
		}
	}
	return out
}

// Busy reports whether a job is running.
func (r *Runner) Busy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cur != nil && r.cur.job.Status == "running"
}
