package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ptree", flag.ContinueOnError)
	fs.SetOutput(stderr)
	_ = fs.Parse(args)
	fmt.Fprintln(stdout, "ptree")
	return 0
}
