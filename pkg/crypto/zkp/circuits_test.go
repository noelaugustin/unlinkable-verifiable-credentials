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

// =============================================================================
// Range Circuit Tests
// =============================================================================

func TestRangeCircuit_InRange(t *testing.T) {
	// Test case: value = 50, range = [10, 100]
	proof, err := GenerateRangeProof(50, 10, 100)
	require.NoError(t, err)
	assert.NotNil(t, proof)

	// Verify the proof
	valid, err := VerifyRangeProof(proof, 10, 100)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for 10 <= 50 <= 100")
}

func TestRangeCircuit_AtMin(t *testing.T) {
	// Test case: value = 10, range = [10, 100] (at minimum)
	proof, err := GenerateRangeProof(10, 10, 100)
	require.NoError(t, err)

	valid, err := VerifyRangeProof(proof, 10, 100)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for value at minimum boundary")
}

func TestRangeCircuit_AtMax(t *testing.T) {
	// Test case: value = 100, range = [10, 100] (at maximum)
	proof, err := GenerateRangeProof(100, 10, 100)
	require.NoError(t, err)

	valid, err := VerifyRangeProof(proof, 10, 100)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for value at maximum boundary")
}

func TestRangeCircuit_BelowMin(t *testing.T) {
	// Test case: value = 5, range = [10, 100] (below minimum, should fail)
	proof, err := GenerateRangeProof(5, 10, 100)
	require.NoError(t, err)

	valid, err := VerifyRangeProof(proof, 10, 100)
	if err == nil {
		assert.False(t, valid, "Proof should not be valid for value below minimum")
	}
}

func TestRangeCircuit_AboveMax(t *testing.T) {
	// Test case: value = 150, range = [10, 100] (above maximum, should fail)
	proof, err := GenerateRangeProof(150, 10, 100)
	require.NoError(t, err)

	valid, err := VerifyRangeProof(proof, 10, 100)
	if err == nil {
		assert.False(t, valid, "Proof should not be valid for value above maximum")
	}
}

func TestRangeCircuit_SinglePoint(t *testing.T) {
	// Test case: value = 42, range = [42, 42] (single point range)
	proof, err := GenerateRangeProof(42, 42, 42)
	require.NoError(t, err)

	valid, err := VerifyRangeProof(proof, 42, 42)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for single point range")
}

func BenchmarkRangeProofGeneration(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateRangeProof(50, 10, 100)
	}
}

func BenchmarkRangeProofVerification(b *testing.B) {
	proof, _ := GenerateRangeProof(50, 10, 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifyRangeProof(proof, 10, 100)
	}
}

// =============================================================================
// Set Membership Circuit Tests
// =============================================================================

func TestSetMembershipCircuit_InSet(t *testing.T) {
	// Test case: value = 3, set = {1, 2, 3, 4, 5}
	allowedSet := []int{1, 2, 3, 4, 5}
	proof, err := GenerateSetMembershipProof(3, allowedSet)
	require.NoError(t, err)
	assert.NotNil(t, proof)

	// Verify the proof
	valid, err := VerifySetMembershipProof(proof, allowedSet)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for value in set")
}

func TestSetMembershipCircuit_FirstElement(t *testing.T) {
	// Test case: value = 1, set = {1, 2, 3} (first element)
	allowedSet := []int{1, 2, 3}
	proof, err := GenerateSetMembershipProof(1, allowedSet)
	require.NoError(t, err)

	valid, err := VerifySetMembershipProof(proof, allowedSet)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for first element")
}

func TestSetMembershipCircuit_LastElement(t *testing.T) {
	// Test case: value = 5, set = {1, 2, 3, 4, 5} (last element)
	allowedSet := []int{1, 2, 3, 4, 5}
	proof, err := GenerateSetMembershipProof(5, allowedSet)
	require.NoError(t, err)

	valid, err := VerifySetMembershipProof(proof, allowedSet)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for last element")
}

func TestSetMembershipCircuit_NotInSet(t *testing.T) {
	// Test case: value = 10, set = {1, 2, 3, 4, 5} (not in set, should fail)
	allowedSet := []int{1, 2, 3, 4, 5}
	proof, err := GenerateSetMembershipProof(10, allowedSet)
	require.NoError(t, err)

	valid, err := VerifySetMembershipProof(proof, allowedSet)
	if err == nil {
		assert.False(t, valid, "Proof should not be valid for value not in set")
	}
}

func TestSetMembershipCircuit_SingletonSet(t *testing.T) {
	// Test case: value = 42, set = {42} (single element set)
	allowedSet := []int{42}
	proof, err := GenerateSetMembershipProof(42, allowedSet)
	require.NoError(t, err)

	valid, err := VerifySetMembershipProof(proof, allowedSet)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for singleton set")
}

func TestSetMembershipCircuit_LargerSet(t *testing.T) {
	// Test case: value = 50, set = {10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	allowedSet := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	proof, err := GenerateSetMembershipProof(50, allowedSet)
	require.NoError(t, err)

	valid, err := VerifySetMembershipProof(proof, allowedSet)
	require.NoError(t, err)
	assert.True(t, valid, "Proof should be valid for larger set")
}

func BenchmarkSetMembershipProofGeneration_SmallSet(b *testing.B) {
	allowedSet := []int{1, 2, 3, 4, 5}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateSetMembershipProof(3, allowedSet)
	}
}

func BenchmarkSetMembershipProofGeneration_LargeSet(b *testing.B) {
	allowedSet := []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateSetMembershipProof(50, allowedSet)
	}
}

func BenchmarkSetMembershipProofVerification(b *testing.B) {
	allowedSet := []int{1, 2, 3, 4, 5}
	proof, _ := GenerateSetMembershipProof(3, allowedSet)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		VerifySetMembershipProof(proof, allowedSet)
	}
}
