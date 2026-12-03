package processstats

// Identity is OS metadata only. Callers must not put it in renderer DTOs,
// diagnostics or logs. Name is the executable basename, never a full path.
type Identity struct {
	Created uint64
	Name    string
}
