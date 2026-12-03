package lcu

import (
	"strings"

	"leaguepingo/internal/processstats"
)

// Private immutable native metadata. It does not change the credentials or
// prevent an otherwise valid HTTPS connection when OS metadata is unavailable.
type clientProcess struct {
	pid     uint32
	created uint64
}

func pinClientProcess(pid uint32, read func(uint32) (processstats.Identity, error)) clientProcess {
	if pid == 0 {
		return clientProcess{}
	}
	i, err := read(pid)
	if err != nil || i.Created == 0 || !strings.EqualFold(i.Name, "LeagueClient.exe") && !strings.EqualFold(i.Name, "LeagueClientUx.exe") {
		return clientProcess{}
	}
	return clientProcess{pid, i.Created}
}

// NativeProcess is backend-only; zero means unverified, never find-by-name.
func (c *Client) NativeProcess() (uint32, uint64) { return c.process.pid, c.process.created }
