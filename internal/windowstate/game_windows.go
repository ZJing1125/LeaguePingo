//go:build windows

package windowstate

import (
	"os"
	"strings"

	"leaguepingo/internal/processstats"
)

func foregroundRoot() uintptr {
	h, _, _ := user.NewProc("GetForegroundWindow").Call()
	root, _, _ := user.NewProc("GetAncestor").Call(h, 2)
	return root
}

func nativeGameOps() gameOps {
	parent := uint32(os.Getppid())
	host, _ := processstats.ReadIdentity(parent)
	return gameOps{
		foreground: foregroundRoot,
		hint: func() processKey {
			h := foregroundRoot()
			key := windowKey(h)
			i, err := processstats.ReadIdentity(key.pid)
			if err != nil || !strings.EqualFold(i.Name, "League of Legends.exe") {
				return processKey{}
			}
			key.created = i.Created
			return key
		},
		resolve: func(pid uint32, created uint64) gameTarget {
			h, born := findOwnedWindow(pid, created, "League of Legends.exe")
			if h == 0 {
				return gameTarget{}
			}
			key := windowKey(h)
			key.created = born
			return gameTarget{key, pid, created}
		},
		valid: validGameTarget,
		own: func(h uintptr) bool {
			if h == 0 || parent <= 1 || host.Created == 0 || windowKey(h).pid != parent {
				return false
			}
			i, err := processstats.ReadIdentity(parent)
			return err == nil && i.Created == host.Created
		},
		focus: func(h uintptr) bool { ok, _, _ := user.NewProc("SetForegroundWindow").Call(h); return ok != 0 },
	}
}

func validGameTarget(t gameTarget) bool {
	if t.window == 0 || t.pid == 0 || t.created == 0 || windowKey(t.window).pid != t.pid {
		return false
	}
	visible, _, _ := user.NewProc("IsWindowVisible").Call(t.window)
	iconic, _, _ := user.NewProc("IsIconic").Call(t.window)
	if visible == 0 || iconic != 0 {
		return false
	}
	i, err := processstats.ReadIdentity(t.pid)
	if err != nil || i.Created != t.created || !strings.EqualFold(i.Name, "League of Legends.exe") {
		return false
	}
	root, err := processstats.ReadIdentity(t.rootPID)
	return err == nil && root.Created == t.rootCreated && (strings.EqualFold(root.Name, "LeagueClient.exe") || strings.EqualFold(root.Name, "LeagueClientUx.exe"))
}
