// Command fitting-room runs the local Fitting Room board.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/gnxos/fittingroom/internal/daemon"
	"github.com/gnxos/fittingroom/internal/doctor"
	"github.com/gnxos/fittingroom/internal/server"
)

const version = "0.0.1"

const usage = `fitting-room ` + version + `

  start   [--project DIR] [--port 8890]            show the board, starting it in the background if needed
  stop    [--project DIR]                          stop this project's board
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
		in, started, err := daemon.Start(abs, exe, *port)
		if err != nil {
			fatal(err)
		}
		state := "already running"
		if started {
			state = "started"
		}
		fmt.Printf("Fitting Room board: %s (%s)\n", in.URL, state)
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
	s := server.New(abs, version)
	l, err := s.Listen(port)
	if err != nil {
		return err
	}
	fmt.Printf("Fitting Room board: %s\n", s.URL())
	if err := daemon.Write(abs, daemon.Info{PID: os.Getpid(), URL: s.URL(), Project: abs}); err != nil {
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
