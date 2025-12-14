package rand

import (
	"crypto/rand"
	"errors"
	"io"
)

// SecureRandom provides cryptographically secure random number generation
type SecureRandom struct {
	reader io.Reader
}

// NewSecureRandom creates a new SecureRandom instance
func NewSecureRandom() *SecureRandom {
	return &SecureRandom{
		reader: rand.Reader,
	}
}

// GenerateBytes generates n random bytes
func (sr *SecureRandom) GenerateBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(sr.reader, b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// GenerateNonce generates a random nonce of specified length
func (sr *SecureRandom) GenerateNonce(length int) ([]byte, error) {
	return sr.GenerateBytes(length)
}

// GenerateChallenge generates a random challenge for challenge-response protocols
func (sr *SecureRandom) GenerateChallenge() ([]byte, error) {
	// 32 bytes = 256 bits of entropy
	return sr.GenerateBytes(32)
}

// GenerateKey generates a random symmetric key
func (sr *SecureRandom) GenerateKey(bits int) ([]byte, error) {
	if bits%8 != 0 {
		return nil, errors.New("bits must be multiple of 8")
	}
	return sr.GenerateBytes(bits / 8)
}

// MustGenerateBytes generates random bytes or panics on error
// Use only in initialization code, not in request handlers
func MustGenerateBytes(n int) []byte {
	sr := NewSecureRandom()
	b, err := sr.GenerateBytes(n)
	if err != nil {
		panic(err)
	}
	return b
}
