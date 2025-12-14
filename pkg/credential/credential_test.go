package credential

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCredential(t *testing.T) {
	cred := NewCredential("test-type", "issuer-1", "holder-1", nil)
	
	assert.NotEmpty(t, cred.ID)
	assert.Equal(t, "test-type", cred.Type)
	assert.Equal(t, "issuer-1", cred.IssuerID)
	assert.Equal(t, "holder-1", cred.HolderID)
	assert.NotNil(t, cred.Attributes)
	assert.NotNil(t, cred.HiddenAttributes)
}

func TestCredential_AddAttribute(t *testing.T) {
	cred := NewCredential("test-type", "issuer-1", "holder-1", nil)
	
	err := cred.AddAttribute("name", "John Doe")
	require.NoError(t, err)
	
	attr, exists := cred.GetAttribute("name")
	assert.True(t, exists)
	assert.Equal(t, TypeString, attr.Type)
	assert.Equal(t, "John Doe", attr.AsString())
}

func TestCredential_IsExpired(t *testing.T) {
	cred := NewCredential("test-type", "issuer-1", "holder-1", nil)
	
	// No expiration set
	assert.False(t, cred.IsExpired())
	
	// Expiration in future
	future := time.Now().Add(time.Hour)
	cred.ExpiresAt = &future
	assert.False(t, cred.IsExpired())
	
	// Expiration in past
	past := time.Now().Add(-time.Hour)
	cred.ExpiresAt = &past
	assert.True(t, cred.IsExpired())
}
