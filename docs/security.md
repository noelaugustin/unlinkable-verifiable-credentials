# Security Considerations

## Threat Model

### Assumptions

**Trusted Entities**:
- Credential Issuer (for credential validity)
- Holder's device (for key protection)
- Cryptographic primitives (properly implemented)

**Adversarial Entities**:
- Verifiers (may be curious or colluding)
- Network observers (passive eavesdropping)
- Other credential holders (may attempt impersonation)

### Out of Scope

The system **does not** protect against:
- Fully malicious issuer issuing invalid credentials
- Compromised holder devices with malware
- Physical coercion of holders
- Side-channel attacks on user devices (power analysis, etc.)
- Device fingerprinting outside the protocol

## Security Properties

### 1. Unlinkability

**Property**: Verifiers cannot determine if two presentations come from the same holder without explicit deduplication consent.

**Mechanism**:
- BBS+ signature randomization in proofs
- No stable identifiers in credentials
- Fresh randomness in each presentation
- Verifier-scoped pseudonyms (when enabled)

**Attacks Prevented**:
- Cross-service user tracking
- Behavioral profiling across verifiers
- Shadow profiles without consent

**Formal Guarantee**:
```
For presentations P1, P2 to different verifiers V1, V2 (without deduplication):
P(same_holder | P1, P2) ≈ P(same_holder)
```

### 2. Selective Disclosure

**Property**: Only explicitly requested attributes are revealed. Hidden attributes remain information-theoretically hidden.

**Mechanism**:
- BBS+ proof of knowledge over selected messages
- Zero-knowledge proofs for predicates
- No attribute leakage through proof size or structure

**Attacks Prevented**:
- Attribute inference from undisclosed data
- Statistical correlation attacks
- Timing-based attribute guessing

**Formal Guarantee**:
```
Hidden attributes H are information-theoretically hidden given:
- Disclosed attributes D
- BBS+ proof π
- Predicate proofs
```

### 3. Non-Correlation

**Property**: Presentations cannot be correlated across services without deduplication signals.

**Mechanism**:
- No serial numbers or global identifiers
- Randomized signatures
- Unique proofs per presentation

**Attacks Prevented**:
- Database correlation across verifiers
- Linking via credential IDs
- Transaction graph analysis

### 4. Forward Security

**Property**: Compromise of current keys doesn't affect past presentations.

**Mechanism**:
- Ephemeral randomness in proofs
- No long-term reusable presentation tokens
- Challenge-response freshness

**Limitation**: Compromise of master secret allows future pseudonym generation.

### 5. Replay Protection

**Property**: Presentations cannot be replayed to different verifiers or at different times.

**Mechanism**:
- Verifier-specific challenges
- Timestamp validation
- Nonce inclusion in proofs

**Attacks Prevented**:
- Presentation replay attacks
- Man-in-the-middle presentation forwarding

## Attack Analysis

### 1. Verifier Collusion Attack

**Attack**: Multiple verifiers collude to track a user across services.

**Without Deduplication**:
- **Feasibility**: Infeasible (unlinkability property)
- **Defense**: Different pseudonyms, randomized proofs
- **Result**: No correlation possible

**With Deduplication**:
- **Feasibility**: Possible only if user consented to all verifiers
- **Defense**: User consent required, clear warnings
- **Result**: User aware of tracking scope

### 2. Network Surveillance Attack

**Attack**: Passive observer monitors all network traffic.

**Analysis**:
- Presentations contain no stable identifiers
- TLS encrypts transport layer
- No timing correlation (constant-time crypto)

**Defense**:
- Use TLS 1.3 with perfect forward secrecy
- Constant-time cryptographic operations
- No observable patterns in presentation size

### 3. Timing Attack on Cryptography

**Attack**: Measure execution time to infer secret values.

**Vulnerable Operations**:
- BBS+ signature verification
- ZKP generation
- Pseudonym generation

**Defense**:
- Use constant-time implementations (`crypto/subtle`)
- Add random delays where appropriate
- Batch operations to mask individual timings

**Mitigation in Code**:
```go
import "crypto/subtle"

// Constant-time comparison
if subtle.ConstantTimeCompare(a, b) == 1 {
    // Equal
}
```

### 4. Attribute Inference Attack

**Attack**: Infer hidden attributes from disclosed attributes and predicates.

**Example**: Age >= 18 → Age is 18-100
- Information leaked: Age range
- Information hidden: Exact age

**Defense**:
- Minimize disclosed attributes
- Use range proofs carefully
- Educate users about inference risks

### 5. Sybil Attack

**Attack**: Create multiple identities to bypass quotas.

**Without Deduplication**:
- **Feasibility**: Possible (unlinkability by design)
- **Defense**: Require deduplication mode for quota systems
- **Result**: Policy enforcement, not technical limitation

**With Required Deduplication**:
- **Feasibility**: Prevented
- **Defense**: Verifier tracks pseudonyms
- **Result**: One identity per user per verifier

### 6. Credential Forgery Attack

**Attack**: Create valid-looking credential without issuer cooperation.

**Difficulty**: Cryptographically infeasible

**Requirements for Forgery**:
- Break BBS+ signature scheme (discrete log problem)
- OR compromise issuer private key
- OR break elliptic curve cryptography

**Defense**:
- Use secure curves (BN254, BLS12-381)
- Protect issuer keys with HSM
- Regular key rotation

### 7. Man-in-the-Middle (MITM) Attack

**Attack**: Intercept and modify presentation requests/responses.

**Scenario 1**: Modify requested attributes
- **Defense**: Holder signs entire presentation including request hash

**Scenario 2**: Replay old presentation
- **Defense**: Challenge-response with fresh nonce

**Scenario 3**: Forward presentation to different verifier
- **Defense**: Verifier ID embedded in pseudonym and proof

**Implementation**:
```go
// Include request hash in presentation
requestHash := sha256.Sum256(requestBytes)
presentation.RequestHash = requestHash[:]
```

### 8. Compromised Master Secret

**Impact**:
- Attacker can generate all future pseudonyms
- Past presentations remain safe (forward security)
- Cannot forge credentials (still need issuer signature)

**Mitigation**:
- Secure key storage (encrypted wallet)
- Key rotation capability
- Hardware security modules (production)
- Biometric protection (mobile)

**Detection**:
- Monitor for unexpected deduplication signals
- Alert on pseudonym reuse patterns
- Audit logs

### 9. Quantum Computing Attack

**Current Status**: Not quantum-resistant

**Vulnerable Components**:
- Elliptic curve operations (Shor's algorithm)
- BBS+ signatures (discrete log)
- ECDSA holder keys

**Timeline**: 10-20 years before practical quantum computers

**Mitigation Plan**:
- Monitor NIST post-quantum crypto standards
- Design for algorithm agility
- Plan migration path to PQ-resistant schemes

## Implementation Security

### Secure Coding Practices

1. **Use Crypto Library Correctly**
```go
// ❌ WRONG: Using math/rand for keys
key := make([]byte, 32)
rand.Seed(time.Now().UnixNano())
rand.Read(key) // Predictable!

// ✅ CORRECT: Using crypto/rand
key := make([]byte, 32)
_, err := crypto_rand.Read(key)
```

2. **Constant-Time Operations**
```go
// ❌ WRONG: Variable-time comparison
if secretA == secretB {
    // Timing leak!
}

// ✅ CORRECT: Constant-time comparison
import "crypto/subtle"
if subtle.ConstantTimeCompare(secretA, secretB) == 1 {
    // Safe
}
```

3. **No Hardcoded Secrets**
```go
// ❌ WRONG: Hardcoded key
const masterSecret = "super-secret-key"

// ✅ CORRECT: Load from secure storage
masterSecret, err := wallet.LoadMasterSecret()
```

4. **Proper Error Handling**
```go
// ❌ WRONG: Exposing internal state
if err != nil {
    return fmt.Errorf("signature verification failed for key %s", privateKey)
}

// ✅ CORRECT: Generic error
if err != nil {
    return errors.New("signature verification failed")
}
```

### Key Management

**Issuer Keys**:
- Store in Hardware Security Module (HSM)
- Implement key rotation (quarterly)
- Maintain key version in signatures
- Use threshold signatures for critical operations

**Holder Keys**:
- Encrypt wallet with passphrase
- Use OS keychain for master secret
- Enable biometric unlock
- Implement backup/recovery mechanism

**Verifier Keys**:
- TLS certificates for HTTPS
- Regular certificate rotation
- Certificate pinning for mobile apps

### Audit and Logging

**Issuer**:
- Log all credential issuances (with attribution)
- Log all recovery requests
- Retain logs for compliance (7 years)
- Encrypt sensitive fields in logs

**Verifier**:
- Log presentation requests (without attribute values)
- Log deduplication signal matches
- Log policy violations
- Rate limiting on failed verifications

**Holder**:
- Log all presentation generations
- Log consent decisions
- Allow user to export audit trail

### Dependency Management

```bash
# Pin exact versions in go.mod
require (
    github.com/consensys/gnark v0.10.0
    github.com/consensys/gnark-crypto v0.13.0
)

# Verify checksums
go mod verify

# Scan for vulnerabilities
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

## Security Testing

### Unit Tests
- Test vectors from reference implementations
- Edge cases and boundary conditions
- Negative tests (invalid inputs)

### Integration Tests
- Full protocol flows
- Error handling
- Concurrency and race conditions

### Security Tests
- Fuzzing cryptographic inputs
- Static analysis (gosec, staticcheck)
- Race detection (`go test -race`)
- Memory safety (Go's built-in checks)

### Penetration Testing
- External security audit (recommended before production)
- Bug bounty program
- Red team exercises

## Compliance Considerations

### GDPR (EU)
- Right to be forgotten: Revocation mechanism
- Data minimization: Selective disclosure by design
- Purpose limitation: Purpose-bound pseudonyms
- Transparency: Clear consent prompts

### CCPA (California)
- Consumer data rights: User controls deduplication
- Opt-out: Optional deduplication mode
- Data portability: Export wallet capability

### eIDAS (EU Digital Identity)
- High assurance levels supported
- Qualified electronic signatures (with proper PKI)
- Cross-border recognition

## Incident Response

### Suspected Key Compromise

1. **Issuer Key**: 
   - Immediately revoke compromised key
   - Issue new key with updated version
   - Re-sign all active credentials
   - Notify all holders

2. **Holder Master Secret**:
   - Generate new master secret
   - Rotate all credentials
   - Alert verifiers of pseudonym change

3. **Verifier System**:
   - Rotate TLS certificates
   - Invalidate cached challenges
   - Audit recent verifications

### Security Vulnerability Disclosure

**Process**:
1. Email: security@unlinkability.dev
2. 90-day coordinated disclosure
3. CVE assignment
4. Public advisory after patch
5. Credit to researcher

## Recommended Deployment Configuration

```yaml
# Production security settings
security:
  tls:
    min_version: "1.3"
    ciphersuites:
      - TLS_AES_256_GCM_SHA384
      - TLS_CHACHA20_POLY1305_SHA256
  
  keys:
    issuer:
      type: hsm
      provider: aws-cloudhsm
      rotation_days: 90
    
    holder:
      storage: encrypted_keychain
      unlock: biometric
  
  rate_limiting:
    requests_per_minute: 100
    burst: 20
  
  logging:
    level: info
    retention_days: 2555  # 7 years
    encryption: aes256
```

## Security Checklist

Before Production:

- [ ] Security audit by external firm
- [ ] Penetration testing completed
- [ ] Fuzz testing on all crypto inputs
- [ ] Key management procedures documented
- [ ] Incident response plan prepared
- [ ] Rate limiting implemented
- [ ] Audit logging enabled
- [ ] TLS 1.3 enforced
- [ ] Dependencies scanned for vulnerabilities
- [ ] Backup and recovery tested
- [ ] Compliance review completed
- [ ] Security training for operators

## References

- [OWASP Cryptographic Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
- [NIST SP 800-57: Key Management](https://csrc.nist.gov/publications/detail/sp/800-57-part-1/rev-5/final)
- [BBS+ Security Analysis](https://eprint.iacr.org/2016/663.pdf)
