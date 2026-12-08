package windowstate

import (
	"errors"
	"testing"

	"leaguepingo/internal/processstats"
)

func TestClientMembersExcludeOtherLCUAndReusedParents(t *testing.T) {
	nodes := map[uint32]processNode{10: {0, "LeagueClient.exe"}, 20: {10, "LeagueClientUx.exe"}, 11: {0, "LeagueClient.exe"}, 21: {11, "LeagueClientUx.exe"}, 30: {12, "LeagueClientUx.exe"}, 12: {10, "helper.exe"}}
	births := map[uint32]uint64{10: 100, 20: 200, 11: 101, 21: 201, 12: 150, 30: 250}
	read := func(id uint32) (processstats.Identity, error) {
		return processstats.Identity{Created: births[id], Name: nodes[id].name}, nil
	}
	got := processMembers("LeagueClientUx.exe", 10, 100, nodes, read)
	if len(got) != 2 || got[20] != 200 || got[30] != 250 || got[21] != 0 {
		t.Fatal("cross-client process selection")
	}
	births[12] = 300
	got = processMembers("LeagueClientUx.exe", 10, 100, nodes, read)
	if len(got) != 1 || got[20] != 200 {
		t.Fatal("accepted reused intermediate parent")
	}
	if got := processMembers("LeagueClientUx.exe", 10, 99, nodes, read); len(got) != 0 {
		t.Fatal("accepted replaced LCU root")
	}
	if got := processMembers("LeagueClientUx.exe", 20, 200, nodes, read); len(got) != 1 || got[20] != 200 {
		t.Fatal("direct Ux root rejected")
	}
}

func TestClientMembersFailClosedOnMetadataGapsAndCycles(t *testing.T) {
	nodes := map[uint32]processNode{1: {0, "LeagueClient.exe"}, 2: {3, "LeagueClientUx.exe"}, 3: {2, "helper.exe"}}
	read := func(id uint32) (processstats.Identity, error) {
		return processstats.Identity{Created: 100, Name: nodes[id].name}, nil
	}
	if got := processMembers("LeagueClientUx.exe", 1, 100, nodes, read); len(got) != 0 {
		t.Fatal("cycle selected")
	}
	nodes[2] = processNode{99, "LeagueClientUx.exe"}
	if got := processMembers("LeagueClientUx.exe", 1, 100, nodes, read); len(got) != 0 {
		t.Fatal("missing ancestor selected")
	}
	nodes[2] = processNode{1, "LeagueClientUx.exe"}
	for _, failure := range []func(uint32) (processstats.Identity, error){
		func(uint32) (processstats.Identity, error) { return processstats.Identity{}, errors.New("denied") },
		func(uint32) (processstats.Identity, error) {
			return processstats.Identity{Created: 100, Name: "unrelated.exe"}, nil
		},
	} {
		if got := processMembers("LeagueClientUx.exe", 1, 100, nodes, failure); len(got) != 0 {
			t.Fatal("unverified name selected")
		}
	}
}

func TestClientMembersBoundQueriesAndRejectAmbiguousOverflow(t *testing.T) {
	nodes := map[uint32]processNode{1: {0, "LeagueClient.exe"}}
	for id := uint32(2); id < 150; id++ {
		nodes[id] = processNode{1, "LeagueClientUx.exe"}
	}
	calls := 0
	got := processMembers("LeagueClientUx.exe", 1, 100, nodes, func(id uint32) (processstats.Identity, error) {
		calls++
		return processstats.Identity{Created: 100, Name: nodes[id].name}, nil
	})
	if calls > 128 || len(got) != 0 {
		t.Fatal("unbounded or partial client set")
	}
}

func TestNativeSelectionIgnoresForeignPIDAndRejectsTwoClientOwners(t *testing.T) {
	s := scan{members: [64]uint32{20, 30}, count: 2}
	if s.acceptsPID(999) || s.pid != 0 || s.ambiguous {
		t.Fatal("foreign window entered selection")
	}
	if !s.acceptsPID(20) || s.ambiguous {
		t.Fatal("first same-owner window rejected")
	}
	if !s.acceptsPID(20) || s.ambiguous {
		t.Fatal("same-owner windows became ambiguous")
	}
	if !s.acceptsPID(30) || !s.ambiguous {
		t.Fatal("different Ux owners selected by window size")
	}
}

func TestGameProcessesBelongToTheSelectedLCUBranch(t *testing.T) {
	nodes := map[uint32]processNode{10: {0, "LeagueClient.exe"}, 20: {10, "LeagueClientUx.exe"}, 30: {20, "League of Legends.exe"}, 11: {0, "LeagueClient.exe"}, 31: {11, "League of Legends.exe"}}
	read := func(id uint32) (processstats.Identity, error) {
		return processstats.Identity{Created: uint64(id + 100), Name: nodes[id].name}, nil
	}
	got := processMembers("League of Legends.exe", 10, 110, nodes, read)
	if len(got) != 1 || got[30] != 130 || got[31] != 0 {
		t.Fatal("foreign LCU game selected")
	}
	// CN WeGame topology: LeagueClientUx.exe and League of Legends.exe are siblings under LeagueClient.exe.
	siblingNodes := map[uint32]processNode{10: {0, "LeagueClient.exe"}, 20: {10, "LeagueClientUx.exe"}, 30: {10, "League of Legends.exe"}, 11: {0, "LeagueClient.exe"}, 31: {11, "League of Legends.exe"}}
	births := map[uint32]uint64{10: 100, 20: 200, 30: 300, 11: 101, 31: 301}
	siblingRead := func(id uint32) (processstats.Identity, error) {
		return processstats.Identity{Created: births[id], Name: siblingNodes[id].name}, nil
	}
	got = processMembers("League of Legends.exe", 20, 200, siblingNodes, siblingRead)
	if len(got) != 1 || got[30] != 300 || got[31] != 0 {
		t.Fatal("Ux sibling game under verified LeagueClient parent rejected")
	}
	births[10] = 250
	if got := processMembers("League of Legends.exe", 20, 200, siblingNodes, siblingRead); len(got) != 0 {
		t.Fatal("reused LeagueClient parent accepted for Ux sibling game")
	}
}
