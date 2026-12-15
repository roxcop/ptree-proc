package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Process struct {
	PID  int
	PPID int
	Name string
}

type Node struct {
	PID      int     `json:"pid"`
	PPID     int     `json:"ppid"`
	Name     string  `json:"name"`
	Children []*Node `json:"children,omitempty"`
}

func readProcesses(root string) ([]Process, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var procs []Process
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		proc, err := readProcess(root, pid)
		if err != nil {
			continue
		}
		procs = append(procs, proc)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func readProcess(root string, pid int) (Process, error) {
	data, err := os.ReadFile(filepath.Join(root, strconv.Itoa(pid), "status"))
	if err != nil {
		return Process{}, err
	}
	proc := Process{PID: pid}
	var gotName, gotPPID bool
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "Name:"):
			proc.Name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			gotName = true
		case strings.HasPrefix(line, "PPid:"):
			value := strings.TrimSpace(strings.TrimPrefix(line, "PPid:"))
			ppid, err := strconv.Atoi(value)
			if err != nil {
				return Process{}, fmt.Errorf("pid %d: bad PPid %q", pid, value)
			}
			proc.PPID = ppid
			gotPPID = true
		}
	}
	if !gotName || !gotPPID {
		return Process{}, fmt.Errorf("pid %d: incomplete status", pid)
	}
	return proc, nil
}

func selectRoots(procs []Process, name string, pid int) []Process {
	filter := strings.ToLower(strings.TrimSpace(name))
	var roots []Process
	for _, proc := range procs {
		if pid > 0 && proc.PID != pid {
			continue
		}
		if filter != "" && !strings.Contains(strings.ToLower(proc.Name), filter) {
			continue
		}
		roots = append(roots, proc)
	}
	return roots
}

func buildForest(procs []Process, roots []Process, depth int) []*Node {
	byParent := make(map[int][]Process)
	for _, proc := range procs {
		byParent[proc.PPID] = append(byParent[proc.PPID], proc)
	}
	for ppid := range byParent {
		sort.Slice(byParent[ppid], func(i, j int) bool { return byParent[ppid][i].PID < byParent[ppid][j].PID })
	}
	seen := make(map[int]bool)
	var forest []*Node
	for _, root := range roots {
		if seen[root.PID] {
			continue
		}
		forest = append(forest, buildNode(root, byParent, depth, seen))
	}
	return forest
}

func buildNode(proc Process, byParent map[int][]Process, depth int, seen map[int]bool) *Node {
	seen[proc.PID] = true
	node := &Node{PID: proc.PID, PPID: proc.PPID, Name: proc.Name}
	if depth == 0 {
		return node
	}
	for _, child := range byParent[proc.PID] {
		if seen[child.PID] {
			continue
		}
		node.Children = append(node.Children, buildNode(child, byParent, depth-1, seen))
	}
	return node
}

func renderText(w io.Writer, roots []*Node) {
	for _, root := range roots {
		fmt.Fprintf(w, "%d %s\n", root.PID, root.Name)
		renderChildren(w, root.Children, "")
	}
}

func renderChildren(w io.Writer, children []*Node, prefix string) {
	for i, child := range children {
		last := i == len(children)-1
		branch := "├─ "
		next := "│  "
		if last {
			branch = "└─ "
			next = "   "
		}
		fmt.Fprintf(w, "%s%s%d %s\n", prefix, branch, child.PID, child.Name)
		renderChildren(w, child.Children, prefix+next)
	}
}
