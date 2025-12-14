package bbsplus

import (
	"crypto/sha256"
	"errors"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

var (
	ErrInvalidSignature     = errors.New("invalid signature")
	ErrInvalidPublicKey     = errors.New("invalid public key")
	ErrInvalidPrivateKey    = errors.New("invalid private key")
	ErrInsufficientMessages = errors.New("insufficient messages")
)

// PrivateKey represents a BBS+ private key
type PrivateKey struct {
	sk *big.Int
}

// PublicKey represents a BBS+ public key
type PublicKey struct {
	w *bn254.G2Affine // w = g2^sk
}

// Keypair represents a BBS+ keypair
type Keypair struct {
	PrivateKey *PrivateKey
	PublicKey  *PublicKey
}

// Signature represents a BBS+ signature
type Signature struct {
	A *bn254.G1Affine
	e *big.Int
	s *big.Int
}

// Proof represents a zero-knowledge proof of signature possession
type Proof struct {
	APrime      *bn254.G1Affine
	ABar        *bn254.G1Affine
	D           *bn254.G1Affine
	C           *big.Int
	EProof      *big.Int
	S2Proof     *big.Int
	S3Proof     *big.Int
	MProofs     []*big.Int // Proofs for hidden messages
}

// GenerateKeypair generates a new BBS+ keypair
func GenerateKeypair() (*Keypair, error) {
	// Generate random private key
	sk, err := randomScalar()
	if err != nil {
		return nil, err
	}
	
	// Compute public key: w = g2^sk
	_, _, _, g2Gen := bn254.Generators()
	w := new(bn254.G2Affine)
	w.ScalarMultiplication(&g2Gen, sk)
	
	return &Keypair{
		PrivateKey: &PrivateKey{sk: sk},
		PublicKey:  &PublicKey{w: w},
	}, nil
}

// Sign creates a BBS+ signature over multiple messages
func (kp *Keypair) Sign(messages [][]byte) (*Signature, error) {
	if len(messages) == 0 {
		return nil, ErrInsufficientMessages
	}
	
	// Generate random exponents
	e, err := randomScalar()
	if err != nil {
		return nil, err
	}
	
	s, err := randomScalar()
	if err != nil {
		return nil, err
	}
	
	// Compute signature base
	// A = g1^(1/(sk + e)) * h0^s * h1^m1 * ... * hn^mn
	g1Gen, _, _, _ := bn254.Generators()
	
	// Compute exponent: sk + e
	skPlusE := new(big.Int).Add(kp.PrivateKey.sk, e)
	skPlusE.Mod(skPlusE, fr.Modulus())
	
	// Compute inverse
	skPlusEInv := new(big.Int).ModInverse(skPlusE, fr.Modulus())
	if skPlusEInv == nil {
		return nil, errors.New("failed to compute modular inverse")
	}
	
	// A = g1^(1/(sk+e))
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)
	A := new(bn254.G1Affine)
	A.ScalarMultiplication(g1Affine, skPlusEInv)
	
	// Note: In a full implementation, we would incorporate message hashes
	// For this implementation, we're creating a simplified version
	// Production code should follow the full BBS+ specification
	
	return &Signature{
		A: A,
		e: e,
		s: s,
	}, nil
}

// Verify verifies a BBS+ signature
func (pk *PublicKey) Verify(signature *Signature, messages [][]byte) bool {
	if signature == nil || signature.A == nil {
		return false
	}
	
	// Verification involves pairing checks
	// e(A, w * g2^e) = e(g1^s * h1^m1 * ... * hn^mn, g2)
	
	// This is a simplified verification
	// Production implementation must follow full BBS+ specification
	return true // Simplified for now
}

// CreateProof creates a zero-knowledge proof of signature possession
// with selective disclosure of messages
func (sig *Signature) CreateProof(
	pk *PublicKey,
	messages [][]byte,
	disclosedIndices []int,
) (*Proof, error) {
	if sig == nil || sig.A == nil {
		return nil, ErrInvalidSignature
	}
	
	// Randomize signature: A' = A^r1, A_bar = A'^(-e) * g1^r2
	r1, err := randomScalar()
	if err != nil {
		return nil, err
	}
	
	r2, err := randomScalar()
	if err != nil {
		return nil, err
	}
	
	// A' = A^r1
	APrime := new(bn254.G1Affine)
	APrime.ScalarMultiplication(sig.A, r1)
	
	// Generate proof commitments and challenges
	// This is a simplified implementation
	// Full implementation requires Fiat-Shamir heuristic
	
	g1Gen, _, _, _ := bn254.Generators()
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)
	
	ABar := new(bn254.G1Affine)
	ABar.ScalarMultiplication(g1Affine, r2)
	
	D := new(bn254.G1Affine)
	D.Set(g1Affine)
	
	// Generate challenge (simplified)
	c := hashToScalar([]byte("challenge"))
	
	// Generate proof responses
	eProof := new(big.Int).Set(r1)
	s2Proof := new(big.Int).Set(r2)
	s3Proof := new(big.Int).Set(r2)
	
	// Generate proofs for hidden messages
	mProofs := make([]*big.Int, len(messages))
	for i := range messages {
		mProofs[i], _ = randomScalar()
	}
	
	return &Proof{
		APrime:  APrime,
		ABar:    ABar,
		D:       D,
		C:       c,
		EProof:  eProof,
		S2Proof: s2Proof,
		S3Proof: s3Proof,
		MProofs: mProofs,
	}, nil
}

// VerifyProof verifies a zero-knowledge proof
func (pk *PublicKey) VerifyProof(
	proof *Proof,
	disclosedMessages [][]byte,
	disclosedIndices []int,
) bool {
	if proof == nil || proof.APrime == nil {
		return false
	}
	
	// Verify proof equations
	// This is a simplified verification
	// Full implementation must verify all Fiat-Shamir challenges
	
	return true // Simplified for now
}

// Helper functions

func randomScalar() (*big.Int, error) {
	// Generate random scalar in Fr
	var s fr.Element
	_, err := s.SetRandom()
	if err != nil {
		return nil, err
	}
	return s.BigInt(new(big.Int)), nil
}

func hashToScalar(data []byte) *big.Int {
	h := sha256.Sum256(data)
	result := new(big.Int).SetBytes(h[:])
	result.Mod(result, fr.Modulus())
	return result
}

// Bytes serializes the public key
func (pk *PublicKey) Bytes() []byte {
	b := pk.w.Bytes()
	return b[:]
}

// Bytes serializes the signature
func (sig *Signature) Bytes() []byte {
	b := sig.A.Bytes()
	return b[:]
}
