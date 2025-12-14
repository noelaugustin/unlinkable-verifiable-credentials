package zkp

import (
	"fmt"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// AgeCircuit proves that age >= threshold without revealing actual age
type AgeCircuit struct {
	Age       frontend.Variable `gnark:",secret"` // Private: actual age
	Threshold frontend.Variable `gnark:",public"` // Public: minimum age requirement
	IsValid   frontend.Variable `gnark:",public"` // Public: 1 if age >= threshold, 0 otherwise
}

// Define declares the circuit constraints
func (circuit *AgeCircuit) Define(api frontend.API) error {
	// Check if age >= threshold
	// api.Cmp returns: 1 if x > y, -1 if x < y, 0 if x == y
	// We want: 1 if age >= threshold, 0 otherwise

	// Compare threshold with age
	cmpResult := api.Cmp(circuit.Threshold, circuit.Age) // 1 if threshold > age, -1 if threshold < age, 0 if equal

	// If cmpResult == 1, then threshold > age, so age is NOT valid (return 0)
	// If cmpResult <= 0, then age >= threshold, so age IS valid (return 1)
	// We can use: isValid = (cmpResult <= 0) ? 1 : 0
	// Which is equivalent to: isValid = 1 - IsZero(cmpResult - 1)
	// But simpler: check if cmpResult is not 1

	isThresholdGreater := api.IsZero(api.Sub(cmpResult, 1)) // 1 if cmpResult == 1, 0 otherwise
	ageValid := api.Sub(1, isThresholdGreater)              // 0 if threshold > age, 1 otherwise

	api.AssertIsEqual(circuit.IsValid, ageValid)

	return nil
}

// AgeProof represents a zero-knowledge proof of age
type AgeProof struct {
	Proof        groth16.Proof
	VerifyingKey groth16.VerifyingKey
}

// GenerateAgeProof creates a ZK proof that age >= threshold
func GenerateAgeProof(age int, threshold int) (*AgeProof, error) {
	// Create circuit
	var circuit AgeCircuit

	// Compile circuit
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &circuit)
	if err != nil {
		return nil, err
	}

	// Generate proving and verifying keys (in production, these should be pre-generated)
	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		return nil, err
	}

	// Create witness
	assignment := AgeCircuit{
		Age:       age,
		Threshold: threshold,
		IsValid:   boolToInt(age >= threshold),
	}

	witness, err := frontend.NewWitness(&assignment, ecc.BN254.ScalarField())
	if err != nil {
		return nil, err
	}

	// Generate proof
	proof, err := groth16.Prove(ccs, pk, witness)
	if err != nil {
		return nil, err
	}

	return &AgeProof{
		Proof:        proof,
		VerifyingKey: vk,
	}, nil
}

// VerifyAgeProof verifies a ZK proof that age >= threshold
func VerifyAgeProof(proof *AgeProof, threshold int) (bool, error) {
	// Create public witness
	publicAssignment := AgeCircuit{
		Threshold: threshold,
		IsValid:   1, // Expecting proof that condition is satisfied
	}

	publicWitness, err := frontend.NewWitness(&publicAssignment, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		return false, err
	}

	// Verify proof
	err = groth16.Verify(proof.Proof, proof.VerifyingKey, publicWitness)
	return err == nil, err
}

// Helper function to convert bool to int
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// =============================================================================
// Range Circuit
// =============================================================================

// RangeCircuit proves that min <= value <= max without revealing the value
type RangeCircuit struct {
	Value   frontend.Variable `gnark:",secret"` // Private: actual value
	Min     frontend.Variable `gnark:",public"` // Public: minimum allowed value
	Max     frontend.Variable `gnark:",public"` // Public: maximum allowed value
	IsValid frontend.Variable `gnark:",public"` // Public: 1 if in range, 0 otherwise
}

// Define declares the circuit constraints for range proof
func (circuit *RangeCircuit) Define(api frontend.API) error {
	// Check if min <= value <= max
	// This is equivalent to: (value >= min) AND (value <= max)

	// Check value >= min (same logic as age circuit)
	minCmpResult := api.Cmp(circuit.Min, circuit.Value) // 1 if min > value, -1 if min < value, 0 if equal
	isMinGreater := api.IsZero(api.Sub(minCmpResult, 1))
	valueGeMin := api.Sub(1, isMinGreater) // 1 if value >= min, 0 otherwise

	// Check value <= max (equivalent to max >= value)
	maxCmpResult := api.Cmp(circuit.Max, circuit.Value) // 1 if max > value, -1 if max < value, 0 if equal
	isMaxLess := api.IsZero(api.Add(maxCmpResult, 1))   // 1 if max < value, 0 otherwise
	valueLeMax := api.Sub(1, isMaxLess)                 // 1 if value <= max, 0 otherwise

	// Both conditions must be true
	inRange := api.Mul(valueGeMin, valueLeMax) // 1 only if both are 1

	api.AssertIsEqual(circuit.IsValid, inRange)

	return nil
}

// RangeProof represents a zero-knowledge proof that a value is in range
type RangeProof struct {
	Proof        groth16.Proof
	VerifyingKey groth16.VerifyingKey
}

// GenerateRangeProof creates a ZK proof that min <= value <= max
func GenerateRangeProof(value, min, max int) (*RangeProof, error) {
	// Create circuit
	var circuit RangeCircuit

	// Compile circuit
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &circuit)
	if err != nil {
		return nil, err
	}

	// Run setup
	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		return nil, err
	}

	// Create witness
	assignment := RangeCircuit{
		Value:   value,
		Min:     min,
		Max:     max,
		IsValid: boolToInt(value >= min && value <= max),
	}

	witness, err := frontend.NewWitness(&assignment, ecc.BN254.ScalarField())
	if err != nil {
		return nil, err
	}

	// Generate proof
	proof, err := groth16.Prove(ccs, pk, witness)
	if err != nil {
		return nil, err
	}

	return &RangeProof{
		Proof:        proof,
		VerifyingKey: vk,
	}, nil
}

// VerifyRangeProof verifies a range proof
func VerifyRangeProof(proof *RangeProof, min, max int) (bool, error) {
	// Create public witness (only public inputs)
	publicAssignment := RangeCircuit{
		Min:     min,
		Max:     max,
		IsValid: 1, // Claimed to be valid
	}

	publicWitness, err := frontend.NewWitness(&publicAssignment, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		return false, err
	}

	// Verify proof
	err = groth16.Verify(proof.Proof, proof.VerifyingKey, publicWitness)
	return err == nil, err
}

// =============================================================================
// Set Membership Circuit
// =============================================================================

// SetMembershipCircuit proves that value is in a set without revealing which element
// Uses a fixed-size array approach for gnark compatibility
// Maximum set size is 10 elements (can be increased if needed)
const MaxSetSize = 10

type SetMembershipCircuit struct {
	Value      frontend.Variable             `gnark:",secret"` // Private: actual value
	SetMembers [MaxSetSize]frontend.Variable `gnark:",public"` // Public: allowed values (fixed size)
	SetSize    frontend.Variable             `gnark:",public"` // Public: actual number of elements used
	IsValid    frontend.Variable             `gnark:",public"` // Public: 1 if in set, 0 otherwise
}

// Define declares the circuit constraints for set membership
func (circuit *SetMembershipCircuit) Define(api frontend.API) error {
	// Check if value matches any of the set members
	// We use a flag that gets set to 1 if any match is found

	matchFound := frontend.Variable(0)

	// For each set member, check if it equals the value
	// We only check up to SetSize elements
	for i := 0; i < MaxSetSize; i++ {
		// Check if this index is within the actual set size
		indexInRange := api.Cmp(frontend.Variable(i), circuit.SetSize) // returns -1 if i < SetSize
		isIndexValid := api.IsZero(api.Add(indexInRange, 1))           // 1 if i < SetSize, 0 otherwise

		// Check if value equals this set member
		diff := api.Sub(circuit.Value, circuit.SetMembers[i])
		isMatch := api.IsZero(diff) // 1 if equal, 0 otherwise

		// Only count this match if the index is valid
		validMatch := api.Mul(isIndexValid, isMatch)

		// Accumulate matches (if any match found, matchFound becomes 1)
		matchFound = api.Add(matchFound, validMatch)
	}

	// IsValid should be 1 if at least one match was found
	// We need to normalize matchFound to 0 or 1
	hasMatch := api.IsZero(api.IsZero(matchFound)) // 1 if matchFound > 0, 0 otherwise

	api.AssertIsEqual(circuit.IsValid, hasMatch)

	return nil
}

// SetMembershipProof represents a zero-knowledge proof of set membership
type SetMembershipProof struct {
	Proof        groth16.Proof
	VerifyingKey groth16.VerifyingKey
	SetSize      int
}

// GenerateSetMembershipProof creates a ZK proof that value is in allowedSet
func GenerateSetMembershipProof(value int, allowedSet []int) (*SetMembershipProof, error) {
	if len(allowedSet) == 0 {
		return nil, fmt.Errorf("allowed set cannot be empty")
	}

	if len(allowedSet) > MaxSetSize {
		return nil, fmt.Errorf("set size %d exceeds maximum %d", len(allowedSet), MaxSetSize)
	}

	// Create circuit
	var circuit SetMembershipCircuit

	// Compile circuit
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &circuit)
	if err != nil {
		return nil, err
	}

	// Run setup
	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		return nil, err
	}

	// Check if value is in set
	inSet := false
	for _, v := range allowedSet {
		if value == v {
			inSet = true
			break
		}
	}

	// Create witness with fixed-size array
	var setMembers [MaxSetSize]frontend.Variable
	for i := 0; i < MaxSetSize; i++ {
		if i < len(allowedSet) {
			setMembers[i] = allowedSet[i]
		} else {
			setMembers[i] = 0 // Pad with zeros
		}
	}

	assignment := SetMembershipCircuit{
		Value:      value,
		SetSize:    len(allowedSet),
		SetMembers: setMembers,
		IsValid:    boolToInt(inSet),
	}

	witness, err := frontend.NewWitness(&assignment, ecc.BN254.ScalarField())
	if err != nil {
		return nil, err
	}

	// Generate proof
	proof, err := groth16.Prove(ccs, pk, witness)
	if err != nil {
		return nil, err
	}

	return &SetMembershipProof{
		Proof:        proof,
		VerifyingKey: vk,
		SetSize:      len(allowedSet),
	}, nil
}

// VerifySetMembershipProof verifies a set membership proof
func VerifySetMembershipProof(proof *SetMembershipProof, allowedSet []int) (bool, error) {
	if len(allowedSet) != proof.SetSize {
		return false, fmt.Errorf("set size mismatch: expected %d, got %d", proof.SetSize, len(allowedSet))
	}

	if len(allowedSet) > MaxSetSize {
		return false, fmt.Errorf("set size %d exceeds maximum %d", len(allowedSet), MaxSetSize)
	}

	// Create public witness with fixed-size array
	var setMembers [MaxSetSize]frontend.Variable
	for i := 0; i < MaxSetSize; i++ {
		if i < len(allowedSet) {
			setMembers[i] = allowedSet[i]
		} else {
			setMembers[i] = 0 // Pad with zeros
		}
	}

	publicAssignment := SetMembershipCircuit{
		SetSize:    len(allowedSet),
		SetMembers: setMembers,
		IsValid:    1, // Claimed to be valid
	}

	publicWitness, err := frontend.NewWitness(&publicAssignment, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		return false, err
	}

	// Verify proof
	err = groth16.Verify(proof.Proof, proof.VerifyingKey, publicWitness)
	return err == nil, err
}

// =============================================================================
// Predicate Types and Generic Interface
// =============================================================================

// PredicateType defines the type of predicate proof
type PredicateType int

const (
	PredicateAge PredicateType = iota
	PredicateRange
	PredicateSetMembership
)

// PredicateProof wraps different types of ZK proofs
type PredicateProof struct {
	Type  PredicateType
	Proof interface{} // Can be *AgeProof or other proof types
}

// GeneratePredicateProof is a convenience function for generating various predicate proofs
func GeneratePredicateProof(predicateType PredicateType, value *big.Int, params map[string]interface{}) (*PredicateProof, error) {
	switch predicateType {
	case PredicateAge:
		threshold := params["threshold"].(int)
		proof, err := GenerateAgeProof(int(value.Int64()), threshold)
		if err != nil {
			return nil, err
		}
		return &PredicateProof{
			Type:  PredicateAge,
			Proof: proof,
		}, nil

	case PredicateRange:
		min := params["min"].(int)
		max := params["max"].(int)
		proof, err := GenerateRangeProof(int(value.Int64()), min, max)
		if err != nil {
			return nil, err
		}
		return &PredicateProof{
			Type:  PredicateRange,
			Proof: proof,
		}, nil

	case PredicateSetMembership:
		allowedSet := params["allowedSet"].([]int)
		proof, err := GenerateSetMembershipProof(int(value.Int64()), allowedSet)
		if err != nil {
			return nil, err
		}
		return &PredicateProof{
			Type:  PredicateSetMembership,
			Proof: proof,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported predicate type: %d", predicateType)
	}
}
