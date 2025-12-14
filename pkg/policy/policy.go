package policy

import (
	"errors"
)

// DeduplicationMode defines how deduplication is handled in presentations
type DeduplicationMode int

const (
	// ModeUnlinkable provides pure unlinkable presentations (default)
	// No deduplication signal is included
	ModeUnlinkable DeduplicationMode = iota

	// ModeOptionalDedup allows optional user-volunteered deduplication
	// User must explicitly consent to include deduplication signal
	ModeOptionalDedup

	// ModeRequiredDedup enforces mandatory deduplication
	// User is clearly warned and must accept or abort
	ModeRequiredDedup
)

// String returns the string representation of the deduplication mode
func (m DeduplicationMode) String() string {
	switch m {
	case ModeUnlinkable:
		return "unlinkable"
	case ModeOptionalDedup:
		return "optional_dedup"
	case ModeRequiredDedup:
		return "required_dedup"
	default:
		return "unknown"
	}
}

// ParseDeduplicationMode parses a string into a DeduplicationMode
func ParseDeduplicationMode(s string) (DeduplicationMode, error) {
	switch s {
	case "unlinkable":
		return ModeUnlinkable, nil
	case "optional_dedup", "optional":
		return ModeOptionalDedup, nil
	case "required_dedup", "required":
		return ModeRequiredDedup, nil
	default:
		return ModeUnlinkable, errors.New("invalid deduplication mode")
	}
}

// RequiresConsent returns true if the mode requires explicit user consent
func (m DeduplicationMode) RequiresConsent() bool {
	return m != ModeUnlinkable
}

// IsMandatory returns true if deduplication is mandatory
func (m DeduplicationMode) IsMandatory() bool {
	return m == ModeRequiredDedup
}

// Policy defines a verifier's deduplication and disclosure policy
type Policy struct {
	// VerifierID uniquely identifies the verifier
	VerifierID string

	// DeduplicationMode specifies the deduplication requirement
	DeduplicationMode DeduplicationMode

	// RequiredAttributes lists attributes that must be disclosed
	RequiredAttributes []string

	// OptionalAttributes lists attributes that may be disclosed
	OptionalAttributes []string

	// Predicates defines constraints on attributes (e.g., age >= 18)
	Predicates []Predicate

	// Purpose describes the purpose of credential request
	Purpose string

	// AllowedCredentialTypes restricts which credential types are accepted
	AllowedCredentialTypes []string
}

// Predicate defines a constraint on an attribute
type Predicate struct {
	// Attribute is the name of the attribute
	Attribute string

	// Operator defines the comparison operator
	Operator PredicateOperator

	// Value is the comparison value
	Value interface{}
}

// PredicateOperator defines comparison operators for predicates
type PredicateOperator int

const (
	OpEqual PredicateOperator = iota
	OpNotEqual
	OpGreaterThan
	OpGreaterThanOrEqual
	OpLessThan
	OpLessThanOrEqual
	OpIn        // Set membership
	OpNotIn     // Set non-membership
	OpContains  // String contains
	OpMatches   // Regex match
)

// String returns the string representation of the operator
func (op PredicateOperator) String() string {
	switch op {
	case OpEqual:
		return "=="
	case OpNotEqual:
		return "!="
	case OpGreaterThan:
		return ">"
	case OpGreaterThanOrEqual:
		return ">="
	case OpLessThan:
		return "<"
	case OpLessThanOrEqual:
		return "<="
	case OpIn:
		return "in"
	case OpNotIn:
		return "not_in"
	case OpContains:
		return "contains"
	case OpMatches:
		return "matches"
	default:
		return "unknown"
	}
}

// Validate checks if the policy is valid
func (p *Policy) Validate() error {
	if p.VerifierID == "" {
		return errors.New("verifier ID is required")
	}

	if len(p.RequiredAttributes) == 0 && len(p.Predicates) == 0 {
		return errors.New("at least one required attribute or predicate must be specified")
	}

	return nil
}

// GetUserConsentMessage returns a human-readable consent message
func (p *Policy) GetUserConsentMessage() string {
	switch p.DeduplicationMode {
	case ModeOptionalDedup:
		return "The verifier requests optional deduplication. This allows them to recognize you on future visits. Do you consent?"
	case ModeRequiredDedup:
		return "⚠️ WARNING: The verifier requires deduplication. They will be able to recognize you on future visits. This is mandatory for this service."
	default:
		return ""
	}
}

// ShouldShowWarning returns true if a warning should be shown to the user
func (p *Policy) ShouldShowWarning() bool {
	return p.DeduplicationMode == ModeRequiredDedup
}
