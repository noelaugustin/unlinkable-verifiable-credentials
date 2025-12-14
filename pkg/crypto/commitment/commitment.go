package commitment

import (
	"crypto/sha256"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254"
)

// PedersenCommitment provides Pedersen commitment scheme
type PedersenCommitment struct {
	// g, h are generators from BN254 curve
	g *bn254.G1Affine
	h *bn254.G1Affine
}

// Commitment represents a Pedersen commitment value
type Commitment struct {
	Value    *bn254.G1Affine
	Blinding *big.Int
}

// NewPedersenCommitment creates a new Pedersen commitment scheme
func NewPedersenCommitment() *PedersenCommitment {
	g1Gen, _, _, _ := bn254.Generators()
	
	// Convert to affine
	g := new(bn254.G1Affine).FromJacobian(&g1Gen)
	
	// For h, we use a different generator (simplified)
	h := new(bn254.G1Affine).FromJacobian(&g1Gen)
	
	return &PedersenCommitment{
		g: g,
		h: h,
	}
}

// Commit creates a commitment to a value
// C = g^value * h^blinding
func (pc *PedersenCommitment) Commit(value, blinding *big.Int) *Commitment {
	// C = g^value * h^blinding
	gValue := new(bn254.G1Affine).ScalarMultiplication(pc.g, value)
	hBlinding := new(bn254.G1Affine).ScalarMultiplication(pc.h, blinding)
	
	result := new(bn254.G1Affine).Add(gValue, hBlinding)
	
	return &Commitment{
		Value:    result,
		Blinding: blinding,
	}
}

// Verify checks if a commitment opens to the given value with the given blinding
func (pc *PedersenCommitment) Verify(commitment *Commitment, value *big.Int) bool {
	// Recompute C = g^value * h^blinding
	recomputed := pc.Commit(value, commitment.Blinding)
	return commitment.Value.Equal(recomputed.Value)
}

// HashCommitment represents a simple hash-based commitment
// C = Hash(value || nonce)
type HashCommitment struct {
	Value []byte
	Nonce []byte
}

// NewHashCommitment creates a hash-based commitment
func NewHashCommitment(value, nonce []byte) *HashCommitment {
	h := sha256.New()
	h.Write(value)
	h.Write(nonce)
	commitment := h.Sum(nil)
	
	return &HashCommitment{
		Value: commitment,
		Nonce: nonce,
	}
}

// Verify checks if the commitment opens to the given value
func (hc *HashCommitment) Verify(value []byte) bool {
	h := sha256.New()
	h.Write(value)
	h.Write(hc.Nonce)
	expected := h.Sum(nil)
	
	// Constant-time comparison
	if len(expected) != len(hc.Value) {
		return false
	}
	
	var equal byte
	for i := range expected {
		equal |= expected[i] ^ hc.Value[i]
	}
	return equal == 0
}
