package zkp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneratePredicateProofForAttribute_Age(t *testing.T) {
	// Create attribute
	attr := AttributeValue{
		Name:  "age",
		Value: 25,
	}

	// Create request
	request := CreateAgePredicateRequest("age", 18)

	// Generate proof
	result, err := GeneratePredicateProofForAttribute(attr, request)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "age", result.AttributeName)
	assert.Equal(t, PredicateAge, result.Type)
	assert.NotNil(t, result.Proof)

	// Verify proof
	valid, err := VerifyPredicateResult(result, request)
	require.NoError(t, err)
	assert.True(t, valid)
}

func TestGeneratePredicateProofForAttribute_Range(t *testing.T) {
	// Create attribute (salary)
	attr := AttributeValue{
		Name:  "salary",
		Value: 75000,
	}

	// Create request (salary between 50k and 100k)
	request := CreateRangePredicateRequest("salary", 50000, 100000)

	// Generate proof
	result, err := GeneratePredicateProofForAttribute(attr, request)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "salary", result.AttributeName)
	assert.Equal(t, PredicateRange, result.Type)

	// Verify proof
	valid, err := VerifyPredicateResult(result, request)
	require.NoError(t, err)
	assert.True(t, valid)
}

func TestGeneratePredicateProofForAttribute_SetMembership(t *testing.T) {
	// Create attribute (country code)
	attr := AttributeValue{
		Name:  "country",
		Value: 1, // USA = 1
	}

	// Create request (allowed countries: USA, Canada, UK, Germany, France)
	allowedCountries := []int{1, 2, 3, 4, 5}
	request := CreateSetMembershipPredicateRequest("country", allowedCountries)

	// Generate proof
	result, err := GeneratePredicateProofForAttribute(attr, request)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "country", result.AttributeName)
	assert.Equal(t, PredicateSetMembership, result.Type)

	// Verify proof
	valid, err := VerifyPredicateResult(result, request)
	require.NoError(t, err)
	assert.True(t, valid)
}

func TestGenerateMultiplePredicateProofs(t *testing.T) {
	// Create multiple attributes
	attributes := []AttributeValue{
		{Name: "age", Value: 25},
		{Name: "salary", Value: 75000},
		{Name: "country", Value: 1},
	}

	// Create multiple requests
	requests := []PredicateRequest{
		CreateAgePredicateRequest("age", 18),
		CreateRangePredicateRequest("salary", 50000, 100000),
		CreateSetMembershipPredicateRequest("country", []int{1, 2, 3, 4, 5}),
	}

	// Generate all proofs
	results, err := GenerateMultiplePredicateProofs(attributes, requests)
	require.NoError(t, err)
	assert.Len(t, results, 3)

	// Verify all proofs
	valid, err := VerifyMultiplePredicateResults(results, requests)
	require.NoError(t, err)
	assert.True(t, valid)

	// Check that all results are marked as verified
	for _, result := range results {
		assert.True(t, result.Verified)
	}
}

func TestConvertToInt_Various(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected int
		wantErr  bool
	}{
		{"int", 42, 42, false},
		{"int64", int64(42), 42, false},
		{"uint", uint(42), 42, false},
		{"float64", float64(42.0), 42, false},
		{"string", "42", 42, false},
		{"invalid string", "abc", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := convertToInt(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestVerifyMultiplePredicateResults_MismatchCount(t *testing.T) {
	results := []*PredicateResult{
		{AttributeName: "age", Type: PredicateAge},
	}

	requests := []PredicateRequest{
		CreateAgePredicateRequest("age", 18),
		CreateRangePredicateRequest("salary", 50000, 100000),
	}

	valid, err := VerifyMultiplePredicateResults(results, requests)
	assert.Error(t, err)
	assert.False(t, valid)
	assert.Contains(t, err.Error(), "does not match")
}

func TestGeneratePredicateProofForAttribute_MissingAttribute(t *testing.T) {
	attributes := []AttributeValue{
		{Name: "age", Value: 25},
	}

	requests := []PredicateRequest{
		CreateAgePredicateRequest("salary", 18), // Wrong attribute name
	}

	_, err := GenerateMultiplePredicateProofs(attributes, requests)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestGeneratePredicateProofForAttribute_InvalidValue(t *testing.T) {
	// Test with age below threshold
	attr := AttributeValue{
		Name:  "age",
		Value: 16, // Below 18
	}

	request := CreateAgePredicateRequest("age", 18)

	// Generate proof (should succeed)
	result, err := GeneratePredicateProofForAttribute(attr, request)
	require.NoError(t, err)

	// Verify proof (should fail or return false)
	valid, err := VerifyPredicateResult(result, request)
	if err == nil {
		assert.False(t, valid, "Proof should not be valid for age 16 < 18")
	}
}

// =============================================================================
// Benchmarks
// =============================================================================

func BenchmarkGeneratePredicateProofForAttribute_Age(b *testing.B) {
	attr := AttributeValue{Name: "age", Value: 25}
	request := CreateAgePredicateRequest("age", 18)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GeneratePredicateProofForAttribute(attr, request)
	}
}

func BenchmarkGeneratePredicateProofForAttribute_Range(b *testing.B) {
	attr := AttributeValue{Name: "salary", Value: 75000}
	request := CreateRangePredicateRequest("salary", 50000, 100000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GeneratePredicateProofForAttribute(attr, request)
	}
}

func BenchmarkGeneratePredicateProofForAttribute_SetMembership(b *testing.B) {
	attr := AttributeValue{Name: "country", Value: 1}
	request := CreateSetMembershipPredicateRequest("country", []int{1, 2, 3, 4, 5})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GeneratePredicateProofForAttribute(attr, request)
	}
}

func BenchmarkGenerateMultiplePredicateProofs(b *testing.B) {
	attributes := []AttributeValue{
		{Name: "age", Value: 25},
		{Name: "salary", Value: 75000},
		{Name: "country", Value: 1},
	}

	requests := []PredicateRequest{
		CreateAgePredicateRequest("age", 18),
		CreateRangePredicateRequest("salary", 50000, 100000),
		CreateSetMembershipPredicateRequest("country", []int{1, 2, 3, 4, 5}),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GenerateMultiplePredicateProofs(attributes, requests)
	}
}
