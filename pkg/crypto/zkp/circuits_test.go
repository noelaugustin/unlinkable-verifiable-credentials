package zkp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgeCircuit(t *testing.T) {
	// Test case: age = 25, threshold = 18
	proof, err := GenerateAgeProof(25, 18)
	require.NoError(t, err)
	assert.NotNil(t, proof)

	// Verify the proof
	valid, err := VerifyAgeProof(proof, 18)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for age 25 >= 18")
}

func TestAgeCircuit_EdgeCase(t *testing.T) {
	// Test case: age = 18, threshold = 18 (exact match)
	proof, err := GenerateAgeProof(18, 18)
	require.NoError(t, err)

	valid, err := VerifyAgeProof(proof, 18)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for age 18 >= 18")
}

func TestAgeCircuit_HighAge(t *testing.T) {
	// Test case: age = 65, threshold = 21
	proof, err := GenerateAgeProof(65, 21)
	require.NoError(t, err)

	valid, err := VerifyAgeProof(proof, 21)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for age 65 >= 21")
}

func TestAgeCircuit_UnderAge(t *testing.T) {
	// Test case: age = 16, threshold = 18 (should fail)
	// Proof generation succeeds but verification should fail
	// because the witness doesn't satisfy the constraint
	proof, err := GenerateAgeProof(16, 18)
	require.NoError(t, err)

	// We expect this to fail or return false
	valid, err := VerifyAgeProof(proof, 18)
	if err == nil {
		assert.False(t, valid, "Proof should not be valid for age 16 < 18")
	}
}

func BenchmarkAgeProofGeneration(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateAgeProof(25, 18)
	}
}

func BenchmarkAgeProofVerification(b *testing.B) {
	proof, _ := GenerateAgeProof(25, 18)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifyAgeProof(proof, 18)
	}
}
