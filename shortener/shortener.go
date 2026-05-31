package main

import (
	"math/rand"
	"sync"
)

// charset holds all possible characters for a short code.
// In Java terms: a static final String used for random sampling.
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

const codeLength = 6

var (
	rng   = rand.New(rand.NewSource(rand.Int63()))
	rngMu sync.Mutex
)

// generateCode returns a random 6-character alphanumeric string.
// Example output: "aB3x9Z"
//
// A *rand.Rand is not safe for concurrent use, so we protect it with a Mutex.
// The global rand.Intn() IS goroutine-safe (since Go 1.20), but a local
// *rand.Rand is not — we'd need a mutex either way.
func generateCode() string {
	rngMu.Lock()
	defer rngMu.Unlock()

	code := make([]byte, codeLength)
	for i := range code {
		code[i] = charset[rng.Intn(len(charset))]
	}
	return string(code)
}
