package windowstate

import (
	"strings"

	"leaguepingo/internal/processstats"
)

type processNode struct {
	parent uint32
	name   string
}

// Fixed-size native callback state contains no Go maps or strings passed to
// Windows. Multiple windows of one Ux may compete by area; two Ux PIDs may not.
type scan struct {
	handle    uintptr
	area      int64
	members   [64]uint32
	count     int
	pid       uint32
	ambiguous bool
}

func (s *scan) acceptsPID(pid uint32) bool {
	for i := 0; i < s.count; i++ {
		if pid == s.members[i] {
			if s.pid != 0 && s.pid != pid {
				s.ambiguous = true
			}
			s.pid = pid
			return true
		}
	}
	return false
}

// Process ancestry is accepted only with ordered creation identities. A reused
// intermediate PID, a missing node, an unreadable process or a cycle is unknown.
func processMembers(executable string, pid uint32, created uint64, nodes map[uint32]processNode, read func(uint32) (processstats.Identity, error)) map[uint32]uint64 {
	out := map[uint32]uint64{}
	if pid == 0 || created == 0 {
		return out
	}
	cache := map[uint32]processstats.Identity{}
	exhausted := false
	lookup := func(id uint32) processstats.Identity {
		if i, ok := cache[id]; ok {
			return i
		}
		if len(cache) >= 128 {
			exhausted = true
			return processstats.Identity{}
		}
		i, err := read(id)
		if err != nil || !strings.EqualFold(i.Name, nodes[id].name) {
			i = processstats.Identity{}
		}
		cache[id] = i
		return i
	}
	root := lookup(pid)
	if root.Created != created || !strings.EqualFold(root.Name, "LeagueClient.exe") && !strings.EqualFold(root.Name, "LeagueClientUx.exe") {
		return out
	}
	searchPID, searchCreated := pid, created
	if strings.EqualFold(executable, "League of Legends.exe") && strings.EqualFold(root.Name, "LeagueClientUx.exe") {
		if parentID := nodes[pid].parent; parentID != 0 {
			if parent := lookup(parentID); parent.Created != 0 && parent.Created <= created && strings.EqualFold(parent.Name, "LeagueClient.exe") {
				searchPID, searchCreated = parentID, parent.Created
			}
		}
	}
	for id, node := range nodes {
		if !strings.EqualFold(node.name, executable) {
			continue
		}
		if born := ownedClient(id, searchPID, searchCreated, nodes, lookup); born != 0 {
			out[id] = born
			if len(out) > 64 {
				return map[uint32]uint64{}
			}
		}
	}
	if exhausted {
		return map[uint32]uint64{}
	}
	return out
}

func ownedClient(id, root uint32, rootCreated uint64, nodes map[uint32]processNode, lookup func(uint32) processstats.Identity) uint64 {
	first, previous := uint64(0), ^uint64(0)
	seen := map[uint32]bool{}
	for step := 0; step < 32; step++ {
		if id == 0 || seen[id] {
			return 0
		}
		seen[id] = true
		i := lookup(id)
		if i.Created == 0 || i.Created > previous {
			return 0
		}
		if first == 0 {
			first = i.Created
		}
		if id == root {
			if i.Created == rootCreated {
				return first
			}
			return 0
		}
		previous, id = i.Created, nodes[id].parent
	}
	return 0
}
