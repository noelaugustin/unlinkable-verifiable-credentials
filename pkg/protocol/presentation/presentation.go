package presentation

import (
	"crypto/ecdsa"
	"errors"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/naugustin/unlinkability/pkg/crypto/prf"
	"github.com/naugustin/unlinkability/pkg/policy"
)

var (
	ErrConsentRequired   = errors.New("user consent required but not granted")
	ErrInvalidRequest    = errors.New("invalid presentation request")
	ErrMissingAttribute  = errors.New("requested attribute not found in credential")
	ErrInvalidCredential = errors.New("credential invalid or expired")
)

// Request represents a presentation request from a verifier
type Request struct {
	// VerifierID uniquely identifies the requesting verifier
	VerifierID string
	// RequestedAttributes lists the attributes to be disclosed
	RequestedAttributes []string
	// Predicates defines constraints on attributes (e.g., age >= 18)
	Predicates []policy.Predicate
	// DeduplicationMode specifies the deduplication requirement
	DeduplicationMode policy.DeduplicationMode
	// Challenge is a random value for replay protection
	Challenge []byte
	// Nonce for freshness
	Nonce []byte
	// Purpose describes why the presentation is being requested
	Purpose string
	// Timestamp when the request was created
	Timestamp time.Time
}

// Presentation represents a credential presentation
type Presentation struct {
	// CredentialID references the credential being presented
	CredentialID string
	// CredentialType indicates the type of credential
	CredentialType string
	// DisclosedAttributes contains the revealed attributes
	DisclosedAttributes map[string]*credential.AttributeValue
	// Proof is the BBS+ selective disclosure proof
	Proof *bbsplus.Proof
	// DeduplicationSignal is the optional verifier-scoped pseudonym
	DeduplicationSignal string
	// Mode indicates which presentation mode was used
	Mode policy.DeduplicationMode
	// Challenge from the request (for verification)
	Challenge []byte
	// Timestamp when the presentation was created
	Timestamp time.Time
}

// Generator handles presentation generation
type Generator struct {
	masterSecret string // Holder's master secret for pseudonym generation
}

// NewGenerator creates a new presentation generator
func NewGenerator(masterSecret string) *Generator {
	return &Generator{
		masterSecret: masterSecret,
	}
}

// GeneratePresentation creates a presentation from a credential
func (g *Generator) GeneratePresentation(
	cred *credential.Credential,
	req *Request,
	holderKey *ecdsa.PrivateKey,
	userConsent bool,
) (*Presentation, error) {
	// Validate inputs
	if err := req.Validate(); err != nil {
		return nil, err
	}
	
	if err := cred.Validate(); err != nil {
		return nil, ErrInvalidCredential
	}
	
	// Check consent for deduplication modes
	if req.DeduplicationMode.RequiresConsent() && !userConsent {
		return nil, ErrConsentRequired
	}
	
	// Prepare disclosed attributes
	disclosedAttrs := make(map[string]*credential.AttributeValue)
	disclosedIndices := []int{}
	
	for i, attrName := range req.RequestedAttributes {
		attr, exists := cred.GetAttribute(attrName)
		if !exists {
			return nil, ErrMissingAttribute
		}
		disclosedAttrs[attrName] = attr
		disclosedIndices = append(disclosedIndices, i)
	}
	
	// Generate BBS+ proof with selective disclosure
	messages := cred.GetAllMessages()
	proof, err := cred.IssuerSignature.CreateProof(
		nil, // PublicKey would be provided in real implementation
		messages,
		disclosedIndices,
	)
	if err != nil {
		return nil, err
	}
	
	// Generate deduplication signal if required
	var deduplicationSignal string
	if req.DeduplicationMode != policy.ModeUnlinkable {
		if req.Purpose != "" {
			deduplicationSignal = prf.GeneratePurposeBoundPseudonym(
				g.masterSecret,
				req.VerifierID,
				req.Purpose,
			)
		} else {
			deduplicationSignal = prf.GenerateVerifierPseudonym(
				g.masterSecret,
				req.VerifierID,
			)
		}
	}
	
	return &Presentation{
		CredentialID:        cred.ID,
		CredentialType:      cred.Type,
		DisclosedAttributes: disclosedAttrs,
		Proof:               proof,
		DeduplicationSignal: deduplicationSignal,
		Mode:                req.DeduplicationMode,
		Challenge:           req.Challenge,
		Timestamp:           time.Now(),
	}, nil
}

// Validate checks if the presentation request is valid
func (r *Request) Validate() error {
	if r.VerifierID == "" {
		return errors.New("verifier ID is required")
	}
	if len(r.Challenge) == 0 {
		return errors.New("challenge is required")
	}
	if len(r.RequestedAttributes) == 0 && len(r.Predicates) == 0 {
		return errors.New("must request at least one attribute or predicate")
	}
	if r.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}

// IsExpired checks if the request has expired (e.g., challenge too old)
func (r *Request) IsExpired(maxAge time.Duration) bool {
	return time.Since(r.Timestamp) > maxAge
}

// RequiresConsent returns true if user consent is needed
func (r *Request) RequiresConsent() bool {
	return r.DeduplicationMode.RequiresConsent()
}

// GetConsentMessage returns a message to show the user
func (r *Request) GetConsentMessage() string {
	policy := &policy.Policy{
		VerifierID:        r.VerifierID,
		DeduplicationMode: r.DeduplicationMode,
	}
	return policy.GetUserConsentMessage()
}
