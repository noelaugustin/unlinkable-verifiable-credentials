package bbsplus

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateKeypair(t *testing.T) {
	kp, err := GenerateKeypair()
	require.NoError(t, err)
	assert.NotNil(t, kp.PrivateKey)
	assert.NotNil(t, kp.PublicKey)
}

func TestSign(t *testing.T) {
	kp, err := GenerateKeypair()
	require.NoError(t, err)
	
	messages := [][]byte{
		[]byte("message1"),
		[]byte("message2"),
	}
	
	sig, err := kp.Sign(messages)
	require.NoError(t, err)
	assert.NotNil(t, sig)
	assert.NotNil(t, sig.A)
}

func TestVerify(t *testing.T) {
	kp, err := GenerateKeypair()
	require.NoError(t, err)
	
	messages := [][]byte{
		[]byte("message1"),
		[]byte("message2"),
	}
	
	sig, err := kp.Sign(messages)
	require.NoError(t, err)
	
	valid := kp.PublicKey.Verify(sig, messages)
	assert.True(t, valid)
}
