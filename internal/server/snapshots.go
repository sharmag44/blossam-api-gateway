package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// SnapshotEntry records a previously applied configuration snapshot for rollback.
type SnapshotEntry struct {
	ID        string    `json:"id"`
	Revision  uint64    `json:"revision"`
	Digest    string    `json:"digest"`
	AppliedAt time.Time `json:"applied_at"`
	Services  int       `json:"services"`
	Routes    int       `json:"routes"`
	rawYAML   []byte
}

type snapshotHistory struct {
	mu       sync.Mutex
	revision uint64
	entries  []SnapshotEntry
	maxKeep  int
}

func newSnapshotHistory(maxKeep int) *snapshotHistory {
	if maxKeep <= 0 {
		maxKeep = 20
	}
	return &snapshotHistory{maxKeep: maxKeep}
}

func (h *snapshotHistory) record(raw []byte, services, routes int) SnapshotEntry {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.revision++
	sum := sha256.Sum256(raw)
	entry := SnapshotEntry{
		ID:        fmt.Sprintf("snap-%d", time.Now().UnixNano()),
		Revision:  h.revision,
		Digest:    hex.EncodeToString(sum[:]),
		AppliedAt: time.Now().UTC(),
		Services:  services,
		Routes:    routes,
		rawYAML:   append([]byte(nil), raw...),
	}
	h.entries = append(h.entries, entry)
	if len(h.entries) > h.maxKeep {
		h.entries = h.entries[len(h.entries)-h.maxKeep:]
	}
	return entry
}

func (h *snapshotHistory) list() []SnapshotEntry {
	h.mu.Lock()
	defer h.mu.Unlock()

	out := make([]SnapshotEntry, len(h.entries))
	copy(out, h.entries)
	return out
}

func (h *snapshotHistory) find(id string) ([]byte, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if id == "" {
		if len(h.entries) < 2 {
			return nil, false
		}
		return h.entries[len(h.entries)-2].rawYAML, true
	}
	for _, e := range h.entries {
		if e.ID == id {
			return e.rawYAML, true
		}
	}
	return nil, false
}
