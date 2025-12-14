package verifier

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
)

var (
	ErrInvalidChallenge        = errors.New("invalid or expired challenge")
	ErrInvalidPresentation     = errors.New("presentation verification failed")
	ErrProofVerificationFailed = errors.New("BBS+ proof verification failed")
	ErrDuplicatePresentation   = errors.New("duplicate presentation detected")
	ErrMissingAttribute        = errors.New("required attribute not disclosed")
	ErrPredicateNotSatisfied   = errors.New("predicate constraint not satisfied")
)

// Service handles presentation verification
type Service struct {
	verifierID       string
	challenges       map[string]*Challenge // challenge -> Challenge info
	deduplicationDB  map[string]time.Time  // dedup signal -> last seen time
	mu               sync.RWMutex
	challengeTimeout time.Duration
}

// Challenge represents a verification challenge
type Challenge struct {
	ID                string
	Value             []byte
	VerifierID        string
	RequestedAttrs    []string
	Predicates        []policy.Predicate
	DeduplicationMode policy.DeduplicationMode
	Purpose           string
	CreatedAt         time.Time
	ExpiresAt         time.Time
}

// PresentationRequest is the input for requesting a challenge
type PresentationRequest struct {
	RequiredAttributes []string           `json:"required_attributes"`
	Predicates         []policy.Predicate `json:"predicates,omitempty"`
	DeduplicationMode  string             `json:"deduplication_mode,omitempty"`
	Purpose            string             `json:"purpose,omitempty"`
}

// ChallengeResponse is returned when a challenge is created
type ChallengeResponse struct {
	ChallengeID       string                   `json:"challenge_id"`
	Challenge         string                   `json:"challenge"`
	VerifierID        string                   `json:"verifier_id"`
	DeduplicationMode policy.DeduplicationMode `json:"deduplication_mode"`
	ExpiresAt         time.Time                `json:"expires_at"`
}

// VerificationRequest contains the presentation to verify
type VerificationRequest struct {
	ChallengeID     string                     `json:"challenge_id"`
	Presentation    *presentation.Presentation `json:"presentation"`
	IssuerPublicKey *bbsplus.PublicKey         `json:"issuer_public_key"`
}

// VerificationResponse contains the verification result
type VerificationResponse struct {
	Valid               bool                   `json:"valid"`
	CredentialType      string                 `json:"credential_type,omitempty"`
	DisclosedAttributes map[string]interface{} `json:"disclosed_attributes,omitempty"`
	DeduplicationSignal string                 `json:"deduplication_signal,omitempty"`
	IsNewUser           bool                   `json:"is_new_user,omitempty"`
	Errors              []string               `json:"errors,omitempty"`
}

// NewService creates a new verifier service
func NewService(verifierID string, challengeTimeout time.Duration) *Service {
	if challengeTimeout == 0 {
		challengeTimeout = 5 * time.Minute // Default 5 minute timeout
	}

	return &Service{
		verifierID:       verifierID,
		challenges:       make(map[string]*Challenge),
		deduplicationDB:  make(map[string]time.Time),
		challengeTimeout: challengeTimeout,
	}
}

// CreateChallenge generates a new challenge for presentation request
func (s *Service) CreateChallenge(req *PresentationRequest) (*ChallengeResponse, error) {
	// Validate request
	if err := s.validatePresentationRequest(req); err != nil {
		return nil, err
	}

	// Parse deduplication mode
	dedupMode, err := policy.ParseDeduplicationMode(req.DeduplicationMode)
	if err != nil {
		dedupMode = policy.ModeUnlinkable // Default to unlinkable
	}

	// Generate random challenge
	challengeBytes := make([]byte, 32)
	if _, err := rand.Read(challengeBytes); err != nil {
		return nil, fmt.Errorf("failed to generate challenge: %w", err)
	}

	// Generate challenge ID
	challengeID := generateChallengeID()

	// Create challenge record
	challenge := &Challenge{
		ID:                challengeID,
		Value:             challengeBytes,
		VerifierID:        s.verifierID,
		RequestedAttrs:    req.RequiredAttributes,
		Predicates:        req.Predicates,
		DeduplicationMode: dedupMode,
		Purpose:           req.Purpose,
		CreatedAt:         time.Now(),
		ExpiresAt:         time.Now().Add(s.challengeTimeout),
	}

	// Store challenge
	s.mu.Lock()
	s.challenges[challengeID] = challenge
	s.mu.Unlock()

	// Clean up expired challenges
	go s.cleanupExpiredChallenges()

	return &ChallengeResponse{
		ChallengeID:       challengeID,
		Challenge:         hex.EncodeToString(challengeBytes),
		VerifierID:        s.verifierID,
		DeduplicationMode: dedupMode,
		ExpiresAt:         challenge.ExpiresAt,
	}, nil
}

// VerifyPresentation verifies a presentation against a challenge
func (s *Service) VerifyPresentation(req *VerificationRequest) (*VerificationResponse, error) {
	// Get challenge
	s.mu.RLock()
	challenge, exists := s.challenges[req.ChallengeID]
	s.mu.RUnlock()

	if !exists {
		return &VerificationResponse{
			Valid:  false,
			Errors: []string{"challenge not found or expired"},
		}, ErrInvalidChallenge
	}

	// Check if challenge is expired
	if time.Now().After(challenge.ExpiresAt) {
		return &VerificationResponse{
			Valid:  false,
			Errors: []string{"challenge expired"},
		}, ErrInvalidChallenge
	}

	// Validate presentation
	errors := []string{}

	// 1. Verify challenge matches
	if !bytesEqual(req.Presentation.Challenge, challenge.Value) {
		errors = append(errors, "challenge mismatch")
	}

	// 2. Verify all required attributes are disclosed
	for _, attrName := range challenge.RequestedAttrs {
		if _, exists := req.Presentation.DisclosedAttributes[attrName]; !exists {
			errors = append(errors, fmt.Sprintf("required attribute '%s' not disclosed", attrName))
		}
	}

	// 3. Verify BBS+ proof
	if req.IssuerPublicKey == nil {
		errors = append(errors, "issuer public key required")
	} else {
		// Extract disclosed messages and indices from presentation
		disclosedMessages := make([][]byte, 0)
		disclosedIndices := make([]int, 0)

		for _, attrName := range challenge.RequestedAttrs {
			if attr, exists := req.Presentation.DisclosedAttributes[attrName]; exists {
				// Convert attribute value to bytes
				valueBytes, err := attributeValueToBytes(attr.Value)
				if err != nil {
					errors = append(errors, fmt.Sprintf("failed to convert attribute '%s': %v", attrName, err))
					continue
				}
				disclosedMessages = append(disclosedMessages, valueBytes)

				// Get the actual message index from the presentation
				if idx, ok := req.Presentation.DisclosedIndices[attrName]; ok {
					disclosedIndices = append(disclosedIndices, idx)
				} else {
					errors = append(errors, fmt.Sprintf("disclosed index not found for attribute '%s'", attrName))
				}
			}
		}

		// Verify the proof
		valid := req.IssuerPublicKey.VerifyProof(
			req.Presentation.Proof,
			disclosedMessages,
			disclosedIndices,
		)

		if !valid {
			errors = append(errors, "BBS+ proof verification failed")
		}
	}

	// 4. Check deduplication signal if required
	isNewUser := false
	if challenge.DeduplicationMode != policy.ModeUnlinkable {
		if req.Presentation.DeduplicationSignal == "" {
			if challenge.DeduplicationMode == policy.ModeRequiredDedup {
				errors = append(errors, "deduplication signal required but not provided")
			}
		} else {
			// Check if we've seen this signal before
			isNewUser = s.checkDeduplication(req.Presentation.DeduplicationSignal)
		}
	}

	// 5. Verify predicates (TODO: integrate with ZKP verification)
	if len(challenge.Predicates) > 0 {
		// For now, just validate that predicates were provided
		// Full ZKP verification would be added here
		errors = append(errors, "predicate verification not yet implemented")
	}

	valid := len(errors) == 0

	// If valid, invalidate the challenge
	if valid {
		s.mu.Lock()
		delete(s.challenges, req.ChallengeID)
		s.mu.Unlock()
	}

	// Convert disclosed attributes to simple map
	disclosedAttrs := make(map[string]interface{})
	for name, attr := range req.Presentation.DisclosedAttributes {
		disclosedAttrs[name] = attr.Value
	}

	return &VerificationResponse{
		Valid:               valid,
		CredentialType:      req.Presentation.CredentialType,
		DisclosedAttributes: disclosedAttrs,
		DeduplicationSignal: req.Presentation.DeduplicationSignal,
		IsNewUser:           isNewUser,
		Errors:              errors,
	}, nil
}

// GetVerifierID returns the verifier's ID
func (s *Service) GetVerifierID() string {
	return s.verifierID
}

// validatePresentationRequest validates the presentation request
func (s *Service) validatePresentationRequest(req *PresentationRequest) error {
	if len(req.RequiredAttributes) == 0 && len(req.Predicates) == 0 {
		return errors.New("must request at least one attribute or predicate")
	}
	return nil
}

// checkDeduplication checks if a deduplication signal has been seen before
func (s *Service) checkDeduplication(signal string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, seen := s.deduplicationDB[signal]
	s.deduplicationDB[signal] = time.Now()

	return !seen // Returns true if this is a new user
}

// cleanupExpiredChallenges removes expired challenges
func (s *Service) cleanupExpiredChallenges() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, challenge := range s.challenges {
		if now.After(challenge.ExpiresAt) {
			delete(s.challenges, id)
		}
	}
}

// Helper functions

func generateChallengeID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func attributeValueToBytes(value interface{}) ([]byte, error) {
	switch v := value.(type) {
	case string:
		return []byte(v), nil
	case []byte:
		return v, nil
	case int:
		return []byte(fmt.Sprintf("%d", v)), nil
	case int64:
		return []byte(fmt.Sprintf("%d", v)), nil
	case float64:
		// Check if it's actually an integer
		if v == float64(int64(v)) {
			return []byte(fmt.Sprintf("%d", int64(v))), nil
		}
		return []byte(fmt.Sprintf("%f", v)), nil
	case bool:
		if v {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	default:
		return nil, fmt.Errorf("unsupported value type: %T", value)
	}
}
