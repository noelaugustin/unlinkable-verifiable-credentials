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
	w          *bn254.G2Affine   // w = g2^sk
	generators []*bn254.G1Affine // h0, h1, ..., hn for message commitments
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
	APrime  *bn254.G1Affine
	ABar    *bn254.G1Affine
	D       *bn254.G1Affine
	C       *big.Int
	EProof  *big.Int
	S2Proof *big.Int
	S3Proof *big.Int
	MProofs []*big.Int // Proofs for hidden messages
}

// GenerateKeypair generates a new BBS+ keypair with support for n messages
func GenerateKeypair() (*Keypair, error) {
	return GenerateKeypairWithMessageCount(10) // Default support for 10 messages
}

// GenerateKeypairWithMessageCount generates a BBS+ keypair supporting up to maxMessages
func GenerateKeypairWithMessageCount(maxMessages int) (*Keypair, error) {
	// Generate random private key
	sk, err := randomScalar()
	if err != nil {
		return nil, err
	}

	// Compute public key: w = g2^sk
	_, _, _, g2Gen := bn254.Generators()
	w := new(bn254.G2Affine)
	w.ScalarMultiplication(&g2Gen, sk)

	// Generate message generators h0, h1, ..., hn
	// In production, these should be generated deterministically from a seed
	generators := make([]*bn254.G1Affine, maxMessages+1) // +1 for h0 (blinding)
	g1Gen, _, _, _ := bn254.Generators()
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)

	for i := 0; i <= maxMessages; i++ {
		// Use domain separation for each generator
		seed := sha256.Sum256([]byte("BBS+ generator " + string(rune(i))))
		scalar := new(big.Int).SetBytes(seed[:])
		scalar.Mod(scalar, fr.Modulus())

		generators[i] = new(bn254.G1Affine)
		generators[i].ScalarMultiplication(g1Affine, scalar)
	}

	return &Keypair{
		PrivateKey: &PrivateKey{sk: sk},
		PublicKey:  &PublicKey{w: w, generators: generators},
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
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)

	// Check we have enough generators
	if len(messages) > len(kp.PublicKey.generators)-1 {
		return nil, errors.New("too many messages for this keypair")
	}

	// Compute B = h0^s * h1^m1 * ... * hn^mn
	B := new(bn254.G1Affine)
	B.ScalarMultiplication(kp.PublicKey.generators[0], s)

	for i, msg := range messages {
		// Hash message to scalar
		msgScalar := hashToScalar(msg)

		// Compute h_i^m_i
		term := new(bn254.G1Affine)
		term.ScalarMultiplication(kp.PublicKey.generators[i+1], msgScalar)

		// Add to B
		B.Add(B, term)
	}

	// Compute exponent: sk + e
	skPlusE := new(big.Int).Add(kp.PrivateKey.sk, e)
	skPlusE.Mod(skPlusE, fr.Modulus())

	// Compute inverse
	skPlusEInv := new(big.Int).ModInverse(skPlusE, fr.Modulus())
	if skPlusEInv == nil {
		return nil, errors.New("failed to compute modular inverse")
	}

	// A = (g1 * B)^(1/(sk+e))
	A := new(bn254.G1Affine)
	A.Add(g1Affine, B)
	A.ScalarMultiplication(A, skPlusEInv)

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

	if len(messages) > len(pk.generators)-1 {
		return false
	}

	// Compute B = h0^s * h1^m1 * ... * hn^mn
	B := new(bn254.G1Affine)
	B.ScalarMultiplication(pk.generators[0], signature.s)

	for i, msg := range messages {
		msgScalar := hashToScalar(msg)
		term := new(bn254.G1Affine)
		term.ScalarMultiplication(pk.generators[i+1], msgScalar)
		B.Add(B, term)
	}

	// Compute g1 * B
	g1Gen, _, _, _ := bn254.Generators()
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)
	g1PlusB := new(bn254.G1Affine)
	g1PlusB.Add(g1Affine, B)

	// Compute w * g2^e
	_, _, _, g2Gen := bn254.Generators()
	g2e := new(bn254.G2Affine)
	g2e.ScalarMultiplication(&g2Gen, signature.e)
	wPlusG2e := new(bn254.G2Affine)
	wPlusG2e.Add(pk.w, g2e)

	// Verify: e(A, w * g2^e) = e(g1 * B, g2)
	// Using Miller loop for pairing
	leftPairing, err := bn254.Pair([]bn254.G1Affine{*signature.A}, []bn254.G2Affine{*wPlusG2e})
	if err != nil {
		return false
	}

	rightPairing, err := bn254.Pair([]bn254.G1Affine{*g1PlusB}, []bn254.G2Affine{g2Gen})
	if err != nil {
		return false
	}

	return leftPairing.Equal(&rightPairing)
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

	if len(messages) > len(pk.generators)-1 {
		return nil, errors.New("too many messages for this keypair")
	}

	// Create set of disclosed indices for quick lookup
	disclosed := make(map[int]bool)
	for _, idx := range disclosedIndices {
		disclosed[idx] = true
	}

	// Randomize signature: A' = A^r1
	r1, err := randomScalar()
	if err != nil {
		return nil, err
	}

	APrime := new(bn254.G1Affine)
	APrime.ScalarMultiplication(sig.A, r1)

	// Compute ABar = A'^(-e) * h0^r2
	r2, err := randomScalar()
	if err != nil {
		return nil, err
	}

	// A'^(-e)
	negE := new(big.Int).Neg(sig.e)
	negE.Mod(negE, fr.Modulus())
	ABar := new(bn254.G1Affine)
	ABar.ScalarMultiplication(APrime, negE)

	// h0^r2
	h0r2 := new(bn254.G1Affine)
	h0r2.ScalarMultiplication(pk.generators[0], r2)
	ABar.Add(ABar, h0r2)

	// Add hidden messages: h_i^(-m_i)
	for i, msg := range messages {
		if !disclosed[i] {
			msgScalar := hashToScalar(msg)
			negMsg := new(big.Int).Neg(msgScalar)
			negMsg.Mod(negMsg, fr.Modulus())

			term := new(bn254.G1Affine)
			term.ScalarMultiplication(pk.generators[i+1], negMsg)
			ABar.Add(ABar, term)
		}
	}

	// Generate random values for hidden attributes
	hiddenRandoms := make(map[int]*big.Int)
	for i := range messages {
		if !disclosed[i] {
			r, err := randomScalar()
			if err != nil {
				return nil, err
			}
			hiddenRandoms[i] = r
		}
	}

	// Commitment phase: D = h0^r3 + sum(h_i^r_i for hidden i)
	r3, err := randomScalar()
	if err != nil {
		return nil, err
	}

	D := new(bn254.G1Affine)
	D.ScalarMultiplication(pk.generators[0], r3)

	for i, r := range hiddenRandoms {
		term := new(bn254.G1Affine)
		term.ScalarMultiplication(pk.generators[i+1], r)
		D.Add(D, term)
	}

	// Fiat-Shamir challenge
	c := computeChallenge(APrime, ABar, D, disclosedIndices, messages)

	// Response phase
	// s = r2 - c * s (original s from signature)
	s2Proof := new(big.Int).Mul(c, sig.s)
	s2Proof.Sub(r2, s2Proof)
	s2Proof.Mod(s2Proof, fr.Modulus())

	// For each hidden message: proof = r_i - c * m_i
	mProofs := make([]*big.Int, len(messages))
	for i, msg := range messages {
		if !disclosed[i] {
			msgScalar := hashToScalar(msg)
			proof := new(big.Int).Mul(c, msgScalar)
			proof.Sub(hiddenRandoms[i], proof)
			proof.Mod(proof, fr.Modulus())
			mProofs[i] = proof
		}
	}

	return &Proof{
		APrime:  APrime,
		ABar:    ABar,
		D:       D,
		C:       c,
		S2Proof: s2Proof,
		MProofs: mProofs,
	}, nil
}

// computeChallenge generates Fiat-Shamir challenge
func computeChallenge(APrime, ABar, D *bn254.G1Affine, disclosedIndices []int, messages [][]byte) *big.Int {
	h := sha256.New()

	aPrimeBytes := APrime.Bytes()
	h.Write(aPrimeBytes[:])
	aBarBytes := ABar.Bytes()
	h.Write(aBarBytes[:])
	dBytes := D.Bytes()
	h.Write(dBytes[:])

	// Include disclosed messages and indices
	for _, idx := range disclosedIndices {
		h.Write([]byte{byte(idx)})
		if idx < len(messages) {
			h.Write(messages[idx])
		}
	}

	return hashToScalar(h.Sum(nil))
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

	// Create disclosed set
	disclosed := make(map[int]bool)
	disclosedMsgs := make(map[int][]byte)
	for i, idx := range disclosedIndices {
		disclosed[idx] = true
		if i < len(disclosedMessages) {
			disclosedMsgs[idx] = disclosedMessages[i]
		}
	}

	// Recompute D using challenge and proofs
	// D' = h0^s2Proof * ABar^c + sum(h_i^mProof_i * g_i^c*m_i for disclosed)
	D := new(bn254.G1Affine)

	// h0^s2Proof
	h0s2 := new(bn254.G1Affine)
	h0s2.ScalarMultiplication(pk.generators[0], proof.S2Proof)
	D.Add(D, h0s2)

	// ABar^c
	ABarC := new(bn254.G1Affine)
	ABarC.ScalarMultiplication(proof.ABar, proof.C)
	D.Add(D, ABarC)

	// For hidden messages: h_i^mProof_i
	for i, mProof := range proof.MProofs {
		if mProof != nil && !disclosed[i] {
			term := new(bn254.G1Affine)
			term.ScalarMultiplication(pk.generators[i+1], mProof)
			D.Add(D, term)
		}
	}

	// For disclosed messages: h_i^(c * m_i)
	for idx, msg := range disclosedMsgs {
		msgScalar := hashToScalar(msg)
		cMsg := new(big.Int).Mul(proof.C, msgScalar)
		cMsg.Mod(cMsg, fr.Modulus())

		term := new(bn254.G1Affine)
		term.ScalarMultiplication(pk.generators[idx+1], cMsg)
		D.Add(D, term)
	}

	// Recompute challenge
	cPrime := computeChallenge(proof.APrime, proof.ABar, D, disclosedIndices, disclosedMessages)

	// Verify challenge matches
	if proof.C.Cmp(cPrime) != 0 {
		return false
	}

	// Verify pairing equation: e(A', w) = e(ABar, g2)
	_, _, _, g2Gen := bn254.Generators()

	leftPairing, err := bn254.Pair([]bn254.G1Affine{*proof.APrime}, []bn254.G2Affine{*pk.w})
	if err != nil {
		return false
	}

	// Compute g1 for right side
	g1Gen, _, _, _ := bn254.Generators()
	g1Affine := new(bn254.G1Affine).FromJacobian(&g1Gen)

	// Add disclosed messages to ABar
	ABarPlusDisclosed := new(bn254.G1Affine)
	ABarPlusDisclosed.Set(proof.ABar)
	ABarPlusDisclosed.Add(ABarPlusDisclosed, g1Affine)

	rightPairing, err := bn254.Pair([]bn254.G1Affine{*ABarPlusDisclosed}, []bn254.G2Affine{g2Gen})
	if err != nil {
		return false
	}

	return leftPairing.Equal(&rightPairing)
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
