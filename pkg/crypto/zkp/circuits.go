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
	ageValid := api.Sub(1, isThresholdGreater)               // 0 if threshold > age, 1 otherwise
	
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

		// Add cases for other predicate types
	default:
		return nil, fmt.Errorf("unsupported predicate type: %d", predicateType)
	}
}
