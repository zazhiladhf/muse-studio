package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// BasicAuth protects every endpoint with username + bcrypt password.
//
// Kenapa bcrypt, bukan plain compare? Password di-hash di env, bukan
// plaintext. Hash bisa di-rotate tanpa ubah code.
//
// Kenapa sha256 untuk username? Constant-time compare mencegah timing
// attack yang bocorkan panjang username.
type BasicAuth struct {
	Username string
	Hash     string
}

// NewBasicAuth creates a middleware from env values.
func NewBasicAuth(user, hash string) *BasicAuth {
	return &BasicAuth{Username: user, Hash: hash}
}

// Wrap returns an http.Handler that requires auth.
func (b *BasicAuth) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Health check tidak butuh auth — Docker healthcheck + uptime monitor
		if r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}

		user, pass, ok := r.BasicAuth()
		if !ok {
			b.challenge(w)
			return
		}

		if !b.validUser(user) || !b.validPass(pass) {
			b.challenge(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (b *BasicAuth) validUser(user string) bool {
	if b.Username == "" {
		return true
	}
	// Constant-time compare
	hu := sha256.Sum256([]byte(user))
	hn := sha256.Sum256([]byte(b.Username))
	return subtle.ConstantTimeCompare(hu[:], hn[:]) == 1
}

func (b *BasicAuth) validPass(pass string) bool {
	if b.Hash == "" {
		return true
	}
	return bcrypt.CompareHashAndPassword([]byte(b.Hash), []byte(pass)) == nil
}

func (b *BasicAuth) challenge(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="Muse Studio", charset="UTF-8"`)
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte("Unauthorized\n"))
}

// stripTrailingSlash normalizes paths so /accounts/ dan /accounts
// diperlakukan sama oleh basic auth check.
func stripTrailingSlash(p string) string {
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		return strings.TrimSuffix(p, "/")
	}
	return p
}
