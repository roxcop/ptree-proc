package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func writeStatus(t *testing.T, root string, pid, ppid int, name string) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf("Name:\t%s\nPPid:\t%d\n", name, ppid)
	if err := os.WriteFile(filepath.Join(dir, "status"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadProcesses(t *testing.T) {
	root := t.TempDir()
	writeStatus(t, root, 10, 1, "node")
	writeStatus(t, root, 11, 10, "worker")
	procs, err := readProcesses(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(procs) != 2 {
		t.Fatalf("got %d processes", len(procs))
	}
	if procs[0].Name != "node" || procs[0].PPID != 1 {
		t.Fatalf("unexpected first process: %+v", procs[0])
	}
}

func TestSelectRootsCaseInsensitive(t *testing.T) {
	procs := []Process{
		{PID: 1, PPID: 0, Name: "Node"},
		{PID: 2, PPID: 1, Name: "worker"},
	}
	roots := selectRoots(procs, "node", 0)
	if len(roots) != 1 || roots[0].PID != 1 {
		t.Fatalf("unexpected roots: %+v", roots)
	}
}

func TestBuildForestDepth(t *testing.T) {
	procs := []Process{
		{PID: 1, PPID: 0, Name: "node"},
		{PID: 2, PPID: 1, Name: "node"},
		{PID: 3, PPID: 2, Name: "worker"},
		{PID: 4, PPID: 1, Name: "other"},
	}
	forest := buildForest(procs, []Process{procs[0]}, 2)
	if len(forest) != 1 {
		t.Fatalf("got %d roots", len(forest))
	}
	if len(forest[0].Children) != 2 {
		t.Fatalf("got %d children", len(forest[0].Children))
	}
	if len(forest[0].Children[0].Children) != 1 {
		t.Fatalf("got %d grandchildren", len(forest[0].Children[0].Children))
	}
}

func TestRenderText(t *testing.T) {
	roots := []*Node{{
		PID: 10, Name: "node",
		Children: []*Node{
			{PID: 11, Name: "node"},
			{PID: 12, Name: "worker"},
		},
	}}
	var out bytes.Buffer
	renderText(&out, roots)
	want := "10 node\n├─ 11 node\n└─ 12 worker\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestRunJSON(t *testing.T) {
	root := t.TempDir()
	writeStatus(t, root, 10, 1, "node")
	writeStatus(t, root, 11, 10, "node")
	writeStatus(t, root, 12, 10, "worker")
	var out, errOut bytes.Buffer
	code := run([]string{"--name", "node", "--depth", "1", "--json"}, &out, &errOut, root)
	if code != 0 {
		t.Fatalf("code %d stderr %q", code, errOut.String())
	}
	var forest []Node
	if err := json.Unmarshal(out.Bytes(), &forest); err != nil {
		t.Fatal(err)
	}
	if len(forest) != 1 || len(forest[0].Children) != 2 {
		t.Fatalf("unexpected forest: %+v", forest)
	}
}
