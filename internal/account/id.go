package account

import (
	"crypto/rand"
	"encoding/hex"
)

// NewID returns a random 16-byte hex ID. Exported so other packages
// (cmd/seed) can generate IDs consistently.
// Swap for ULID later if ordering matters.
func NewID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func newID() string { return NewID() }
