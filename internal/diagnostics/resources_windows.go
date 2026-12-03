//go:build windows

package diagnostics

import (
	"errors"
	"os"
	"runtime"
	"sort"

	"golang.org/x/sys/windows"

	"leaguepingo/internal/processstats"
)

func resourceSupported() bool { return true }
func logicalProcessors() int  { return runtime.NumCPU() }
func readResources() (resourceReading, error) {
	return readResourceTree(uint32(os.Getpid()), 0)
}

func hostResourceReader() func() (resourceReading, error) {
	parent := uint32(os.Getppid())
	created, err := processCreated(parent)
	return func() (resourceReading, error) {
		if err != nil || parent <= 1 || created == 0 {
			return resourceReading{}, errors.New("host resource identity unavailable")
		}
		return readResourceTree(parent, created)
	}
}

// Pin metadata only, not CPU or memory, before the sampler becomes active.
func processCreated(pid uint32) (uint64, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(h)
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &created, &exited, &kernel, &user); err != nil {
		return 0, err
	}
	return uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime), nil
}

func readResourceTree(root uint32, expected uint64) (resourceReading, error) {
	c, err := processstats.Read(root)
	if err != nil {
		return resourceReading{}, err
	}
	if expected != 0 && c.Created != expected {
		return resourceReading{}, errors.New("host resource identity changed")
	}
	r := resourceReading{root: processIdentity{root, c.Created}, processes: map[processIdentity]processCounter{}}
	r.processes[r.root] = processCounter{c.CPUSeconds, c.PrivateBytes, c.WorkingSetBytes}
	ids, err := processstats.Descendants(root)
	if err != nil {
		return resourceReading{}, err
	}
	ordered := make([]uint32, 0, len(ids))
	for id := range ids {
		if id != root {
			ordered = append(ordered, id)
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
	if len(ordered) >= resourceProcessLimit {
		r.partial = true
		ordered = ordered[:resourceProcessLimit-1]
	}
	for _, id := range ordered {
		p, e := processstats.Read(id)
		if e != nil || p.Created < c.Created {
			r.partial = true
			continue
		}
		r.processes[processIdentity{id, p.Created}] = processCounter{p.CPUSeconds, p.PrivateBytes, p.WorkingSetBytes}
	}
	if expected != 0 {
		created, err := processCreated(root)
		if err != nil || created != expected {
			return resourceReading{}, errors.New("host resource identity changed")
		}
	}
	return r, nil
}
