package windowstate

import (
	"sync"
	"time"
)

type Elevation string

const (
	ElevationUnknown  Elevation = "unknown"
	ElevationStandard Elevation = "standard"
	ElevationElevated Elevation = "elevated"
	accessRefresh               = 5 * time.Second
)

// ElevationMismatch is a read-only observation, not a guarantee that Windows
// blocked input. Unknown token access never becomes a standard/elevated claim.
type Access struct {
	Self              Elevation `json:"self"`
	Client            Elevation `json:"client"`
	Game              Elevation `json:"game"`
	ElevationMismatch bool      `json:"elevationMismatch"`
}

func UnknownAccess() Access {
	return Access{Self: ElevationUnknown, Client: ElevationUnknown, Game: ElevationUnknown}
}

type processKey struct {
	pid     uint32
	window  uintptr
	created uint64
}
type cachedAccess struct {
	key     processKey
	checked time.Time
	status  Elevation
}
type accessReader struct {
	mu      sync.Mutex
	now     func() time.Time
	query   func(uint32) Elevation
	entries [3]cachedAccess
}

func (r *accessReader) read(role int, key processKey) Elevation {
	if key.pid == 0 {
		return ElevationUnknown
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.now()
	entry := r.entries[role]
	age := now.Sub(entry.checked)
	if entry.key == key && !entry.checked.IsZero() && age >= 0 && age < accessRefresh {
		return entry.status
	}
	status := r.query(key.pid)
	if status != ElevationStandard && status != ElevationElevated {
		status = ElevationUnknown
	}
	r.entries[role] = cachedAccess{key: key, checked: now, status: status}
	return status
}

func (r *accessReader) snapshot(self, client, game processKey) Access {
	a := Access{Self: r.read(0, self), Client: r.read(1, client), Game: r.read(2, game)}
	a.ElevationMismatch = a.Self == ElevationStandard && (a.Client == ElevationElevated || a.Game == ElevationElevated)
	return a
}
