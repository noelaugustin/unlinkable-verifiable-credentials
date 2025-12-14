package issuer

import (
	"testing"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")
	assert.NotNil(t, service)
	assert.Equal(t, "test-issuer", service.GetIssuerID())
	assert.Equal(t, keypair.PublicKey, service.GetPublicKey())
}

func TestIssueCredential(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "government-issuer")

	req := &IssuanceRequest{
		HolderID: "alice-123",
		Type:     "government_id",
		Attributes: map[string]interface{}{
			"name":    "Alice Smith",
			"age":     28,
			"country": "USA",
			"ssn":     "123-45-6789",
		},
		ValidDays: 365,
	}

	resp, err := service.IssueCredential(req)
	require.NoError(t, err)
	assert.NotNil(t, resp)

	// Verify credential fields
	assert.NotNil(t, resp.Credential)
	assert.NotNil(t, resp.Signature)
	assert.NotNil(t, resp.PublicKey)

	cred := resp.Credential
	assert.Equal(t, "government-issuer", cred.IssuerID)
	assert.Equal(t, "alice-123", cred.HolderID)
	assert.Equal(t, "government_id", cred.Type)
	assert.Len(t, cred.Attributes, 4)

	// Verify expiration
	expectedExpiry := time.Now().Add(365 * 24 * time.Hour)
	require.NotNil(t, cred.ExpiresAt)
	assert.WithinDuration(t, expectedExpiry, *cred.ExpiresAt, time.Minute)

	// Verify issuer public key is set
	assert.NotNil(t, cred.IssuerPublicKey)
	assert.Equal(t, keypair.PublicKey, cred.IssuerPublicKey)
}

func TestIssueCredential_DefaultValidDays(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")

	req := &IssuanceRequest{
		HolderID: "bob-456",
		Type:     "id_card",
		Attributes: map[string]interface{}{
			"name": "Bob",
			"age":  30,
		},
		// ValidDays not specified, should default to 365
	}

	resp, err := service.IssueCredential(req)
	require.NoError(t, err)

	expectedExpiry := time.Now().Add(365 * 24 * time.Hour)
	require.NotNil(t, resp.Credential.ExpiresAt)
	assert.WithinDuration(t, expectedExpiry, *resp.Credential.ExpiresAt, time.Minute)
}

func TestIssueCredential_MissingHolderID(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")

	req := &IssuanceRequest{
		Type: "id_card",
		Attributes: map[string]interface{}{
			"name": "Test",
		},
	}

	_, err = service.IssueCredential(req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "holder_id is required")
}

func TestIssueCredential_MissingType(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")

	req := &IssuanceRequest{
		HolderID: "test-holder",
		Attributes: map[string]interface{}{
			"name": "Test",
		},
	}

	_, err = service.IssueCredential(req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "credential type is required")
}

func TestIssueCredential_NoAttributes(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")

	req := &IssuanceRequest{
		HolderID:   "test-holder",
		Type:       "id_card",
		Attributes: map[string]interface{}{},
	}

	_, err = service.IssueCredential(req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one attribute is required")
}

func TestValueToBytes(t *testing.T) {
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
		{"bytes", []byte("test"), "test", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := valueToBytes(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, string(result))
			}
		})
	}
}

func TestDetermineAttributeType(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected credential.AttributeType
	}{
		{"string", "hello", credential.TypeString},
		{"int", 42, credential.TypeInt},
		{"bool", true, credential.TypeBool},
		{"bytes", []byte("test"), credential.TypeBytes},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineAttributeType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateCredentialRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     *IssuanceRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request",
			req: &IssuanceRequest{
				HolderID: "holder-1",
				Type:     "id",
				Attributes: map[string]interface{}{
					"age": 25,
				},
				ValidDays: 365,
			},
			wantErr: false,
		},
		{
			name: "missing holder_id",
			req: &IssuanceRequest{
				Type: "id",
				Attributes: map[string]interface{}{
					"age": 25,
				},
			},
			wantErr: true,
			errMsg:  "holder_id is required",
		},
		{
			name: "missing type",
			req: &IssuanceRequest{
				HolderID: "holder-1",
				Attributes: map[string]interface{}{
					"age": 25,
				},
			},
			wantErr: true,
			errMsg:  "credential type is required",
		},
		{
			name: "no attributes",
			req: &IssuanceRequest{
				HolderID:   "holder-1",
				Type:       "id",
				Attributes: map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "at least one attribute is required",
		},
		{
			name: "negative valid_days",
			req: &IssuanceRequest{
				HolderID: "holder-1",
				Type:     "id",
				Attributes: map[string]interface{}{
					"age": 25,
				},
				ValidDays: -1,
			},
			wantErr: true,
			errMsg:  "valid_days must be non-negative",
		},
		{
			name: "excessive valid_days",
			req: &IssuanceRequest{
				HolderID: "holder-1",
				Type:     "id",
				Attributes: map[string]interface{}{
					"age": 25,
				},
				ValidDays: 4000,
			},
			wantErr: true,
			errMsg:  "valid_days cannot exceed 3650",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCredentialRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPrepareMessagesForSigning(t *testing.T) {
	keypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	service := NewService(keypair, "test-issuer")

	req := &IssuanceRequest{
		HolderID: "holder-1",
		Type:     "test",
		Attributes: map[string]interface{}{
			"name": "Test User",
			"age":  25,
		},
		ValidDays: 365,
	}

	resp, err := service.IssueCredential(req)
	require.NoError(t, err)

	messages, err := prepareMessagesForSigning(resp.Credential)
	require.NoError(t, err)

	// Should have: id, issuer, holder, type, issued_at, expires_at + 2 attributes = 8 messages
	assert.Len(t, messages, 8)

	// Verify first few messages are metadata
	assert.NotEmpty(t, messages[0])                     // ID
	assert.Equal(t, []byte("test-issuer"), messages[1]) // IssuerID
	assert.Equal(t, []byte("holder-1"), messages[2])    // HolderID
	assert.Equal(t, []byte("test"), messages[3])        // Type
}
