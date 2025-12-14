package verifier

import (
	"testing"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)
	assert.NotNil(t, service)
	assert.Equal(t, "test-verifier", service.GetVerifierID())
	assert.Equal(t, 5*time.Minute, service.challengeTimeout)
}

func TestNewService_DefaultTimeout(t *testing.T) {
	service := NewService("test-verifier", 0)
	assert.NotNil(t, service)
	assert.Equal(t, 5*time.Minute, service.challengeTimeout)
}

func TestCreateChallenge(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	req := &PresentationRequest{
		RequiredAttributes: []string{"age", "country"},
		DeduplicationMode:  "unlinkable",
	}

	resp, err := service.CreateChallenge(req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.ChallengeID)
	assert.NotEmpty(t, resp.Challenge)
	assert.Equal(t, "test-verifier", resp.VerifierID)
	assert.Equal(t, policy.ModeUnlinkable, resp.DeduplicationMode)
	assert.False(t, resp.ExpiresAt.IsZero())

	// Verify challenge is stored
	service.mu.RLock()
	challenge, exists := service.challenges[resp.ChallengeID]
	service.mu.RUnlock()

	assert.True(t, exists)
	assert.NotNil(t, challenge)
	assert.Equal(t, resp.ChallengeID, challenge.ID)
}

func TestCreateChallenge_WithPredicates(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	req := &PresentationRequest{
		RequiredAttributes: []string{"name"},
		Predicates: []policy.Predicate{
			{Attribute: "age", Operator: policy.OpGreaterThanOrEqual, Value: 18},
		},
		DeduplicationMode: "optional",
		Purpose:           "age_verification",
	}

	resp, err := service.CreateChallenge(req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, policy.ModeOptionalDedup, resp.DeduplicationMode)
}

func TestCreateChallenge_NoAttributes(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	req := &PresentationRequest{
		RequiredAttributes: []string{},
	}

	_, err := service.CreateChallenge(req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must request at least one attribute")
}

func TestCreateChallenge_InvalidDeduplicationMode(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	req := &PresentationRequest{
		RequiredAttributes: []string{"age"},
		DeduplicationMode:  "invalid_mode",
	}

	// Should default to unlinkable mode
	resp, err := service.CreateChallenge(req)
	require.NoError(t, err)
	assert.Equal(t, policy.ModeUnlinkable, resp.DeduplicationMode)
}

func TestVerifyPresentation_ChallengeNotFound(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	req := &VerificationRequest{
		ChallengeID: "nonexistent",
	}

	resp, err := service.VerifyPresentation(req)
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidChallenge, err)
	assert.False(t, resp.Valid)
	assert.Contains(t, resp.Errors[0], "challenge not found")
}

func TestVerifyPresentation_ExpiredChallenge(t *testing.T) {
	service := NewService("test-verifier", 1*time.Millisecond)

	// Create challenge
	req := &PresentationRequest{
		RequiredAttributes: []string{"age"},
	}
	challengeResp, err := service.CreateChallenge(req)
	require.NoError(t, err)

	// Wait for expiration
	time.Sleep(10 * time.Millisecond)

	// Try to verify
	verifyReq := &VerificationRequest{
		ChallengeID: challengeResp.ChallengeID,
	}

	resp, err := service.VerifyPresentation(verifyReq)
	assert.Error(t, err)
	assert.False(t, resp.Valid)
	assert.Contains(t, resp.Errors[0], "expired")
}

func TestVerifyPresentation_ChallengeMismatch(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	// Create challenge
	req := &PresentationRequest{
		RequiredAttributes: []string{"age"},
	}
	challengeResp, err := service.CreateChallenge(req)
	require.NoError(t, err)

	// Create presentation with wrong challenge
	pres := &presentation.Presentation{
		Challenge:           []byte("wrong_challenge"),
		DisclosedAttributes: map[string]*credential.AttributeValue{},
	}

	verifyReq := &VerificationRequest{
		ChallengeID:  challengeResp.ChallengeID,
		Presentation: pres,
	}

	resp, err := service.VerifyPresentation(verifyReq)
	require.NoError(t, err)
	assert.False(t, resp.Valid)
	assert.Contains(t, resp.Errors, "challenge mismatch")
}

func TestVerifyPresentation_MissingAttribute(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	// Create challenge requesting age and country
	req := &PresentationRequest{
		RequiredAttributes: []string{"age", "country"},
	}
	challengeResp, err := service.CreateChallenge(req)
	require.NoError(t, err)

	// Get the actual challenge bytes
	service.mu.RLock()
	challenge := service.challenges[challengeResp.ChallengeID]
	service.mu.RUnlock()

	// Create presentation with only age
	pres := &presentation.Presentation{
		Challenge: challenge.Value,
		DisclosedAttributes: map[string]*credential.AttributeValue{
			"age": {Type: credential.TypeInt, Value: 25},
		},
	}

	verifyReq := &VerificationRequest{
		ChallengeID:  challengeResp.ChallengeID,
		Presentation: pres,
	}

	resp, err := service.VerifyPresentation(verifyReq)
	require.NoError(t, err)
	assert.False(t, resp.Valid)
	assert.Contains(t, resp.Errors[0], "country")
	assert.Contains(t, resp.Errors[0], "not disclosed")
}

func TestCheckDeduplication(t *testing.T) {
	service := NewService("test-verifier", 5*time.Minute)

	signal := "test-signal-123"

	// First check - should be new user
	isNew := service.checkDeduplication(signal)
	assert.True(t, isNew)

	// Second check - should NOT be new user
	isNew = service.checkDeduplication(signal)
	assert.False(t, isNew)

	// Different signal - should be new user
	isNew = service.checkDeduplication("different-signal")
	assert.True(t, isNew)
}

func TestCleanupExpiredChallenges(t *testing.T) {
	service := NewService("test-verifier", 10*time.Millisecond)

	// Create a challenge
	req := &PresentationRequest{
		RequiredAttributes: []string{"age"},
	}
	resp, err := service.CreateChallenge(req)
	require.NoError(t, err)

	// Verify it exists
	service.mu.RLock()
	_, exists := service.challenges[resp.ChallengeID]
	service.mu.RUnlock()
	assert.True(t, exists)

	// Wait for expiration
	time.Sleep(20 * time.Millisecond)

	// Trigger cleanup
	service.cleanupExpiredChallenges()

	// Verify it's gone
	service.mu.RLock()
	_, exists = service.challenges[resp.ChallengeID]
	service.mu.RUnlock()
	assert.False(t, exists)
}

func TestAttributeValueToBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
		wantErr  bool
	}{
		{"string", "hello", "hello", false},
		{"int", 42, "42", false},
		{"int64", int64(100), "100", false},
		{"bool true", true, "true", false},
		{"bool false", false, "false", false},
		{"float64", 3.14, "3.140000", false},
		{"float64 int", 25.0, "25", false},
		{"bytes", []byte("test"), "test", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := attributeValueToBytes(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, string(result))
			}
		})
	}
}

func TestBytesEqual(t *testing.T) {
	assert.True(t, bytesEqual([]byte("test"), []byte("test")))
	assert.False(t, bytesEqual([]byte("test"), []byte("other")))
	assert.False(t, bytesEqual([]byte("test"), []byte("test2")))
	assert.True(t, bytesEqual([]byte{}, []byte{}))
}

func TestGenerateChallengeID(t *testing.T) {
	id1 := generateChallengeID()
	id2 := generateChallengeID()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2)
	assert.Equal(t, 32, len(id1)) // 16 bytes = 32 hex chars
}
