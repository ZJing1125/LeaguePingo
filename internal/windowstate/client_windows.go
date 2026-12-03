//go:build windows

package windowstate

import (
	"errors"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"leaguepingo/internal/processstats"
)

func processNodes() (map[uint32]processNode, error) {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(h)
	nodes := map[uint32]processNode{}
	p := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(h, &p); err == nil; err = windows.Process32Next(h, &p) {
		if len(nodes) >= 8192 {
			return nil, errors.New("process snapshot limit")
		}
		nodes[p.ProcessID] = processNode{p.ParentProcessID, windows.UTF16ToString(p.ExeFile[:])}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return nodes, nil
}

func findClient(pid uint32, created uint64) (uintptr, uint64) {
	if pid == 0 || created == 0 {
		return 0, 0
	}
	nodes, err := processNodes()
	if err != nil {
		return 0, 0
	}
	members := clientMembers(pid, created, nodes, processstats.ReadIdentity)
	if len(members) == 0 {
		return 0, 0
	}
	s := scan{}
	for id := range members {
		s.members[s.count] = id
		s.count++
	}
	var pin runtime.Pinner
	pin.Pin(&s)
	defer pin.Unpin()
	user.NewProc("EnumWindows").Call(enumerate, uintptr(unsafe.Pointer(&s)))
	if s.handle == 0 || s.ambiguous {
		return 0, 0
	}
	key := windowKey(s.handle)
	current, err := processstats.ReadIdentity(key.pid)
	if err != nil || current.Created != members[key.pid] || !strings.EqualFold(current.Name, nodes[key.pid].name) {
		return 0, 0
	}
	root, err := processstats.ReadIdentity(pid)
	if err != nil || root.Created != created {
		return 0, 0
	}
	return s.handle, current.Created
}

func (s *scan) accepts(handle uintptr) bool {
	if s.game {
		return Matches(handle, "League of Legends.exe")
	}
	return s.acceptsPID(windowKey(handle).pid)
}
