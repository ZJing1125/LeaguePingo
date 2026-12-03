package engine

import "leaguepingo/internal/source"

// ClientProcess is backend-only and scoped to the snapshot the caller holds.
// No probing occurs under the engine lock, and no process data enters Snapshot.
func (e *Engine) ClientProcess(connection uint64) (uint32, uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.snapshot.Connected || e.client == nil || connection == 0 || e.clientVersion != connection || e.snapshot.ConnectionID != connection {
		return 0, 0
	}
	if local, ok := e.client.(source.ClientProcessSource); ok {
		return local.NativeProcess()
	}
	return 0, 0
}
