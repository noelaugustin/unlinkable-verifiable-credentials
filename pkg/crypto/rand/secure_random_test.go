package rand

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecureRandom_GenerateBytes(t *testing.T) {
	sr := NewSecureRandom()
	
	bytes, err := sr.GenerateBytes(32)
	require.NoError(t, err)
	assert.Len(t, bytes, 32)
	
	// Check randomness: two generations should differ
	bytes2, err := sr.GenerateBytes(32)
	require.NoError(t, err)
	assert.NotEqual(t, bytes, bytes2)
}

func TestSecureRandom_GenerateKey(t *testing.T) {
	sr := NewSecureRandom()
	
	key, err := sr.GenerateKey(256)
	require.NoError(t, err)
	assert.Len(t, key, 32)
	
	// Invalid bits
	_, err = sr.GenerateKey(255)
	assert.Error(t, err)
}

func TestMustGenerateBytes(t *testing.T) {
	bytes := MustGenerateBytes(16)
	assert.Len(t, bytes, 16)
}
