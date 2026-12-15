package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

type options struct {
	name  string
	depth int
	pid   int
	json  bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, "/proc"))
}

func run(args []string, stdout, stderr io.Writer, procRoot string) int {
	fs := flag.NewFlagSet("ptree", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opt options
	fs.StringVar(&opt.name, "name", "", "case-insensitive substring match on process name")
	fs.IntVar(&opt.depth, "depth", 3, "maximum levels below each root")
	fs.IntVar(&opt.pid, "pid", 0, "root pid (0 picks every matching process)")
	fs.BoolVar(&opt.json, "json", false, "write JSON instead of a text tree")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if opt.depth < 0 {
		fmt.Fprintln(stderr, "depth must be zero or greater")
		return 2
	}
	if opt.pid < 0 {
		fmt.Fprintln(stderr, "pid must be zero or greater")
		return 2
	}
	procs, err := readProcesses(procRoot)
	if err != nil {
		fmt.Fprintf(stderr, "read proc: %v\n", err)
		return 1
	}
	roots := selectRoots(procs, opt.name, opt.pid)
	if len(roots) == 0 {
		fmt.Fprintln(stderr, "no matching processes")
		return 1
	}
	forest := buildForest(procs, roots, opt.depth)
	if opt.json {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(forest); err != nil {
			fmt.Fprintf(stderr, "encode json: %v\n", err)
			return 1
		}
		return 0
	}
	renderText(stdout, forest)
	return 0
}
