package main

import (
	"fmt"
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
