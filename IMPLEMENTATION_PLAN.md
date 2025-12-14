# Implementation Plan: Unlinkable Verifiable Credentials in Go

**Project:** Privacy-Preserving Credential System  
**Target Language:** Go 1.21+  
**Duration:** 10-14 weeks  
**Last Updated:** December 14, 2025

---

## Overview

This document provides a detailed implementation plan for building the unlinkable verifiable credentials system as specified in `specs.md`. The plan is structured in 5 phases with clear deliverables and dependencies.

---

## Phase 1: Foundation & Cryptographic Primitives (Weeks 1-4)

### Goals
- Establish project structure
- Implement BBS+ signature scheme
- Set up testing infrastructure
- Validate cryptographic primitives

### Tasks

#### Week 1: Project Setup
- [ ] Initialize Go module with proper structure
  ```
  unlinkability/
  ├── cmd/
  │   ├── issuer/
  │   ├── wallet/
  │   └── verifier/
  ├── pkg/
  │   ├── credential/
  │   ├── crypto/
  │   ├── protocol/
  │   └── storage/
  ├── api/proto/
  ├── test/
  └── docs/
  ```
- [ ] Set up dependency management (go.mod)
- [ ] Configure CI/CD (GitHub Actions or similar)
- [ ] Install and test `gnark` integration
- [ ] Set up testing framework with test vectors
- [ ] Create basic Makefile for build/test/lint

**Dependencies:**
```go
require (
    github.com/consensys/gnark v0.10.0
    github.com/consensys/gnark-crypto v0.13.0
    github.com/stretchr/testify v1.8.4
    golang.org/x/crypto v0.17.0
)
```

#### Week 2-3: BBS+ Signature Implementation
- [ ] Study BBS+ specification (draft-irtf-cfrg-bbs-signatures)
- [ ] Implement key generation on BLS12-381 curve
  - [ ] `GenerateKeypair() (*Keypair, error)`
  - [ ] Key serialization/deserialization
- [ ] Implement signature generation
  - [ ] `Sign(messages [][]byte, sk *PrivateKey) (*Signature, error)`
  - [ ] Multi-message signing
- [ ] Implement signature verification
  - [ ] `Verify(sig *Signature, messages [][]byte, pk *PublicKey) bool`
- [ ] Implement proof of knowledge generation
  - [ ] `CreateProof(sig *Signature, disclosed []int, pk *PublicKey) (*Proof, error)`
- [ ] Implement proof verification
  - [ ] `VerifyProof(proof *Proof, disclosed [][]byte, pk *PublicKey) bool`
- [ ] Create comprehensive test suite
  - [ ] Unit tests for each function
  - [ ] Test vectors from reference implementations
  - [ ] Property-based testing with `testing/quick`

**Reference Implementations:**
- Rust: `https://github.com/mattrglobal/bbs-signatures`
- TypeScript: `https://github.com/mattrglobal/bbs-signatures-spec`

**Files to Create:**
- `pkg/crypto/bbsplus/keypair.go`
- `pkg/crypto/bbsplus/signature.go`
- `pkg/crypto/bbsplus/proof.go`
- `pkg/crypto/bbsplus/types.go`
- `pkg/crypto/bbsplus/bbsplus_test.go`

#### Week 4: Deduplication PRFs and Supporting Crypto
- [ ] Implement verifier-scoped PRF
  - [ ] `DeriveVerifierPseudonym(masterSecret, verifierID []byte) []byte`
  - [ ] Support for time-bounded pseudonyms
- [ ] Implement commitment schemes
  - [ ] Pedersen commitments
  - [ ] Hash-based commitments
- [ ] Implement identity encryption (for escrow)
  - [ ] ElGamal encryption over elliptic curves
  - [ ] Or RSA-OAEP fallback
- [ ] Secure random number generation utilities
  - [ ] Nonce generation
  - [ ] Challenge generation
- [ ] Key derivation functions (HKDF)

**Files to Create:**
- `pkg/crypto/prf/pseudonym.go`
- `pkg/crypto/commitment/pedersen.go`
- `pkg/crypto/escrow/encryption.go`
- `pkg/crypto/rand/secure_random.go`

### Deliverables
✅ Working BBS+ signature library with test coverage > 90%  
✅ All cryptographic primitives tested and benchmarked  
✅ Documentation for crypto APIs  
✅ CI pipeline running tests automatically

### Success Criteria
- [ ] BBS+ signatures pass all test vectors
- [ ] Benchmarks show acceptable performance (< 100ms signing)
- [ ] No failing tests
- [ ] Code reviewed by at least one other developer

---

## Phase 2: Core Protocol Implementation (Weeks 5-8)

### Goals
- Define credential data structures
- Implement issuance protocol
- Implement presentation generation (all 3 modes)
- Implement verification protocol

### Tasks

#### Week 5: Credential Data Structures
- [ ] Define `Credential` type
  ```go
  type Credential struct {
      ID              string
      Attributes      map[string]AttributeValue
      HiddenAttrs     map[string]AttributeValue
      SealedIdentity  []byte
      IssuerSignature *bbsplus.Signature
      HolderKey       *ecdsa.PublicKey
      IssuedAt        time.Time
      ExpiresAt       *time.Time
  }
  ```
- [ ] Define `AttributeValue` with type safety
  - [ ] String, integer, date, boolean types
  - [ ] Marshaling/unmarshaling
- [ ] Credential serialization (Protocol Buffers)
  - [ ] Create `.proto` definitions
  - [ ] Generate Go code
- [ ] Credential validation logic
  - [ ] Expiration checks
  - [ ] Signature validation
  - [ ] Schema validation

**Files to Create:**
- `pkg/credential/credential.go`
- `pkg/credential/attribute.go`
- `pkg/credential/validation.go`
- `api/proto/credential.proto`

#### Week 6: Issuance Protocol
- [ ] Define issuance request/response structures
- [ ] Implement issuer key management
- [ ] Implement credential issuance flow
  ```go
  func IssueCredential(
      issuerKey *bbsplus.PrivateKey,
      holderPubKey *ecdsa.PublicKey,
      attributes map[string]AttributeValue,
      identity []byte,
  ) (*Credential, error)
  ```
- [ ] Implement holder key binding
- [ ] Implement identity sealing (encryption)
- [ ] Create issuance records for auditing
- [ ] Add rate limiting and abuse prevention

**Files to Create:**
- `pkg/protocol/issuance/issuer.go`
- `pkg/protocol/issuance/request.go`
- `pkg/protocol/issuance/records.go`

#### Week 7: ZKP Circuits with gnark
- [ ] Define circuits for common predicates
  - [ ] Age >= threshold
  - [ ] Date before/after
  - [ ] Set membership
  - [ ] String equality (hashed)
- [ ] Implement circuit compilation
- [ ] Implement proving key generation
- [ ] Implement proof generation from credential
- [ ] Implement proof verification
- [ ] Benchmark circuit performance

**Example Circuit:**
```go
type AgeProofCircuit struct {
    Age          frontend.Variable `gnark:",secret"`
    MinAge       frontend.Variable `gnark:",public"`
    CredCommit   frontend.Variable `gnark:",public"` // Commitment to credential
}

func (c *AgeProofCircuit) Define(api frontend.API) error {
    api.AssertIsLessOrEqual(c.MinAge, c.Age)
    // Additional constraints for credential binding
    return nil
}
```

**Files to Create:**
- `pkg/crypto/zkp/circuits.go`
- `pkg/crypto/zkp/prover.go`
- `pkg/crypto/zkp/verifier.go`
- `pkg/crypto/zkp/circuits/age.go`
- `pkg/crypto/zkp/circuits/date.go`

#### Week 8: Presentation Protocol (3 Modes)
- [ ] Define presentation request structure
  ```go
  type PresentationRequest struct {
      VerifierID          string
      RequestedAttributes []AttributeRequest
      Predicates          []Predicate
      DeduplicationMode   DeduplicationMode
      Challenge           []byte
      Nonce               []byte
  }
  ```
- [ ] Implement Mode A (Unlinkable) presentation
  - [ ] Generate BBS+ proof with selective disclosure
  - [ ] Generate ZKP for predicates
  - [ ] No pseudonym included
- [ ] Implement Mode B (Optional Dedup) presentation
  - [ ] User consent check
  - [ ] Generate verifier-scoped pseudonym
  - [ ] Include pseudonym in presentation
- [ ] Implement Mode C (Required Dedup) presentation
  - [ ] Mandatory consent flow
  - [ ] Generate and include pseudonym
- [ ] Implement presentation verification
  - [ ] Verify BBS+ proof
  - [ ] Verify ZKP
  - [ ] Verify challenge/nonce freshness
  - [ ] Validate deduplication mode compliance
- [ ] Implement replay protection

**Files to Create:**
- `pkg/protocol/presentation/request.go`
- `pkg/protocol/presentation/generator.go`
- `pkg/protocol/presentation/presentation.go`
- `pkg/protocol/presentation/modes.go`
- `pkg/protocol/verification/verifier.go`

### Deliverables
✅ Complete credential lifecycle (issue → present → verify)  
✅ All 3 presentation modes working  
✅ ZKP circuits for common use cases  
✅ Integration tests covering main flows

### Success Criteria
- [ ] Can issue a credential and verify it
- [ ] Mode switching works correctly
- [ ] Deduplication signals are verifier-scoped
- [ ] No cross-verifier linkability (tested)
- [ ] Presentation generation < 2 seconds

---

## Phase 3: Service Layer & APIs (Weeks 9-10)

### Goals
- Build issuer service
- Build verifier service
- Build wallet CLI/library
- Define API contracts

### Tasks

#### Week 9: Issuer & Verifier Services
- [ ] Define gRPC/REST API contracts
- [ ] Implement issuer service
  - [ ] Key management (secure storage)
  - [ ] Issuance endpoint
  - [ ] Revocation list management (optional)
  - [ ] Audit logging
- [ ] Implement verifier service
  - [ ] Policy management
  - [ ] Verification endpoint
  - [ ] Deduplication tracking
  - [ ] Session management
- [ ] Set up PostgreSQL storage
  - [ ] Issuance records schema
  - [ ] Deduplication cache
  - [ ] Migrations
- [ ] Implement authentication/authorization
- [ ] Add rate limiting and DDoS protection

**API Definitions (Protobuf):**
```protobuf
service IssuerService {
  rpc IssueCredential(IssueRequest) returns (IssueResponse);
  rpc GetIssuerPublicKey(Empty) returns (PublicKeyResponse);
}

service VerifierService {
  rpc RequestPresentation(PresentationRequest) returns (Challenge);
  rpc VerifyPresentation(Presentation) returns (VerificationResult);
}
```

**Files to Create:**
- `cmd/issuer/main.go`
- `cmd/verifier/main.go`
- `pkg/storage/postgres/issuer_db.go`
- `pkg/storage/postgres/verifier_db.go`
- `api/proto/issuer.proto`
- `api/proto/verifier.proto`

#### Week 10: Wallet Implementation
- [ ] Implement wallet library
  - [ ] Credential storage (encrypted)
  - [ ] Key management
  - [ ] Presentation generation interface
  - [ ] User consent handling
- [ ] Build CLI tool
  - [ ] `wallet init` - Initialize wallet
  - [ ] `wallet request` - Request credential from issuer
  - [ ] `wallet list` - List stored credentials
  - [ ] `wallet present` - Generate presentation
  - [ ] `wallet export/import` - Backup functionality
- [ ] Implement secure storage (encrypted local DB)
- [ ] Add user consent prompts for deduplication

**Files to Create:**
- `cmd/wallet/main.go`
- `cmd/wallet/commands/init.go`
- `cmd/wallet/commands/request.go`
- `cmd/wallet/commands/present.go`
- `pkg/wallet/wallet.go`
- `pkg/wallet/storage.go`

### Deliverables
✅ Running issuer service  
✅ Running verifier service  
✅ Functional wallet CLI  
✅ Database schemas and migrations  
✅ API documentation

### Success Criteria
- [ ] End-to-end flow: issue → store → present → verify
- [ ] Services can handle concurrent requests
- [ ] Wallet can manage multiple credentials
- [ ] APIs documented with examples

---

## Phase 4: Advanced Features & Policy Engine (Weeks 11-12)

### Goals
- Implement identity recovery (deanonymization)
- Build policy engine for deduplication rules
- Add revocation support
- Implement attribute schemas

### Tasks

#### Week 11: Identity Recovery & Escrow
- [ ] Implement threshold encryption (Shamir's Secret Sharing)
- [ ] Create recovery request protocol
- [ ] Implement multi-party decryption flow
  - [ ] Request → Authority approval → Decryption
- [ ] Add audit trail for all recovery events
- [ ] Implement access controls for recovery
- [ ] Create recovery authority CLI tool

**Files to Create:**
- `pkg/crypto/escrow/threshold.go`
- `pkg/protocol/recovery/request.go`
- `pkg/protocol/recovery/authority.go`
- `cmd/authority/main.go`

#### Week 12: Policy Engine & Schema Validation
- [ ] Define policy specification language
  ```yaml
  deduplication_policy:
    mode: required
    scope: per_verifier
    rotation: 30d
  ```
- [ ] Implement policy parser
- [ ] Implement policy enforcement in verifier
- [ ] Define attribute schema format (JSON Schema)
- [ ] Implement schema validation
  - [ ] Type checking
  - [ ] Range validation
  - [ ] Required fields
- [ ] Add credential revocation support
  - [ ] Revocation list management
  - [ ] Accumulator-based revocation (optional)
  - [ ] Privacy-preserving revocation checks

**Files to Create:**
- `pkg/policy/parser.go`
- `pkg/policy/enforcer.go`
- `pkg/credential/schema.go`
- `pkg/credential/revocation.go`

### Deliverables
✅ Working identity recovery mechanism  
✅ Policy engine with multiple policy examples  
✅ Schema validation system  
✅ Revocation support

### Success Criteria
- [ ] Can recover identity with multi-party approval
- [ ] Policy enforcement prevents unauthorized linking
- [ ] Invalid credentials are rejected by schema
- [ ] Revoked credentials fail verification

---

## Phase 5: Testing, Documentation & Hardening (Weeks 13-14)

### Goals
- Comprehensive testing
- Security hardening
- Documentation
- Performance optimization

### Tasks

#### Week 13: Testing & Security
- [ ] Write end-to-end integration tests
  - [ ] Full issuance flow
  - [ ] All presentation modes
  - [ ] Cross-verifier unlinkability
  - [ ] Recovery scenarios
- [ ] Load testing
  - [ ] 100+ concurrent verification requests
  - [ ] Batch issuance
  - [ ] Database performance
- [ ] Security testing
  - [ ] Fuzzing crypto operations
  - [ ] Timing attack analysis
  - [ ] Input validation testing
  - [ ] SQL injection tests (if applicable)
- [ ] Code audit preparation
  - [ ] Security-critical code review
  - [ ] Document assumptions
  - [ ] Create threat model document
- [ ] Fix all critical/high severity issues

**Testing Tools:**
- `go test -race` for race conditions
- `go test -fuzz` for fuzzing
- `github.com/dvyukov/go-fuzz` for advanced fuzzing
- `github.com/goreleaser/goreleaser` for releases

#### Week 14: Documentation & Deployment
- [ ] Write comprehensive API documentation
  - [ ] OpenAPI/Swagger specs
  - [ ] gRPC documentation
  - [ ] Code examples
- [ ] Create deployment guides
  - [ ] Docker images
  - [ ] Kubernetes manifests
  - [ ] Configuration templates
- [ ] Write user guides
  - [ ] Wallet user guide
  - [ ] Issuer setup guide
  - [ ] Verifier integration guide
- [ ] Create runbooks
  - [ ] Key rotation procedures
  - [ ] Backup/restore
  - [ ] Incident response
- [ ] Performance optimization
  - [ ] Profile hot paths
  - [ ] Optimize database queries
  - [ ] Add caching where appropriate
- [ ] Create example applications
  - [ ] Age verification demo
  - [ ] Bank account opening simulation
  - [ ] Hotel check-in scenario

**Documentation Structure:**
```
docs/
├── architecture.md
├── api/
│   ├── issuer_api.md
│   ├── verifier_api.md
│   └── wallet_api.md
├── guides/
│   ├── getting_started.md
│   ├── deployment.md
│   └── integration.md
├── security/
│   ├── threat_model.md
│   ├── audit_report.md
│   └── security_considerations.md
└── examples/
    ├── age_verification/
    └── banking/
```

### Deliverables
✅ Test coverage > 85%  
✅ All critical paths load tested  
✅ Complete documentation  
✅ Docker images and deployment configs  
✅ Example applications  
✅ Security audit checklist complete

### Success Criteria
- [ ] All tests passing
- [ ] No known critical vulnerabilities
- [ ] Documentation complete and reviewed
- [ ] Performance meets targets (< 2s presentation, < 100ms verification)
- [ ] Ready for security audit

---

## Testing Strategy

### Unit Tests
- Target: > 90% coverage for crypto packages
- Tool: `go test -cover`
- Focus: Individual functions, edge cases, error handling

### Integration Tests
- Target: All major workflows
- Tool: `go test` with test fixtures
- Focus: Component interactions, protocol correctness

### End-to-End Tests
- Target: Complete user journeys
- Tool: Custom test harness
- Focus: Real-world scenarios, cross-service flows

### Performance Tests
- Target: Verify performance claims
- Tool: `go test -bench`, `vegeta` for load testing
- Metrics:
  - Credential issuance: < 100ms
  - Presentation generation: < 2s
  - Verification: < 100ms
  - Throughput: > 50 verifications/sec

### Security Tests
- Fuzzing: All crypto input parsing
- Static analysis: `gosec`, `staticcheck`
- Race detection: `go test -race`
- Penetration testing: External security firm

---

## Risk Management

### Critical Risks

#### 1. BBS+ Implementation Complexity
**Likelihood:** Medium | **Impact:** High

**Mitigation:**
- Allocate 3-4 weeks for implementation + testing
- Use test vectors from multiple reference implementations
- Consider external code review early
- Have fallback: simpler credential system without BBS+

#### 2. ZKP Performance Issues
**Likelihood:** Low | **Impact:** Medium

**Mitigation:**
- Start with simple circuits
- Benchmark early and often
- Use `gnark` optimization guides
- Consider circuit optimization or different proving system if needed

#### 3. Key Management Complexity
**Likelihood:** Medium | **Impact:** High

**Mitigation:**
- Use hardware security modules (HSMs) for production
- Implement key rotation from day 1
- Document key management procedures thoroughly
- Consider managed key services (AWS KMS, etc.)

#### 4. Timeline Overruns
**Likelihood:** Medium | **Impact:** Medium

**Mitigation:**
- Build buffer into estimates (10-14 weeks, not 10)
- Weekly progress reviews
- Prioritize core features over nice-to-haves
- Be prepared to cut advanced features (threshold crypto, etc.)

---

## Dependencies & Prerequisites

### Required Tools
- Go 1.21 or later
- PostgreSQL 14+ (for persistence)
- Docker & Docker Compose (for local dev)
- Protocol Buffer compiler (`protoc`)
- Make (for build automation)

### Required Knowledge
- Go programming (intermediate to advanced)
- Cryptography fundamentals
- Zero-knowledge proofs (basic understanding)
- gRPC/Protocol Buffers
- PostgreSQL

### Optional But Recommended
- Experience with `gnark` library
- Understanding of BBS+ signatures
- DevOps / Kubernetes knowledge
- Security best practices

---

## Success Metrics

### Functional Metrics
- [ ] All 3 presentation modes working
- [ ] Verifier-scoped pseudonyms cannot be correlated
- [ ] Identity recovery works with multi-party approval
- [ ] Revocation functional

### Performance Metrics
- [ ] Credential issuance: < 100ms (90th percentile)
- [ ] Presentation generation: < 2s (90th percentile)
- [ ] Verification: < 100ms (90th percentile)
- [ ] Throughput: > 50 verifications/second (single instance)

### Quality Metrics
- [ ] Test coverage: > 85%
- [ ] Zero critical security vulnerabilities
- [ ] API documentation complete
- [ ] All examples working

---

## Post-Launch Activities

### Immediate (Weeks 15-16)
- Monitor production usage
- Address urgent bugs
- Gather user feedback
- Performance tuning

### Short-term (Months 2-3)
- Security audit by external firm
- Address audit findings
- Community feedback incorporation
- Additional example integrations

### Long-term (Months 4-6)
- Mobile wallet implementation (iOS/Android via gomobile)
- Additional ZKP circuits (complex predicates)
- Standards compliance (W3C VC, DIF)
- Performance optimizations (hardware acceleration)

---

## Team Recommendations

### Minimum Team
- **1x Senior Go Developer** (crypto/security experience)
- **1x Security Consultant** (part-time, for review)

### Optimal Team
- **1x Senior Go Developer** (lead, crypto focus)
- **1x Go Developer** (services/APIs)
- **1x DevOps Engineer** (part-time, deployment)
- **1x Security Consultant** (audit + review)
- **1x Technical Writer** (documentation)

---

## Budget Estimate

### Development (10-14 weeks)
- Senior Developer: $120k-$160k (fully loaded, 3 months)
- Additional Developer: $80k-$100k (if needed)
- Security Audit: $30k-$50k
- Infrastructure (dev/staging): $2k-$5k
- **Total: $150k-$250k**

### Ongoing (Annual)
- Maintenance: $20k-$40k
- Infrastructure: $10k-$20k
- Security updates: $10k-$20k
- **Total: $40k-$80k/year**

---

## Conclusion

This implementation plan provides a structured approach to building the unlinkable verifiable credentials system in Go. The 14-week timeline is realistic for an experienced team, with the critical path being the BBS+ signature implementation and ZKP circuit development.

**Key Success Factors:**
1. ✅ Early investment in cryptographic primitives
2. ✅ Incremental development with continuous testing
3. ✅ Security-first mindset throughout
4. ✅ Clear API contracts defined early
5. ✅ Regular progress reviews and risk management

The plan balances ambition with pragmatism, allowing for early delivery of core features while deferring advanced capabilities (threshold crypto, complex circuits) to later phases if needed.

**Next Steps:**
1. Review and approve plan
2. Assemble team
3. Set up development environment
4. Begin Phase 1: Foundation

---

**Prepared by:** GitHub Copilot  
**Date:** December 14, 2025  
**Version:** 1.0
