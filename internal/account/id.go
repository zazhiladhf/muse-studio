package account

import (
	"crypto/rand"
	"encoding/hex"
)

// newID returns a random 16-byte hex ID. Swap for ULID later if ordering matters.
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
