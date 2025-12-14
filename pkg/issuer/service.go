package issuer

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
)

type Service struct {
	issuerKeypair *bbsplus.Keypair
	issuerID      string
}

func NewService(keypair *bbsplus.Keypair, issuerID string) *Service {
	return &Service{
		issuerKeypair: keypair,
		issuerID:      issuerID,
	}
}

type IssuanceRequest struct {
	HolderID   string                 `json:"holder_id"`
	Type       string                 `json:"type"`
	Attributes map[string]interface{} `json:"attributes"`
	ValidDays  int                    `json:"valid_days,omitempty"`
}

type IssuanceResponse struct {
	Credential *credential.Credential `json:"credential"`
	Signature  *bbsplus.Signature     `json:"signature"`
	PublicKey  *bbsplus.PublicKey     `json:"public_key"`
}

func (s *Service) IssueCredential(req *IssuanceRequest) (*IssuanceResponse, error) {
	// Validate request
	if err := ValidateCredentialRequest(req); err != nil {
		return nil, err
	}

	// Default valid days to 365 if not specified
	validDays := req.ValidDays
	if validDays == 0 {
		validDays = 365
	}

	// Create credential
	expiresAt := time.Now().Add(time.Duration(validDays) * 24 * time.Hour)
	cred := &credential.Credential{
		ID:         uuid.New().String(),
		IssuerID:   s.issuerID,
		HolderID:   req.HolderID,
		Type:       req.Type,
		IssuedAt:   time.Now(),
		ExpiresAt:  &expiresAt,
		Attributes: make(map[string]*credential.AttributeValue),
	}

	// Add attributes
	for name, value := range req.Attributes {
		attr := &credential.AttributeValue{
			Type:  determineAttributeType(value),
			Value: value,
		}
		cred.Attributes[name] = attr
	}

	// Store issuer's public key in credential
	cred.IssuerPublicKey = s.issuerKeypair.PublicKey

	// Prepare messages for BBS+ signing
	messages, err := prepareMessagesForSigning(cred)
	if err != nil {
		return nil, fmt.Errorf("failed to prepare messages: %w", err)
	}

	// Sign with BBS+
	signature, err := s.issuerKeypair.Sign(messages)
	if err != nil {
		return nil, fmt.Errorf("failed to sign credential: %w", err)
	}

	return &IssuanceResponse{
		Credential: cred,
		Signature:  signature,
		PublicKey:  s.issuerKeypair.PublicKey,
	}, nil
}

func (s *Service) GetPublicKey() *bbsplus.PublicKey {
	return s.issuerKeypair.PublicKey
}

func (s *Service) GetIssuerID() string {
	return s.issuerID
}

// prepareMessagesForSigning converts credential to messages in consistent order
func prepareMessagesForSigning(cred *credential.Credential) ([][]byte, error) {
	messages := make([][]byte, 0)

	// Add metadata in fixed order
	messages = append(messages, []byte(cred.ID))
	messages = append(messages, []byte(cred.IssuerID))
	messages = append(messages, []byte(cred.HolderID))
	messages = append(messages, []byte(cred.Type))
	messages = append(messages, []byte(cred.IssuedAt.Format(time.RFC3339)))
	if cred.ExpiresAt != nil {
		messages = append(messages, []byte(cred.ExpiresAt.Format(time.RFC3339)))
	}

	// Add attributes (in a consistent order - sorted by name)
	// Sort attribute names to ensure consistent ordering
	attrNames := make([]string, 0, len(cred.Attributes))
	for name := range cred.Attributes {
		attrNames = append(attrNames, name)
	}
	sort.Strings(attrNames)

	for _, name := range attrNames {
		attr := cred.Attributes[name]
		valueBytes, err := valueToBytes(attr.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to convert attribute %s: %w", name, err)
		}
		messages = append(messages, valueBytes)
	}

	return messages, nil
}

func determineAttributeType(value interface{}) credential.AttributeType {
	switch value.(type) {
	case string:
		return credential.TypeString
	case int, int32, int64, float64:
		return credential.TypeInt
	case bool:
		return credential.TypeBool
	case []byte:
		return credential.TypeBytes
	default:
		return credential.TypeString
	}
}

func valueToBytes(value interface{}) ([]byte, error) {
	switch v := value.(type) {
	case string:
		return []byte(v), nil
	case int:
		return []byte(strconv.Itoa(v)), nil
	case int64:
		return []byte(strconv.FormatInt(v, 10)), nil
	case float64:
		// Check if it's actually an integer
		if v == float64(int64(v)) {
			return []byte(strconv.FormatInt(int64(v), 10)), nil
		}
		return []byte(strconv.FormatFloat(v, 'f', 6, 64)), nil
	case bool:
		if v {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	case []byte:
		return v, nil
	default:
		return nil, fmt.Errorf("unsupported value type: %T", value)
	}
}

func isPublicAttribute(name string) bool {
	publicAttrs := map[string]bool{
		"age":     true,
		"country": true,
		"type":    true,
		"role":    true,
		"level":   true,
	}
	return publicAttrs[name]
}

func ValidateCredentialRequest(req *IssuanceRequest) error {
	if req.HolderID == "" {
		return fmt.Errorf("holder_id is required")
	}
	if req.Type == "" {
		return fmt.Errorf("credential type is required")
	}
	if len(req.Attributes) == 0 {
		return fmt.Errorf("at least one attribute is required")
	}
	if req.ValidDays < 0 {
		return fmt.Errorf("valid_days must be non-negative")
	}
	if req.ValidDays > 3650 {
		return fmt.Errorf("valid_days cannot exceed 3650 (10 years)")
	}
	return nil
}
