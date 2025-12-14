package verifier

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServer(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)
	assert.NotNil(t, server)
	assert.NotNil(t, server.service)
	assert.NotNil(t, server.mux)
}

func TestHandleCreateChallenge(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	req := &PresentationRequest{
		RequiredAttributes: []string{"age", "country"},
		DeduplicationMode:  "unlinkable",
	}

	body, err := json.Marshal(req)
	require.NoError(t, err)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/presentations/challenge", bytes.NewReader(body))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp ChallengeResponse
	err = json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.NotEmpty(t, resp.ChallengeID)
	assert.NotEmpty(t, resp.Challenge)
	assert.Equal(t, "test-verifier", resp.VerifierID)
	assert.Equal(t, policy.ModeUnlinkable, resp.DeduplicationMode)
}

func TestHandleCreateChallenge_InvalidJSON(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/presentations/challenge", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleCreateChallenge_WrongMethod(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/presentations/challenge", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHandleVerifyPresentation(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	// Create a challenge first
	challengeReq := &PresentationRequest{
		RequiredAttributes: []string{"age"},
	}
	challengeBody, _ := json.Marshal(challengeReq)
	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/presentations/challenge", bytes.NewReader(challengeBody))
	w := httptest.NewRecorder()
	server.ServeHTTP(w, httpReq)

	var challengeResp ChallengeResponse
	json.NewDecoder(w.Body).Decode(&challengeResp)

	// Get the actual challenge value
	server.service.mu.RLock()
	challenge := server.service.challenges[challengeResp.ChallengeID]
	server.service.mu.RUnlock()

	// Create a verification request
	pres := &presentation.Presentation{
		Challenge: challenge.Value,
		DisclosedAttributes: map[string]*credential.AttributeValue{
			"age": {Type: credential.TypeInt, Value: 25},
		},
		DisclosedIndices: map[string]int{
			"age": 6,
		},
		Proof: nil, // Will fail verification but allows JSON marshaling
	}

	verifyReq := &VerificationRequest{
		ChallengeID:     challengeResp.ChallengeID,
		Presentation:    pres,
		IssuerPublicKey: nil, // Will fail verification but test the endpoint
	}

	body, _ := json.Marshal(verifyReq)
	httpReq = httptest.NewRequest(http.MethodPost, "/api/v1/presentations/verify", bytes.NewReader(body))
	w = httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp VerificationResponse
	json.NewDecoder(w.Body).Decode(&resp)

	// Should fail validation due to missing issuer public key
	assert.False(t, resp.Valid)
	assert.NotEmpty(t, resp.Errors)
}

func TestHandleVerifyPresentation_InvalidJSON(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/presentations/verify", bytes.NewReader([]byte("invalid")))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleVerifyPresentation_WrongMethod(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/presentations/verify", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHandleGetVerifierID(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/verifier-id", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	type Response struct {
		VerifierID string `json:"verifier_id"`
	}

	var resp Response
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.Equal(t, "test-verifier", resp.VerifierID)
}

func TestHandleHealth(t *testing.T) {
	server := NewServer("test-verifier", 5*time.Minute)

	httpReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	type HealthResponse struct {
		Status string `json:"status"`
	}

	var resp HealthResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.Equal(t, "ok", resp.Status)
}
