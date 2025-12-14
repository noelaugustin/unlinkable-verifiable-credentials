package issuer

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServer(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")
	assert.NotNil(t, server)
	assert.NotNil(t, server.service)
	assert.NotNil(t, server.mux)
}

func TestHandleIssueCredential(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	req := &IssuanceRequest{
		HolderID: "alice-123",
		Type:     "government_id",
		Attributes: map[string]interface{}{
			"name": "Alice",
			"age":  float64(28), // JSON unmarshals numbers as float64
		},
		ValidDays: 365,
	}

	body, err := json.Marshal(req)
	require.NoError(t, err)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/credentials/issue", bytes.NewReader(body))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp IssuanceResponse
	err = json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.NotNil(t, resp.Credential)
	assert.NotNil(t, resp.Signature)
	assert.NotNil(t, resp.PublicKey)
	assert.Equal(t, "alice-123", resp.Credential.HolderID)
}

func TestHandleIssueCredential_InvalidJSON(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/credentials/issue", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleIssueCredential_MissingFields(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	req := &IssuanceRequest{
		Type: "id", // Missing holder_id
		Attributes: map[string]interface{}{
			"name": "Test",
		},
	}

	body, err := json.Marshal(req)
	require.NoError(t, err)

	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/credentials/issue", bytes.NewReader(body))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp map[string]string
	json.NewDecoder(w.Body).Decode(&errResp)
	assert.Contains(t, errResp["error"], "holder_id is required")
}

func TestHandleIssueCredential_WrongMethod(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/credentials/issue", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
}

func TestHandleGetPublicKey(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	httpReq := httptest.NewRequest(http.MethodGet, "/api/v1/public-key", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	type PublicKeyResponse struct {
		IssuerID  string             `json:"issuer_id"`
		PublicKey *bbsplus.PublicKey `json:"public_key"`
	}

	var resp PublicKeyResponse
	err = json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.Equal(t, "test-issuer", resp.IssuerID)
	assert.NotNil(t, resp.PublicKey)
}

func TestHandleHealth(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	server := NewServer(keypair, "test-issuer")

	httpReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	type HealthResponse struct {
		Status string `json:"status"`
	}

	var resp HealthResponse
	err = json.NewDecoder(w.Body).Decode(&resp)
	require.NoError(t, err)

	assert.Equal(t, "ok", resp.Status)
}
