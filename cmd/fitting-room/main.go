// Command fitting-room runs the local Fitting Room board.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/gnxos/aside/guard"
	asidequeue "github.com/gnxos/aside/queue"
	asideserver "github.com/gnxos/aside/server"
	"github.com/gnxos/fittingroom/internal/apply"
	"github.com/gnxos/fittingroom/internal/capture"
	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/daemon"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/design"
	"github.com/gnxos/fittingroom/internal/detect"
	"github.com/gnxos/fittingroom/internal/docs"
	"github.com/gnxos/fittingroom/internal/doctor"
	"github.com/gnxos/fittingroom/internal/fresh"
	"github.com/gnxos/fittingroom/internal/jobs"
	"github.com/gnxos/fittingroom/internal/readlog"
	"github.com/gnxos/fittingroom/internal/recheck"
	"github.com/gnxos/fittingroom/internal/server"
	"github.com/gnxos/fittingroom/internal/snapshot"
	"github.com/gnxos/fittingroom/internal/status"
	"github.com/gnxos/fittingroom/internal/styles"
)

const version = "0.0.1"

const usage = `fitting-room ` + version + `

  start   [--project DIR] [--port 8890]            show the board, starting it in the background if needed
  stop    [--project DIR]                          stop this project's board
  status  [--project DIR]                          where this project is and what the next step is
  detect  [--project DIR]                          find the web app running from this project
  capture [--project DIR] [--base URL] [/path ...] screenshot the running app (desktop, phone, light, dark);
                                                   finds the app and its pages itself when not given.
                                                   Stops (exit 3) if pages show personal data unless --allow-user-data.
                                                   --flow FILE adds screens reached by clicking (see the capture-app command).
  design  list | themes | suggest FILE | preview NAME --base URL | apply NAME   choose a design system and see it on your own site
  readlog add|list|pending                         what was read on each screen; pending = new or changed screens only
  changed [--project DIR]                          which screens changed since the last capture (kept as dated snapshots, last 5)
  brief   [--project DIR] [--force] [--report]     draft the design brief from the confirmed points (kept if already saved);
                                                   --report prints the Design Report for people instead
  design-slop --base URL /page ...                 check a proposed page for a generic look and accessibility faults (exit 1 if any)
  recheck [--project DIR]                          add the faults the capture measured as fixes, then test every fix again
  claim   add|list|rm [--project DIR] ...          what Claude believes about the app's users and design
                                                   add --kind users|design --text T [--evidence E] [--confidence high|medium|low]
                                                       [--question Q] [--status S] [--change C]; with --id ID it updates only the flags given
                                                   list   prints every claim with the user's verdict
                                                   rm ID  deletes one
  serve   [--project DIR] [--port 8890] [--open]   run the board in the foreground
  doctor                                          check the tools it relies on
  version`

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		return
	}
	switch os.Args[1] {
	case "version", "--version":
		fmt.Println(version)
	case "doctor":
		os.Exit(runDoctor())
	case "start", "stop":
		fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		port := fs.Int("port", 8890, "first port to try")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		if os.Getenv("FITTING_ROOM_JOB") == "1" { // Claude is running inside the board: it must not stop or restart the board that runs it
			if in, ok := daemon.Running(abs); ok {
				fmt.Printf("Fitting Room board: %s (already running; left as it is)\n", in.URL)
			} else {
				fmt.Println("Not changing the board from inside a job.")
			}
			return
		}
		if os.Args[1] == "stop" {
			was, err := daemon.Stop(abs)
			if err != nil {
				fatal(err)
			}
			if was {
				fmt.Println("Fitting Room board stopped.")
			} else {
				fmt.Println("No Fitting Room board is running for this project.")
			}
			return
		}
		exe, err := os.Executable()
		if err != nil {
			fatal(err)
		}
		in, state, err := daemon.Start(abs, exe, *port)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("Fitting Room board: %s (%s)\n", in.URL, state)
	case "status":
		fs := flag.NewFlagSet("status", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		r := status.Compute(abs)
		who := "the user, on the board"
		if r.ClaudeNext {
			who = "Claude"
		}
		fmt.Printf("stage: %s\nscreens: %d (%d skipped)\nclaims: %d (%d confirmed, %d unchecked, %d wrong, %d not sure, %d open questions)\nnext: %s\nwho does it: %s\n",
			r.Stage, r.Screens, r.Skipped, r.Claims, r.Confirmed, r.Unreviewed, r.Wrong, r.Unsure, r.OpenQuestions, r.Next, who)
		fmt.Printf("fixes: %d (%d open, %d queued for Claude)\n", r.Fixes, r.OpenFixes, r.QueuedFixes)
	case "detect":
		fs := flag.NewFlagSet("detect", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		apps, err := detect.Find(context.Background(), abs)
		if err != nil {
			fatal(err)
		}
		if len(apps) == 0 {
			fmt.Println("Fitting Room can't find your app. Start it yourself from this project, then try again. Fitting Room never starts it.")
			os.Exit(1)
		}
		for _, a := range apps {
			fmt.Printf("%s  (%s, pid %d)\n", a.URL, a.Command, a.PID)
		}
	case "claim":
		runClaim(os.Args[2:])
	case "design":
		if len(os.Args) < 3 {
			fatal(fmt.Errorf("usage: design list | design themes | design suggest FILE | design save-look FILE | design preview NAME --base URL [--flow FILE] | design apply NAME"))
		}
		sub := os.Args[2]
		fs := flag.NewFlagSet("design", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		base := fs.String("base", "", "address of the running app (preview)")
		flowFile := fs.String("flow", "", "JSON file listing screens reached by clicking (preview)")
		userData := fs.Bool("allow-user-data", false, "capture even if pages look like they show personal data")
		remote := fs.Bool("allow-remote", false, "allow an address outside this machine and network")
		rest := os.Args[3:]
		name := ""
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") { // the name may come before the flags
			name, rest = rest[0], rest[1:]
		}
		_ = fs.Parse(rest)
		if name == "" && fs.NArg() > 0 {
			name = fs.Arg(0)
		}
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		if sub == "list" {
			chosen, _ := design.Chosen(abs)
			for _, s := range design.Systems {
				mark := ""
				if s.Name == chosen.System {
					mark = "  [chosen " + chosen.At + "]"
				}
				fmt.Printf("%s%s\n  %s\n  fonts: %s / %s, corners %s\n", s.Name, mark, s.Feel, s.Tokens["font-display"], s.Tokens["font-body"], s.Tokens["radius"])
			}
			return
		}
		if sub == "themes" { // what Claude chooses its suggestions from
			for _, t := range design.Themes(abs) {
				fmt.Printf("%s | %s | %s\n", t.Name, t.Feel, t.Keywords)
			}
			state := "none"
			if s, ok := design.LoadSuggestions(abs); ok {
				if state = "current"; s.Points != design.PointsStamp(abs) {
					state = "out of date"
				}
			}
			fmt.Println("suggestions:", state)
			return
		}
		if sub == "suggest" {
			data, err := os.ReadFile(name)
			if err != nil {
				fatal(err)
			}
			if err := design.SaveSuggestions(abs, data); err != nil {
				fatal(err)
			}
			fmt.Println("Saved: the board shows them on the Design system tab.")
			return
		}
		if sub == "save-look" { // a look Claude wrote from a style: a JSON file of tokens, checked before it is kept
			data, err := os.ReadFile(name)
			if err != nil {
				fatal(err)
			}
			var l design.Look
			if err := json.Unmarshal(data, &l); err != nil {
				fatal(fmt.Errorf("the look file is not valid JSON: %w", err))
			}
			sys, err := design.SaveLook(abs, l)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("Saved %s. Preview it with: fitting-room design preview %s --base ADDRESS\n", sys.Name, sys.Name)
			return
		}
		if name == "" {
			fatal(fmt.Errorf("name a design system: fitting-room design list"))
		}
		sys, err := design.Find(abs, name)
		if err != nil {
			fatal(err)
		}
		tm, err := design.LoadMap(abs)
		if err != nil {
			fatal(err)
		}
		switch sub {
		case "preview":
			if *base == "" {
				fatal(fmt.Errorf("preview needs --base, the address of the running app"))
			}
			var screens []capture.Screen
			if *flowFile != "" {
				if screens, err = capture.LoadFlow(*flowFile); err != nil {
					fatal(err)
				}
			}
			if tm == nil {
				fmt.Println("note: no .fitting-room/tokenmap.json, so the preview only sets page background, text colour and fonts, not the app's own variables")
			}
			out := design.PreviewDir(abs, sys.Name)
			if _, err := datadir.Ensure(abs); err != nil {
				fatal(err)
			}
			res, err := capture.Run(context.Background(), capture.Options{BaseURL: *base, Out: out, AllowRemote: *remote, AllowUserData: *userData, Flow: screens, ExtraCSS: design.Preview(sys, tm)})
			var ude *capture.UserDataError
			if errors.As(err, &ude) {
				fmt.Fprintln(os.Stderr, "fitting-room: "+ude.Error())
				os.Exit(3)
			}
			if err != nil {
				fatal(err)
			}
			fmt.Printf("Previewed %s: %d screenshots in %s\nFonts show only if installed on this machine; the real change loads them.\n", sys.Name, res.Screens, out)
		case "apply":
			c, err := design.Choose(abs, sys.Name)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("Chosen: %s (%s)\n\n", c.System, c.At)
			if tm == nil {
				fmt.Println("There is no .fitting-room/tokenmap.json yet: write it first, mapping each token (bg, surface, text, muted, line, accent, on-accent, radius, border, font-display, font-body) to the app's own CSS variable.")
				fmt.Println("Tokens for this system:")
				for k, v := range sys.Tokens {
					fmt.Printf("  %s: %s\n", k, v)
				}
				return
			}
			fmt.Print(design.Root(sys, tm))
		default:
			fatal(fmt.Errorf("unknown design command %q", sub))
		}
	case "readlog":
		fs := flag.NewFlagSet("readlog", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		screen := fs.String("screen", "", "screenshot file name (add)")
		note := fs.String("note", "", "what you saw on it, one or two lines (add)")
		if len(os.Args) < 3 {
			fatal(fmt.Errorf("usage: readlog add --screen FILE --note TEXT | readlog list | readlog pending"))
		}
		_ = fs.Parse(os.Args[3:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		switch os.Args[2] {
		case "add":
			if *screen == "" || *note == "" {
				fatal(fmt.Errorf("add needs --screen and --note"))
			}
			if err := readlog.Add(abs, *screen, *note); err != nil {
				fatal(err)
			}
			fmt.Println("logged " + *screen)
		case "list":
			for _, e := range readlog.List(abs) {
				fmt.Printf("%s (%s): %s\n", e.Screen, e.At, e.Note)
			}
		case "pending":
			p := readlog.Pending(abs)
			for _, f := range p {
				fmt.Println(f)
			}
			fmt.Printf("%d screens still to read (new or changed since they were read)\n", len(p))
		default:
			fatal(fmt.Errorf("unknown readlog command %q", os.Args[2]))
		}
	case "changed":
		fs := flag.NewFlagSet("changed", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		d := snapshot.Changed(abs)
		if d.Snapshot == "" {
			fmt.Println("No earlier capture to compare with yet. Capture again after the app changes.")
			return
		}
		fmt.Printf("Compared with the capture of %s:\n", snapshot.Label(d.Snapshot))
		for _, f := range d.Changed {
			fmt.Println("CHANGED: " + f)
		}
		for _, f := range d.New {
			fmt.Println("NEW: " + f)
		}
		for _, f := range d.Removed {
			fmt.Println("REMOVED: " + f)
		}
		if d.Same() {
			fmt.Println("Nothing changed on any screen.")
		}
	case "apply":
		if len(os.Args) < 3 {
			fatal(fmt.Errorf("usage: apply start NAME | apply continue | apply diff | apply merge | apply undo | apply done"))
		}
		fs := flag.NewFlagSet("apply", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		rest := os.Args[3:]
		name := ""
		if os.Args[2] == "start" && len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			name, rest = rest[0], rest[1:]
		}
		_ = fs.Parse(rest)
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		switch os.Args[2] {
		case "start":
			r, err := apply.Start(abs, name)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("on branch %s (started from %s). Edit and commit here; your %s branch is untouched.\n", r.Branch, r.Base, r.Base)
		case "continue":
			r, err := apply.Continue(abs)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("continuing on branch %s (started from %s)\n", r.Branch, r.Base)
		case "merge":
			r, err := apply.Merge(abs)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("merged %s into %s and closed the change\n", r.Branch, r.Base)
		case "diff":
			out, err := apply.Diff(abs)
			if err != nil {
				fatal(err)
			}
			fmt.Println(out)
		case "undo":
			r, err := apply.Undo(abs)
			if err != nil {
				fatal(err)
			}
			fmt.Printf("deleted %s and switched back to %s\n", r.Branch, r.Base)
		case "done":
			r, ok := apply.Load(abs)
			if !ok {
				fatal(fmt.Errorf("no changes are open"))
			}
			if err := apply.Close(abs); err != nil {
				fatal(err)
			}
			fmt.Printf("forgot %s; merge it yourself with: git switch %s && git merge %s\n", r.Branch, r.Base, r.Branch)
		default:
			fatal(fmt.Errorf("usage: apply start NAME | apply continue | apply diff | apply merge | apply undo | apply done"))
		}
	case "styles":
		if len(os.Args) < 3 {
			fatal(fmt.Errorf("usage: styles list | styles add NAME... | styles add --starter | styles rm NAME"))
		}
		fs := flag.NewFlagSet("styles", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		starter := fs.Bool("starter", false, "add the starter styles")
		_ = fs.Parse(os.Args[3:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		all, err := styles.List(abs)
		if err != nil {
			fatal(err)
		}
		switch os.Args[2] {
		case "list":
			for _, st := range all {
				mark := "  "
				if st.Installed {
					mark = "* "
				}
				fmt.Printf("%s%-16s %s\n", mark, st.Name, st.Feel)
			}
			fmt.Println("(* installed in this project)")
		case "add":
			names := fs.Args()
			if *starter {
				for _, st := range all {
					if st.Starter {
						names = append(names, st.Name)
					}
				}
			}
			if len(names) == 0 {
				fatal(fmt.Errorf("name a style, or use --starter"))
			}
			for _, n := range names {
				if err := styles.Add(abs, n); err != nil {
					fatal(err)
				}
				fmt.Printf("installed %s in %s\n", n, styles.Dir(abs, n))
			}
		case "rm":
			for _, n := range fs.Args() {
				if err := styles.Remove(abs, n); err != nil {
					fatal(err)
				}
				fmt.Printf("removed %s\n", n)
			}
		default:
			fatal(fmt.Errorf("usage: styles list | styles add NAME... | styles rm NAME"))
		}
	case "brief":
		fs := flag.NewFlagSet("brief", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		force := fs.Bool("force", false, "replace the saved brief with a fresh draft")
		report := fs.Bool("report", false, "print the Design Report instead")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		if *report {
			fmt.Print(docs.Build(abs))
			return
		}
		path, err := docs.WriteBrief(abs, *force)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("%s\n\n%s", path, docs.ReadBrief(abs))
	case "design-slop":
		fs := flag.NewFlagSet("design-slop", flag.ExitOnError)
		base := fs.String("base", "", "address that serves the page, for example the board's address for a mock-up")
		allow := fs.String("allow", "", "comma-separated checks to accept, for example drawnIllustration")
		stamp := fs.Bool("stamp", false, "also require the Hallmark stamp as the first line of the CSS (for pages built with Hallmark)")
		scope := fs.String("scope", "page", "page (a landing page or mock-up) or app (a dense tool screen, exempt from the word budget and container cap)")
		_ = fs.Parse(os.Args[2:])
		if *base == "" || fs.NArg() == 0 {
			fatal(fmt.Errorf("usage: design-slop --base URL /path [/path...]  (for a mock-up: --base <board address> /mockups/NAME.html)"))
		}
		tmp, err := os.MkdirTemp("", "fitting-room-gate-")
		if err != nil {
			fatal(err)
		}
		defer os.RemoveAll(tmp)
		if _, err := capture.Run(context.Background(), capture.Options{BaseURL: *base, Paths: fs.Args(), Out: tmp}); err != nil {
			fatal(err)
		}
		issues, err := recheck.GateWith(tmp, recheck.GateOptions{App: *scope == "app", Stamp: *stamp, Allow: allowSet(*allow)})
		if err != nil {
			fatal(err)
		}
		for _, i := range issues {
			fmt.Println("ISSUE: " + i)
		}
		if len(issues) > 0 {
			fmt.Printf("%d issues: revise and run again\n", len(issues))
			os.Exit(1)
		}
		fmt.Println("clean: no generic-look or accessibility faults found")
	case "recheck":
		fs := flag.NewFlagSet("recheck", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		lines, err := recheck.Run(abs)
		if err != nil {
			fatal(err)
		}
		open := 0
		for _, l := range lines {
			fmt.Println(l)
			if strings.HasPrefix(l, "STILL OPEN") || strings.HasPrefix(l, "NEW") {
				open++
			}
		}
		fmt.Printf("%d fixes checked, %d still open\n", len(lines), open)
	case "capture":
		fs := flag.NewFlagSet("capture", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		base := fs.String("base", "", "address of the running app; found automatically when omitted")
		remote := fs.Bool("allow-remote", false, "allow an address outside this machine and network (a deployed site you own)")
		userData := fs.Bool("allow-user-data", false, "capture even if pages look like they show personal data")
		flowFile := fs.String("flow", "", "JSON file listing screens reached by clicking (tabs, menus, panels)")
		force := fs.Bool("force", false, "capture again even if no file in the project changed since the last capture")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
		}
		// Nothing changed since the last capture: the pictures would be the same. Pages named on the command line mean "take these", so they are not skipped.
		// shortcut: only files are compared, so a change in the app's data or a deploy of a remote site is not seen; use --force then.
		if r := fresh.Check(abs); !*force && fs.NArg() == 0 && r.CapturedAt != 0 && !r.Changed {
			fmt.Printf("Capture skipped: no file in this project has changed since the last capture (%s), so your screenshots are current. You can still ask for a new capture with --force.\n", time.Unix(r.CapturedAt, 0).Format("2 Jan 15:04"))
			return
		}
		out, err := datadir.Ensure(abs)
		if err != nil {
			fatal(err)
		}
		if *base == "" {
			apps, err := detect.Find(context.Background(), abs)
			if err != nil {
				fatal(err)
			}
			switch len(apps) {
			case 0:
				fatal(fmt.Errorf("Fitting Room can't find your app. Start it yourself from this project, then try again. Fitting Room never starts it. If it runs somewhere else, pass --base with its address"))
			case 1:
				*base = apps[0].URL
				fmt.Printf("Found your app: %s (%s, pid %d)\n", apps[0].URL, apps[0].Command, apps[0].PID)
			default:
				var list []string
				for _, a := range apps {
					list = append(list, a.URL)
				}
				fatal(fmt.Errorf("several apps are running from this project (%s); pass --base with the one to capture", strings.Join(list, ", ")))
			}
		}
		var screens []capture.Screen
		// The screens reached by clicking are part of every capture: taking the pages alone first would replace
		// their pictures, and lose them if the second run stopped.
		if saved := filepath.Join(out, "flow.json"); *flowFile == "" {
			if _, err := os.Stat(saved); err == nil {
				*flowFile = saved
			}
		}
		if *flowFile != "" {
			if screens, err = capture.LoadFlow(*flowFile); err != nil {
				fatal(err)
			}
		}
		if name, err := snapshot.Take(abs); err != nil {
			fmt.Fprintln(os.Stderr, "fitting-room: could not keep the earlier capture:", err)
		} else if name != "" {
			fmt.Printf("Kept the earlier capture as snapshot %s\n", name)
		}
		res, err := capture.Run(context.Background(), capture.Options{BaseURL: *base, Paths: fs.Args(), Out: out, AllowRemote: *remote, AllowUserData: *userData, Flow: screens})
		var ude *capture.UserDataError
		if errors.As(err, &ude) {
			_ = os.WriteFile(filepath.Join(out, jobs.BlockedFile), []byte(ude.Error()), 0o644)
			fmt.Fprintln(os.Stderr, "fitting-room: "+ude.Error())
			os.Exit(3)
		}
		if err != nil {
			fatal(err)
		}
		_ = os.Remove(filepath.Join(out, jobs.BlockedFile))
		fmt.Printf("Captured %d screenshots of %d page(s): %s\n", res.Screens, len(res.Pages), strings.Join(res.Pages, " "))
		for _, f := range res.Flow {
			if f.OK {
				fmt.Printf("  screen captured (%s): %s\n", f.Device, f.Name)
			} else {
				fmt.Printf("  screen SKIPPED (%s): %s: %s\n", f.Device, f.Name, f.Reason)
			}
		}
	case "guard": // the write check Claude Code runs before each edit the side panel makes
		os.Exit(guard.Run(os.Stdin, os.Getenv(guard.Env), os.Stderr))
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		port := fs.Int("port", 8890, "first port to try")
		open := fs.Bool("open", false, "open the board in the browser")
		allow := fs.String("allow", "", "files the side panel's agent may change, as comma-separated globs (else the project's .fitting-room/aside.json, else the built-in list)")
		askf := fs.String("ask", "", "files inside --allow that need your yes in the side panel first (else .fitting-room/aside.json, else the built-in list)")
		_ = fs.Parse(os.Args[2:])
		if err := serve(*project, *port, *open, *allow, *askf); err != nil {
			fatal(err)
		}
	default:
		fmt.Println(usage)
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "fitting-room:", err)
	os.Exit(1)
}

func runDoctor() int {
	code := 0
	for _, c := range doctor.Run() {
		if c.OK {
			fmt.Printf("ok       %-18s %s\n", c.Name, c.Path)
		} else {
			fmt.Printf("missing  %-18s %s\n", c.Name, c.Fix)
			code = 1
		}
	}
	return code
}

// Built-in lists for a tool that designs screens: screen files go straight to Claude, code, Markdown and settings ask first.
// A project changes them in .fitting-room/aside.json: {"allow": ["**/*.go"], "ask": []}.
var (
	defaultAllow = "**/*.css,**/*.html,**/*.js,**/*.jsx,**/*.tsx,**/*.svg,**/*.go,**/*.py,**/*.rb,**/*.php,**/*.java,**/*.kt,**/*.rs,**/*.ts,**/*.mjs,**/*.cjs,**/*.cs,**/*.swift,**/*.ex,**/*.exs,**/*.scala,**/*.md,**/*.mdx,**/*.sql,**/*.json,**/*.yaml,**/*.yml,**/*.toml"
	defaultAsk   = "**/*.go,**/*.py,**/*.rb,**/*.php,**/*.java,**/*.kt,**/*.rs,**/*.ts,**/*.mjs,**/*.cjs,**/*.cs,**/*.swift,**/*.ex,**/*.exs,**/*.scala,**/*.md,**/*.mdx,**/*.sql,**/*.json,**/*.yaml,**/*.yml,**/*.toml"
)

// asideSettings is .fitting-room/aside.json. Review and Check are the QA after each change: a second Claude that
// judges it against the request (and the mock-up it names), and a command of your own, such as your tests.
type asideSettings struct {
	Allow  *[]string `json:"allow"`
	Ask    *[]string `json:"ask"`
	Review *bool     `json:"review"` // default true: one more, read-only, Claude call per run
	Check  string    `json:"check"`
	Skills []string  `json:"skills"` // how edits are made: built-in "minimal", "frontend", or .md files; empty means those two
}

func readAsideSettings(project string) asideSettings {
	var f asideSettings
	if b, err := os.ReadFile(filepath.Join(datadir.Path(project), "aside.json")); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	return f
}

// asideFiles picks the allow and ask lists: the flag, else the project's aside.json, else the built-in list.
func asideFiles(project, allow, ask string) (string, string) {
	f := readAsideSettings(project)
	pick := func(flag string, file *[]string, def string) string {
		switch {
		case flag != "":
			return flag
		case file != nil:
			return strings.Join(*file, ",")
		}
		return def
	}
	return pick(allow, f.Allow, defaultAllow), pick(ask, f.Ask, defaultAsk)
}

func serve(project string, port int, open bool, allow, ask string) error {
	abs, err := filepath.Abs(project)
	if err != nil {
		return err
	}
	exe, _ := os.Executable()
	s := server.New(abs, version)
	l, err := s.Listen(port)
	if err != nil {
		return err
	}
	// The side panel: ask, queue, review and approve edits. The board works without it, so a failure here is only said.
	var panel *asidequeue.Manager
	allow, ask = asideFiles(abs, allow, ask)
	qa := readAsideSettings(abs)
	globs := splitList(allow)
	panel, err = asidequeue.New(asidequeue.Config{Root: abs, Dir: filepath.Join(datadir.Path(abs), "aside"), Allow: globs, Ask: splitList(ask), Review: qa.Review == nil || *qa.Review, Check: qa.Check, Skills: qa.Skills,
		GuardCommand: "'" + strings.ReplaceAll(exe, "'", `'\''`) + "' guard"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "side panel not started:", err)
		panel = nil
	} else {
		as := asideserver.New(panel, abs, globs)
		as.FrameAncestors = strings.TrimSuffix(s.URL(), "/")
		as.Context = s.AsideContext
		if al, err := as.Listen(8777); err != nil {
			fmt.Fprintln(os.Stderr, "side panel not started:", err)
			panel = nil
		} else {
			go func() { _ = http.Serve(al, as.Handler()) }()
			s.AsideURL, s.AsideQueue = as.URL(), panel
			fmt.Printf("Side panel: %s\n", as.URL())
		}
	}
	fmt.Printf("Fitting Room board: %s\n", s.URL())
	if err := daemon.Write(abs, daemon.Info{PID: os.Getpid(), URL: s.URL(), Project: abs, Build: daemon.BuildID(exe)}); err != nil {
		return err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		daemon.Remove(abs, os.Getpid())
		if panel != nil {
			panel.Shutdown() // a running edit is stopped and undone before we leave
		}
		os.Exit(0)
	}()
	if open {
		openBrowser(s.URL())
	}
	return s.Serve(l)
}

func openBrowser(url string) {
	name := map[string]string{"darwin": "open", "linux": "xdg-open"}[runtime.GOOS]
	if name != "" {
		_ = exec.Command(name, url).Start()
	}
}

// runClaim is how Claude records its reading. Flags only, because JSON on a command line is
// rejected by Claude Code's command checks.
func runClaim(args []string) {
	if len(args) == 0 || (args[0] != "add" && args[0] != "list" && args[0] != "rm") {
		fatal(fmt.Errorf("usage: claim add|list|rm [flags]"))
	}
	sub := args[0]
	fs := flag.NewFlagSet("claim "+sub, flag.ExitOnError)
	project := fs.String("project", ".", "project directory")
	id := fs.String("id", "", "update this claim instead of adding one")
	kind := fs.String("kind", "", "users, design, fix or redesign")
	text := fs.String("text", "", "the point")
	evidence := fs.String("evidence", "", "what it comes from")
	confidence := fs.String("confidence", "", "high, medium or low")
	question := fs.String("question", "", "ask the user")
	status := fs.String("status", "", "unreviewed, kept, edited, wrong, unsure, struck, open or fixed")
	check := fs.String("check", "", "for a fix: screen:NAME:DEVICE or audit:METRIC:DEVICE, so recheck can test it")
	change := fs.String("change", "", "for a fix or redesign: what would be done about it, shown to the user to accept or reword")
	files := fs.String("files", "", "for a fix or redesign: the project files it may change, comma-separated (globs allowed); Aside tells Claude, and the review flags any other file it changes")
	_ = fs.Parse(args[1:])
	abs, err := filepath.Abs(*project)
	if err != nil {
		fatal(err)
	}
	cs, err := claims.Open(abs)
	if err != nil {
		fatal(err)
	}
	switch sub {
	case "list":
		list := cs.List()
		for _, c := range list {
			fmt.Printf("%s  [%s] %s, %s confidence\n  %s\n", c.ID, c.Kind, c.Status, c.Confidence, orNone(c.Text))
			if c.Evidence != "" {
				fmt.Printf("  evidence: %s\n", c.Evidence)
			}
			if c.Check != "" {
				fmt.Printf("  check: %s\n", c.Check)
			}
			if c.Question != "" {
				fmt.Printf("  question: %s\n", c.Question)
			}
			if c.Answer != "" {
				fmt.Printf("  user's answer: %s\n", c.Answer)
			}
			if c.Original != "" {
				fmt.Printf("  claude's original wording: %s\n", c.Original)
			}
		}
		confirmed := 0
		for _, c := range list {
			if c.Confirmed() {
				confirmed++
			}
		}
		fmt.Printf("%d claims, %d confirmed by the user\n", len(list), confirmed)
	case "rm":
		if fs.NArg() != 1 {
			fatal(fmt.Errorf("usage: claim rm ID"))
		}
		if err := cs.Remove(fs.Arg(0)); err != nil {
			fatal(err)
		}
	case "add":
		given := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
		opt := func(name, v string) *string {
			if given[name] {
				return &v
			}
			return nil
		}
		if *id != "" {
			c, err := cs.Update(*id, claims.Patch{Text: opt("text", *text), Evidence: opt("evidence", *evidence),
				Confidence: opt("confidence", *confidence), Question: opt("question", *question), Status: opt("status", *status), Check: opt("check", *check), Files: opt("files", *files), Change: opt("change", *change)})
			if err != nil {
				fatal(err)
			}
			fmt.Println(c.ID)
			return
		}
		c, err := cs.Add(claims.Claim{Kind: *kind, Text: *text, Evidence: *evidence, Confidence: *confidence, Question: *question, Status: *status, Check: *check, Files: *files, Change: *change})
		if err != nil {
			fatal(err)
		}
		fmt.Println(c.ID)
	}
}

func orNone(s string) string {
	if s == "" {
		return "(no text yet, only a question)"
	}
	return s
}

// allowSet turns "a,b" into a set of check names.
func allowSet(list string) map[string]bool {
	out := map[string]bool{}
	for _, n := range strings.Split(list, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out[n] = true
		}
	}
	return out
}

// splitList splits a comma-separated flag, leaving out blanks.
func splitList(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
