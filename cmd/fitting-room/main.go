// Command fitting-room runs the local Fitting Room board.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/gnxos/fittingroom/internal/capture"
	"github.com/gnxos/fittingroom/internal/daemon"
	"github.com/gnxos/fittingroom/internal/datadir"
	"github.com/gnxos/fittingroom/internal/detect"
	"github.com/gnxos/fittingroom/internal/doctor"
	"github.com/gnxos/fittingroom/internal/server"
)

const version = "0.0.1"

const usage = `fitting-room ` + version + `

  start   [--project DIR] [--port 8890]            show the board, starting it in the background if needed
  stop    [--project DIR]                          stop this project's board
  detect  [--project DIR]                          find the web app running from this project
  capture [--project DIR] [--base URL] [/path ...] screenshot the running app (desktop, phone, light, dark);
                                                   finds the app and its pages itself when not given.
                                                   Stops (exit 3) if pages show personal data unless --allow-user-data.
                                                   --flow FILE adds screens reached by clicking (see the capture-app command).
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
			fmt.Println("No running web app found for this project.")
			os.Exit(1)
		}
		for _, a := range apps {
			fmt.Printf("%s  (%s, pid %d)\n", a.URL, a.Command, a.PID)
		}
	case "capture":
		fs := flag.NewFlagSet("capture", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		base := fs.String("base", "", "address of the running app; found automatically when omitted")
		remote := fs.Bool("allow-remote", false, "allow an address outside this machine and network (a deployed site you own)")
		userData := fs.Bool("allow-user-data", false, "capture even if pages look like they show personal data")
		flowFile := fs.String("flow", "", "JSON file listing screens reached by clicking (tabs, menus, panels)")
		_ = fs.Parse(os.Args[2:])
		abs, err := filepath.Abs(*project)
		if err != nil {
			fatal(err)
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
				fatal(fmt.Errorf("no running web app found for this project; start it, or pass --base with its address"))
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
		if *flowFile != "" {
			if screens, err = capture.LoadFlow(*flowFile); err != nil {
				fatal(err)
			}
		}
		res, err := capture.Run(context.Background(), capture.Options{BaseURL: *base, Paths: fs.Args(), Out: out, AllowRemote: *remote, AllowUserData: *userData, Flow: screens})
		var ude *capture.UserDataError
		if errors.As(err, &ude) {
			fmt.Fprintln(os.Stderr, "fitting-room: "+ude.Error())
			os.Exit(3)
		}
		if err != nil {
			fatal(err)
		}
		fmt.Printf("Captured %d screenshots of %d page(s): %s\n", res.Screens, len(res.Pages), strings.Join(res.Pages, " "))
		for _, f := range res.Flow {
			if f.OK {
				fmt.Printf("  screen captured (%s): %s\n", f.Device, f.Name)
			} else {
				fmt.Printf("  screen SKIPPED (%s): %s: %s\n", f.Device, f.Name, f.Reason)
			}
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		port := fs.Int("port", 8890, "first port to try")
		open := fs.Bool("open", false, "open the board in the browser")
		_ = fs.Parse(os.Args[2:])
		if err := serve(*project, *port, *open); err != nil {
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

func serve(project string, port int, open bool) error {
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
	fmt.Printf("Fitting Room board: %s\n", s.URL())
	if err := daemon.Write(abs, daemon.Info{PID: os.Getpid(), URL: s.URL(), Project: abs, Build: daemon.BuildID(exe)}); err != nil {
		return err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		daemon.Remove(abs, os.Getpid())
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
