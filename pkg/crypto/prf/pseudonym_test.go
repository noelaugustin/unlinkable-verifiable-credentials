package prf

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGenerateVerifierPseudonym(t *testing.T) {
	masterSecret := "test-master-secret"
	verifierID := "verifier-123"
	
	pseudonym := GenerateVerifierPseudonym(masterSecret, verifierID)
	
	assert.NotEmpty(t, pseudonym)
	assert.Equal(t, 64, len(pseudonym)) // hex encoded 32 bytes
	
	// Same inputs should produce same pseudonym
	pseudonym2 := GenerateVerifierPseudonym(masterSecret, verifierID)
	assert.Equal(t, pseudonym, pseudonym2)
	
	// Different verifier should produce different pseudonym
	pseudonym3 := GenerateVerifierPseudonym(masterSecret, "verifier-456")
	assert.NotEqual(t, pseudonym, pseudonym3)
}

func TestGenerateTimeBoundPseudonym(t *testing.T) {
	masterSecret := "test-master-secret"
	verifierID := "verifier-123"
	now := time.Now()
	rotationPeriod := 24 * time.Hour
	
	pseudonym := GenerateTimeBoundPseudonym(masterSecret, verifierID, now, rotationPeriod)
	
	assert.NotEmpty(t, pseudonym)
	assert.Equal(t, 64, len(pseudonym))
	
	// Same time period should produce same pseudonym
	sameTime := now.Add(1 * time.Hour) // Within same day
	pseudonym2 := GenerateTimeBoundPseudonym(masterSecret, verifierID, sameTime, rotationPeriod)
	assert.Equal(t, pseudonym, pseudonym2)
	
	// Different time period should produce different pseudonym
	nextDay := now.Add(25 * time.Hour)
	pseudonym3 := GenerateTimeBoundPseudonym(masterSecret, verifierID, nextDay, rotationPeriod)
	assert.NotEqual(t, pseudonym, pseudonym3)
}
