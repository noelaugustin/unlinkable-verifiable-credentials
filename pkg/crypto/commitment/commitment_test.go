package commitment

import (
	"crypto/rand"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPedersenCommitment(t *testing.T) {
	pc := NewPedersenCommitment()
	
	value := big.NewInt(42)
	blinding := big.NewInt(12345)
	
	commitment := pc.Commit(value, blinding)
	
	assert.NotNil(t, commitment)
	assert.NotNil(t, commitment.Value)
	assert.Equal(t, blinding, commitment.Blinding)
	
	// Verify commitment
	valid := pc.Verify(commitment, value)
	assert.True(t, valid)
	
	// Wrong value should fail
	wrongValue := big.NewInt(43)
	valid = pc.Verify(commitment, wrongValue)
	assert.False(t, valid)
}

func TestPedersenCommitmentHiding(t *testing.T) {
	pc := NewPedersenCommitment()
	
	value := big.NewInt(42)
	blinding1 := big.NewInt(12345)
	blinding2 := big.NewInt(67890)
	
	c1 := pc.Commit(value, blinding1)
	c2 := pc.Commit(value, blinding2)
	
	// Commitments should be different (hiding property)
	assert.NotEqual(t, c1.Value, c2.Value)
}

func TestHashCommitment(t *testing.T) {
	value := []byte("secret-value")
	nonce := make([]byte, 32)
	rand.Read(nonce)
	
	commitment := NewHashCommitment(value, nonce)
	
	assert.NotNil(t, commitment)
	assert.NotEmpty(t, commitment.Value)
	assert.Equal(t, nonce, commitment.Nonce)
	
	// Verify commitment
	valid := commitment.Verify(value)
	assert.True(t, valid)
	
	// Wrong value should fail
	wrongValue := []byte("wrong-value")
	valid = commitment.Verify(wrongValue)
	assert.False(t, valid)
}

func TestHashCommitmentDifferentNonces(t *testing.T) {
	value := []byte("secret-value")
	
	nonce1 := make([]byte, 32)
	rand.Read(nonce1)
	
	nonce2 := make([]byte, 32)
	rand.Read(nonce2)
	
	c1 := NewHashCommitment(value, nonce1)
	c2 := NewHashCommitment(value, nonce2)
	
	// Different nonces should produce different commitments
	assert.NotEqual(t, c1.Value, c2.Value)
}

func BenchmarkHashCommitment(b *testing.B) {
	value := []byte("secret-value")
	nonce := make([]byte, 32)
	rand.Read(nonce)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewHashCommitment(value, nonce)
	}
}

func BenchmarkPedersenCommit(b *testing.B) {
	pc := NewPedersenCommitment()
	value := big.NewInt(42)
	blinding := big.NewInt(12345)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pc.Commit(value, blinding)
	}
}
