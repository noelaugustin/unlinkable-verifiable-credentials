package prf

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// GenerateVerifierPseudonym creates a verifier-scoped deduplication signal
// This pseudonym is deterministic for the same (masterSecret, verifierID) pair
// but unlinkable across different verifiers.
//
// Parameters:
//   - masterSecret: The holder's master secret (never shared)
//   - verifierID: Unique identifier for the verifier
//
// Returns: A hex-encoded pseudonym string
func GenerateVerifierPseudonym(masterSecret, verifierID string) string {
	h := hmac.New(sha256.New, []byte(masterSecret))
	h.Write([]byte(verifierID))
	return hex.EncodeToString(h.Sum(nil))
}

// GenerateTimeBoundPseudonym creates a time-bounded pseudonym that rotates
// based on the provided duration (e.g., daily, weekly, monthly).
//
// Parameters:
//   - masterSecret: The holder's master secret
//   - verifierID: Unique identifier for the verifier
//   - timestamp: Current time
//   - rotationPeriod: Duration for pseudonym rotation
//
// Returns: A hex-encoded pseudonym that changes after rotationPeriod
func GenerateTimeBoundPseudonym(masterSecret, verifierID string, timestamp time.Time, rotationPeriod time.Duration) string {
	// Calculate period bucket
	periodBucket := timestamp.Unix() / int64(rotationPeriod.Seconds())
	
	h := hmac.New(sha256.New, []byte(masterSecret))
	h.Write([]byte(verifierID))
	h.Write([]byte(fmt.Sprintf(":%d", periodBucket)))
	return hex.EncodeToString(h.Sum(nil))
}

// GeneratePurposeBoundPseudonym creates a pseudonym scoped to both verifier and purpose.
// This allows the same holder to have different pseudonyms for different purposes
// with the same verifier.
//
// Example purposes: "loyalty", "fraud-check", "analytics"
func GeneratePurposeBoundPseudonym(masterSecret, verifierID, purpose string) string {
	h := hmac.New(sha256.New, []byte(masterSecret))
	h.Write([]byte(verifierID))
	h.Write([]byte(":"))
	h.Write([]byte(purpose))
	return hex.EncodeToString(h.Sum(nil))
}

// VerifyPseudonym checks if a pseudonym matches the expected value
func VerifyPseudonym(masterSecret, verifierID, pseudonym string) bool {
	expected := GenerateVerifierPseudonym(masterSecret, verifierID)
	return hmac.Equal([]byte(expected), []byte(pseudonym))
}
