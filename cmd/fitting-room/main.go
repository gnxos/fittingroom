// Command fitting-room runs the local Fitting Room board.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/gnxos/fittingroom/internal/doctor"
	"github.com/gnxos/fittingroom/internal/server"
)

const version = "0.0.1"

const usage = `fitting-room ` + version + `

  serve   [--project DIR] [--port 8890] [--open]   start the board on 127.0.0.1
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
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		project := fs.String("project", ".", "project directory")
		port := fs.Int("port", 8890, "first port to try")
		open := fs.Bool("open", false, "open the board in the browser")
		_ = fs.Parse(os.Args[2:])
		if err := serve(*project, *port, *open); err != nil {
			fmt.Fprintln(os.Stderr, "fitting-room:", err)
			os.Exit(1)
		}
	default:
		fmt.Println(usage)
		os.Exit(2)
	}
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
