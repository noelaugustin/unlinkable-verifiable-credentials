package credential

import (
	"crypto/ecdsa"
	"errors"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
)

var (
	ErrInvalidCredential = errors.New("invalid credential")
	ErrExpiredCredential = errors.New("credential has expired")
	ErrInvalidAttribute  = errors.New("invalid attribute")
)

// AttributeType represents the type of an attribute
type AttributeType int

const (
	TypeString AttributeType = iota
	TypeInt
	TypeBool
	TypeDate
	TypeBytes
)

// AttributeValue represents a typed attribute value
type AttributeValue struct {
	Type  AttributeType
	Value interface{}
}

// Credential represents a verifiable credential with selective disclosure
type Credential struct {
	// ID is a unique identifier for this credential instance
	ID string
	// Type identifies the credential schema (e.g., "government_id", "driver_license")
	Type string
	// IssuerID identifies the credential issuer
	IssuerID string
	// HolderID is the identifier for the holder (may be pseudonymous)
	HolderID string

	// Attributes contains public attributes that can be selectively disclosed
	Attributes map[string]*AttributeValue
	// HiddenAttributes contains attributes that are signed but never disclosed directly
	// They can only be proven via zero-knowledge proofs
	HiddenAttributes map[string]*AttributeValue

	// SealedIdentity is an encrypted version of the holder's real identity
	// Used for deanonymization with proper authorization
	SealedIdentity []byte

	// IssuerSignature is the BBS+ signature over all attributes
	IssuerSignature *bbsplus.Signature
	// IssuerPublicKey is the public key used to verify the signature
	IssuerPublicKey *bbsplus.PublicKey
	// HolderKey binds the credential to the holder's public key
	HolderKey *ecdsa.PublicKey

	// IssuedAt is the timestamp when the credential was issued
	IssuedAt time.Time
	// ExpiresAt is the optional expiration time
	ExpiresAt *time.Time

	// Metadata contains additional non-signed data
	Metadata map[string]string
}

// NewCredential creates a new credential instance
func NewCredential(
	credType string,
	issuerID string,
	holderID string,
	holderKey *ecdsa.PublicKey,
) *Credential {
	return &Credential{
		ID:               uuid.New().String(),
		Type:             credType,
		IssuerID:         issuerID,
		HolderID:         holderID,
		Attributes:       make(map[string]*AttributeValue),
		HiddenAttributes: make(map[string]*AttributeValue),
		HolderKey:        holderKey,
		IssuedAt:         time.Now(),
		Metadata:         make(map[string]string),
	}
}

// AddAttribute adds a public attribute to the credential
func (c *Credential) AddAttribute(name string, value interface{}) error {
	attrValue, err := newAttributeValue(value)
	if err != nil {
		return err
	}
	c.Attributes[name] = attrValue
	return nil
}

// AddHiddenAttribute adds a hidden attribute to the credential
func (c *Credential) AddHiddenAttribute(name string, value interface{}) error {
	attrValue, err := newAttributeValue(value)
	if err != nil {
		return err
	}
	c.HiddenAttributes[name] = attrValue
	return nil
}

// GetAttribute retrieves a public attribute value
func (c *Credential) GetAttribute(name string) (*AttributeValue, bool) {
	attr, exists := c.Attributes[name]
	return attr, exists
}

// HasAttribute checks if a public attribute exists
func (c *Credential) HasAttribute(name string) bool {
	_, exists := c.Attributes[name]
	return exists
}

// IsExpired checks if the credential has expired
func (c *Credential) IsExpired() bool {
	if c.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*c.ExpiresAt)
}

// Validate performs basic validation on the credential
func (c *Credential) Validate() error {
	if c.ID == "" {
		return errors.New("credential ID is required")
	}
	if c.Type == "" {
		return errors.New("credential type is required")
	}
	if c.IssuerID == "" {
		return errors.New("issuer ID is required")
	}
	if c.HolderKey == nil {
		return errors.New("holder key is required")
	}
	if c.IssuedAt.IsZero() {
		return errors.New("issued at timestamp is required")
	}
	if c.IsExpired() {
		return ErrExpiredCredential
	}
	if c.IssuerSignature == nil {
		return errors.New("issuer signature is required")
	}
	return nil
}

// GetAllMessages returns all attributes as byte slices for signing/verification
// Must match prepareMessagesForSigning in issuer/service.go
func (c *Credential) GetAllMessages() [][]byte {
	var messages [][]byte

	// Include credential metadata in same order as issuer prepareMessagesForSigning
	messages = append(messages, []byte(c.ID))
	messages = append(messages, []byte(c.IssuerID))
	messages = append(messages, []byte(c.HolderID))
	messages = append(messages, []byte(c.Type))
	messages = append(messages, []byte(c.IssuedAt.Format(time.RFC3339)))
	if c.ExpiresAt != nil {
		messages = append(messages, []byte(c.ExpiresAt.Format(time.RFC3339)))
	}

	// Include attributes (values only, not names)
	// Sort by name to match prepareMessagesForSigning order
	attrNames := make([]string, 0, len(c.Attributes))
	for name := range c.Attributes {
		attrNames = append(attrNames, name)
	}
	sort.Strings(attrNames)

	for _, name := range attrNames {
		attr := c.Attributes[name]
		messages = append(messages, attr.toBytes())
	}

	// Include hidden attributes (values only)
	hiddenNames := make([]string, 0, len(c.HiddenAttributes))
	for name := range c.HiddenAttributes {
		hiddenNames = append(hiddenNames, name)
	}
	sort.Strings(hiddenNames)

	for _, name := range hiddenNames {
		attr := c.HiddenAttributes[name]
		messages = append(messages, attr.toBytes())
	}

	return messages
}

// Helper functions

func newAttributeValue(value interface{}) (*AttributeValue, error) {
	switch v := value.(type) {
	case string:
		return &AttributeValue{Type: TypeString, Value: v}, nil
	case int:
		return &AttributeValue{Type: TypeInt, Value: v}, nil
	case int64:
		return &AttributeValue{Type: TypeInt, Value: int(v)}, nil
	case bool:
		return &AttributeValue{Type: TypeBool, Value: v}, nil
	case time.Time:
		return &AttributeValue{Type: TypeDate, Value: v}, nil
	case []byte:
		return &AttributeValue{Type: TypeBytes, Value: v}, nil
	default:
		return nil, ErrInvalidAttribute
	}
}

func (av *AttributeValue) toBytes() []byte {
	switch av.Type {
	case TypeString:
		return []byte(av.Value.(string))
	case TypeInt:
		// Handle both int and float64 (from JSON unmarshaling)
		// Must match valueToBytes in issuer/service.go
		switch v := av.Value.(type) {
		case int:
			return []byte(strconv.Itoa(v))
		case float64:
			return []byte(strconv.FormatFloat(v, 'f', -1, 64))
		case int64:
			return []byte(strconv.FormatInt(v, 10))
		default:
			return []byte{}
		}
	case TypeBool:
		if av.Value.(bool) {
			return []byte{1}
		}
		return []byte{0}
	case TypeDate:
		return []byte(av.Value.(time.Time).Format(time.RFC3339))
	case TypeBytes:
		return av.Value.([]byte)
	default:
		return []byte{}
	}
}

// AsString returns the attribute value as a string
func (av *AttributeValue) AsString() string {
	if av.Type == TypeString {
		return av.Value.(string)
	}
	return ""
}

// AsInt returns the attribute value as an int
func (av *AttributeValue) AsInt() int {
	if av.Type == TypeInt {
		return av.Value.(int)
	}
	return 0
}

// AsBool returns the attribute value as a bool
func (av *AttributeValue) AsBool() bool {
	if av.Type == TypeBool {
		return av.Value.(bool)
	}
	return false
}

// AsDate returns the attribute value as a time.Time
func (av *AttributeValue) AsDate() time.Time {
	if av.Type == TypeDate {
		return av.Value.(time.Time)
	}
	return time.Time{}
}
