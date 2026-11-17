package hash

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Hash struct{}

func New() *Hash {
	return new(Hash)
}

// Hash hashes the password using Argon2.
func (h *Hash) Hash(pass string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	ah := argon2.Key([]byte(pass), salt, 1, 2*1024*1024, 4, 32)
	// Encode both parts; separator can stay as ':'.
	return fmt.Sprintf("%x:%x", ah, salt)
}

// Check confirms if a hash is same as the passed argument when hashed.
func (h *Hash) Check(pass, hash string) bool {
	parts := strings.Split(hash, ":")
	if len(parts) != 2 {
		return false
	}
	hashHex, saltHex := parts[0], parts[1]
	saltBytes, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	// Re‑calculate the hash using the original password and decoded salt.
	r := argon2.Key([]byte(pass), saltBytes, 1, 2*1024*1024, 4, 32)
	// Compare the hex‑encoded hash.
	return hex.EncodeToString(r) == hashHex
}
