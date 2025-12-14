package zkp

import (
	"fmt"
	"math/big"
	"strconv"
)

// PredicateRequest represents a predicate that needs to be proven
type PredicateRequest struct {
	AttributeName string
	Type          PredicateType
	Parameters    map[string]interface{}
}

// PredicateResult contains the proof and metadata
type PredicateResult struct {
	AttributeName string
	Type          PredicateType
	Proof         interface{}
	Verified      bool
}

// AttributeValue represents a credential attribute value
type AttributeValue struct {
	Name  string
	Value interface{} // Can be int, string, []byte, etc.
}

// =============================================================================
// Proof Generation from Credentials
// =============================================================================

// GeneratePredicateProofForAttribute generates a ZK proof for a specific attribute
func GeneratePredicateProofForAttribute(attr AttributeValue, request PredicateRequest) (*PredicateResult, error) {
	// Convert attribute value to int (for now, we support int-based predicates)
	value, err := convertToInt(attr.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to convert attribute value: %w", err)
	}

	// Generate proof based on predicate type
	var proof interface{}

	switch request.Type {
	case PredicateAge:
		threshold, ok := request.Parameters["threshold"].(int)
		if !ok {
			return nil, fmt.Errorf("threshold parameter must be an int")
		}
		ageProof, err := GenerateAgeProof(value, threshold)
		if err != nil {
			return nil, fmt.Errorf("failed to generate age proof: %w", err)
		}
		proof = ageProof

	case PredicateRange:
		min, ok := request.Parameters["min"].(int)
		if !ok {
			return nil, fmt.Errorf("min parameter must be an int")
		}
		max, ok := request.Parameters["max"].(int)
		if !ok {
			return nil, fmt.Errorf("max parameter must be an int")
		}
		rangeProof, err := GenerateRangeProof(value, min, max)
		if err != nil {
			return nil, fmt.Errorf("failed to generate range proof: %w", err)
		}
		proof = rangeProof

	case PredicateSetMembership:
		allowedSet, ok := request.Parameters["allowedSet"].([]int)
		if !ok {
			return nil, fmt.Errorf("allowedSet parameter must be a []int")
		}
		membershipProof, err := GenerateSetMembershipProof(value, allowedSet)
		if err != nil {
			return nil, fmt.Errorf("failed to generate set membership proof: %w", err)
		}
		proof = membershipProof

	default:
		return nil, fmt.Errorf("unsupported predicate type: %d", request.Type)
	}

	return &PredicateResult{
		AttributeName: attr.Name,
		Type:          request.Type,
		Proof:         proof,
		Verified:      false,
	}, nil
}

// GenerateMultiplePredicateProofs generates proofs for multiple predicates
func GenerateMultiplePredicateProofs(attributes []AttributeValue, requests []PredicateRequest) ([]*PredicateResult, error) {
	results := make([]*PredicateResult, 0, len(requests))

	// Match requests to attributes
	attrMap := make(map[string]AttributeValue)
	for _, attr := range attributes {
		attrMap[attr.Name] = attr
	}

	for _, request := range requests {
		attr, ok := attrMap[request.AttributeName]
		if !ok {
			return nil, fmt.Errorf("attribute %s not found", request.AttributeName)
		}

		result, err := GeneratePredicateProofForAttribute(attr, request)
		if err != nil {
			return nil, fmt.Errorf("failed to generate proof for %s: %w", request.AttributeName, err)
		}

		results = append(results, result)
	}

	return results, nil
}

// =============================================================================
// Proof Verification
// =============================================================================

// VerifyPredicateResult verifies a predicate proof
func VerifyPredicateResult(result *PredicateResult, request PredicateRequest) (bool, error) {
	switch result.Type {
	case PredicateAge:
		threshold, ok := request.Parameters["threshold"].(int)
		if !ok {
			return false, fmt.Errorf("threshold parameter must be an int")
		}
		ageProof, ok := result.Proof.(*AgeProof)
		if !ok {
			return false, fmt.Errorf("proof is not an AgeProof")
		}
		return VerifyAgeProof(ageProof, threshold)

	case PredicateRange:
		min, ok := request.Parameters["min"].(int)
		if !ok {
			return false, fmt.Errorf("min parameter must be an int")
		}
		max, ok := request.Parameters["max"].(int)
		if !ok {
			return false, fmt.Errorf("max parameter must be an int")
		}
		rangeProof, ok := result.Proof.(*RangeProof)
		if !ok {
			return false, fmt.Errorf("proof is not a RangeProof")
		}
		return VerifyRangeProof(rangeProof, min, max)

	case PredicateSetMembership:
		allowedSet, ok := request.Parameters["allowedSet"].([]int)
		if !ok {
			return false, fmt.Errorf("allowedSet parameter must be a []int")
		}
		membershipProof, ok := result.Proof.(*SetMembershipProof)
		if !ok {
			return false, fmt.Errorf("proof is not a SetMembershipProof")
		}
		return VerifySetMembershipProof(membershipProof, allowedSet)

	default:
		return false, fmt.Errorf("unsupported predicate type: %d", result.Type)
	}
}

// VerifyMultiplePredicateResults verifies multiple predicate proofs
func VerifyMultiplePredicateResults(results []*PredicateResult, requests []PredicateRequest) (bool, error) {
	if len(results) != len(requests) {
		return false, fmt.Errorf("number of results (%d) does not match number of requests (%d)", len(results), len(requests))
	}

	// Match results to requests by attribute name
	requestMap := make(map[string]PredicateRequest)
	for _, req := range requests {
		requestMap[req.AttributeName] = req
	}

	for _, result := range results {
		request, ok := requestMap[result.AttributeName]
		if !ok {
			return false, fmt.Errorf("no request found for attribute %s", result.AttributeName)
		}

		valid, err := VerifyPredicateResult(result, request)
		if err != nil {
			return false, fmt.Errorf("verification failed for %s: %w", result.AttributeName, err)
		}

		if !valid {
			return false, fmt.Errorf("proof for %s is invalid", result.AttributeName)
		}

		result.Verified = true
	}

	return true, nil
}

// =============================================================================
// Helper Functions
// =============================================================================

// convertToInt converts various types to int
func convertToInt(value interface{}) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case int32:
		return int(v), nil
	case uint:
		return int(v), nil
	case uint64:
		return int(v), nil
	case uint32:
		return int(v), nil
	case float64:
		return int(v), nil
	case float32:
		return int(v), nil
	case string:
		i, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("cannot convert string to int: %w", err)
		}
		return i, nil
	case []byte:
		// Try to interpret as big.Int
		bigInt := new(big.Int).SetBytes(v)
		if !bigInt.IsInt64() {
			return 0, fmt.Errorf("byte array too large to convert to int")
		}
		return int(bigInt.Int64()), nil
	case *big.Int:
		if !v.IsInt64() {
			return 0, fmt.Errorf("big.Int too large to convert to int")
		}
		return int(v.Int64()), nil
	default:
		return 0, fmt.Errorf("unsupported type: %T", value)
	}
}

// CreateAgePredicateRequest creates a predicate request for age verification
func CreateAgePredicateRequest(attributeName string, minAge int) PredicateRequest {
	return PredicateRequest{
		AttributeName: attributeName,
		Type:          PredicateAge,
		Parameters: map[string]interface{}{
			"threshold": minAge,
		},
	}
}

// CreateRangePredicateRequest creates a predicate request for range verification
func CreateRangePredicateRequest(attributeName string, min, max int) PredicateRequest {
	return PredicateRequest{
		AttributeName: attributeName,
		Type:          PredicateRange,
		Parameters: map[string]interface{}{
			"min": min,
			"max": max,
		},
	}
}

// CreateSetMembershipPredicateRequest creates a predicate request for set membership
func CreateSetMembershipPredicateRequest(attributeName string, allowedSet []int) PredicateRequest {
	return PredicateRequest{
		AttributeName: attributeName,
		Type:          PredicateSetMembership,
		Parameters: map[string]interface{}{
			"allowedSet": allowedSet,
		},
	}
}
