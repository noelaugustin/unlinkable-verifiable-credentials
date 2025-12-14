# Architecture Overview

## System Design

The Unlinkable Verifiable Credentials system consists of three main components:

```
┌─────────────┐         ┌─────────────┐         ┌─────────────┐
│   Issuer    │────────▶│   Holder    │────────▶│  Verifier   │
│   Service   │         │   (Wallet)  │         │   Service   │
└─────────────┘         └─────────────┘         └─────────────┘
     │                       │                         │
     │                       │                         │
     ▼                       ▼                         ▼
┌─────────────┐         ┌─────────────┐         ┌─────────────┐
│  Issuance   │         │   Master    │         │Deduplication│
│   Records   │         │   Secret    │         │   Cache     │
└─────────────┘         └─────────────┘         └─────────────┘
```

## Components

### 1. Issuer Service

**Responsibility**: Issue verifiable credentials to holders

**Key Operations**:
- Generate BBS+ keypairs
- Sign credentials over multiple attributes
- Maintain issuance audit trail
- Seal identity information for recovery

**Technology**:
- HTTP/gRPC API
- PostgreSQL for persistence
- HSM for key protection (production)

### 2. Holder (Wallet)

**Responsibility**: Store credentials and generate presentations

**Key Operations**:
- Generate and store master secret
- Request credentials from issuers
- Generate presentations (3 modes)
- Manage user consent for deduplication
- Create verifier-scoped pseudonyms

**Technology**:
- CLI tool (current)
- Mobile app (future)
- Encrypted local storage

### 3. Verifier Service

**Responsibility**: Request and verify credential presentations

**Key Operations**:
- Define presentation policies
- Generate challenges
- Verify BBS+ proofs
- Track deduplication signals (when authorized)
- Enforce policy requirements

**Technology**:
- HTTP/gRPC API
- Redis for session/challenge storage
- Policy engine

## Data Flow

### Credential Issuance Flow

```
1. Holder generates keypair
2. Holder → Issuer: Credential request + public key
3. Issuer validates request
4. Issuer creates credential with attributes
5. Issuer signs with BBS+ over all attributes
6. Issuer seals identity information (encryption)
7. Issuer → Holder: Signed credential
8. Holder stores credential in wallet
```

### Presentation Flow (Mode A - Unlinkable)

```
1. Verifier generates challenge
2. Verifier → Holder: Presentation request (mode=unlinkable)
3. Holder loads credential
4. Holder generates BBS+ proof (selective disclosure)
5. Holder generates ZKP for predicates
6. Holder → Verifier: Presentation (no pseudonym)
7. Verifier validates BBS+ proof
8. Verifier validates ZKP
9. Verifier checks challenge freshness
10. Verifier: Accept or Reject
```

### Presentation Flow (Mode B - Optional Dedup)

```
1-2. Same as Mode A
3. Holder loads credential
4. Wallet prompts user: "Allow deduplication?"
5a. User declines → Mode A flow
5b. User accepts → Continue
6. Holder generates verifier-scoped pseudonym
   pseudonym = PRF(master_secret, verifier_id)
7. Holder generates presentation with pseudonym
8. Holder → Verifier: Presentation + pseudonym
9-10. Verifier validates proof and stores pseudonym
```

### Presentation Flow (Mode C - Required Dedup)

```
1-2. Same as Mode B
3. Wallet shows WARNING to user
4. User must accept or abort
5. If accepted: generate pseudonym (mandatory)
6-10. Same as Mode B
```

## Cryptographic Architecture

### BBS+ Signatures

**Purpose**: Enable selective disclosure with unlinkability

**Properties**:
- Multi-message signatures
- Selective disclosure proofs
- Unlinkable presentations
- Efficient verification

**Implementation**:
- Curve: BN254 or BLS12-381
- Signature: `(A, e, s)` where `A = g^(1/(sk+e)) * ...`
- Proof: Zero-knowledge proof of signature possession

### Zero-Knowledge Proofs (ZKPs)

**Purpose**: Prove predicates without revealing values

**Properties**:
- Completeness: Valid proofs always verify
- Soundness: Invalid proofs never verify
- Zero-knowledge: Verifier learns nothing beyond predicate truth

**Implementation**:
- Library: gnark (ZK-SNARKs)
- Circuits: Custom circuits for age, date, set membership
- Proving system: Groth16 or PLONK

### Verifier-Scoped Pseudonyms

**Purpose**: Enable deduplication without cross-service linkability

**Properties**:
- Deterministic per verifier
- Unlinkable across verifiers
- Optionally time-bounded
- Purpose-bound when needed

**Implementation**:
```
pseudonym = HMAC-SHA256(master_secret, verifier_id || purpose || time_period)
```

### Identity Escrow

**Purpose**: Enable deanonymization with proper authorization

**Properties**:
- Encrypted with issuer/authority keys
- Requires threshold approval (optional)
- Audit trail for all recovery events
- Verifiable encryption

**Implementation**:
- ElGamal encryption over elliptic curves
- Threshold decryption with Shamir's Secret Sharing
- Signed recovery requests

## Security Architecture

### Trust Model

**Trusted**:
- Issuer (for credential validity)
- Holder's device (for key protection)

**Untrusted**:
- Verifiers (may collude)
- Network observers
- Other holders

### Security Properties

1. **Unlinkability**: Two presentations to different verifiers are indistinguishable
2. **Selective Disclosure**: Only requested attributes are revealed
3. **Non-Repudiation**: Holder cannot deny creating a presentation
4. **Forward Security**: Compromised master secret doesn't affect past presentations
5. **Replay Protection**: Challenges prevent replay attacks

### Attack Resistance

| Attack | Mitigation |
|--------|------------|
| Verifier collusion | Verifier-scoped pseudonyms |
| Network surveillance | No stable identifiers |
| Replay attacks | Challenge-response protocol |
| Timing attacks | Constant-time crypto |
| Man-in-the-middle | TLS + signed requests |

## Scalability

### Issuer

- **Bottleneck**: Database writes for issuance records
- **Solution**: Connection pooling, read replicas, async logging
- **Throughput**: ~100 credentials/sec (single instance)

### Holder

- **Storage**: ~1KB per credential
- **Presentation**: 1-2 seconds including ZKP generation
- **Scalability**: Client-side, no coordination needed

### Verifier

- **Bottleneck**: Proof verification (CPU-bound)
- **Solution**: Horizontal scaling, verification caching
- **Throughput**: ~50 verifications/sec per core

## Deployment Architecture

### Development

```
┌──────────────────────────────────────────┐
│           Developer Machine              │
│                                          │
│  ┌────────┐  ┌────────┐  ┌────────┐   │
│  │ Issuer │  │ Wallet │  │Verifier│   │
│  └────────┘  └────────┘  └────────┘   │
│      │           │            │         │
│      └───────────┴────────────┘         │
│              SQLite                      │
└──────────────────────────────────────────┘
```

### Production

```
                    Internet
                       │
         ┌─────────────┼─────────────┐
         │             │             │
    ┌────▼───┐    ┌───▼────┐   ┌───▼────┐
    │ Issuer │    │ Wallet │   │Verifier│
    │  Load  │    │  Apps  │   │  Load  │
    │Balancer│    │        │   │Balancer│
    └────┬───┘    └────────┘   └───┬────┘
         │                          │
    ┌────▼────────┐         ┌──────▼─────┐
    │   Issuer    │         │  Verifier  │
    │  Instances  │         │  Instances │
    └────┬────────┘         └──────┬─────┘
         │                          │
    ┌────▼────────┐         ┌──────▼─────┐
    │ PostgreSQL  │         │   Redis    │
    │  (Primary)  │         │  Cluster   │
    └─────────────┘         └────────────┘
         │
    ┌────▼────────┐
    │ PostgreSQL  │
    │  (Replica)  │
    └─────────────┘
```

## Module Structure

```
pkg/
├── credential/          # Credential data structures
│   ├── credential.go    # Core types
│   └── validation.go    # Validation logic
│
├── crypto/              # Cryptographic primitives
│   ├── bbsplus/        # BBS+ signatures
│   │   ├── keypair.go
│   │   ├── signature.go
│   │   └── proof.go
│   ├── zkp/            # Zero-knowledge proofs
│   │   ├── circuits.go
│   │   └── prover.go
│   ├── prf/            # Pseudorandom functions
│   │   └── pseudonym.go
│   ├── commitment/     # Commitment schemes
│   └── rand/           # Secure randomness
│
├── protocol/            # Protocol implementations
│   ├── issuance/       # Credential issuance
│   ├── presentation/   # Presentation generation
│   └── verification/   # Proof verification
│
└── policy/              # Policy engine
    └── policy.go        # Deduplication policies
```

## Extension Points

### Custom Attribute Types

Add new attribute types by extending `AttributeValue`:

```go
type AttributeValue struct {
    Type  AttributeType
    Value interface{}
}

// Add new type
const TypeCustom AttributeType = 100
```

### Custom Predicates

Add new predicate operators:

```go
type PredicateOperator int

const (
    OpCustom PredicateOperator = 100
)
```

### Custom Presentation Modes

Extend beyond the 3 base modes:

```go
const (
    ModeCustom DeduplicationMode = 100
)
```

## Future Enhancements

1. **Mobile Wallets**: iOS and Android apps using gomobile
2. **Hardware Security**: TPM/Secure Enclave integration
3. **Revocation**: Privacy-preserving credential revocation
4. **Delegation**: Delegate presentation authority to others
5. **Batch Verification**: Verify multiple presentations efficiently
6. **Cross-Chain**: Blockchain-anchored credentials
7. **Biometric Binding**: Bind credentials to biometric identifiers

## References

- [BBS+ Signatures](https://identity.foundation/bbs-signature/)
- [gnark Documentation](https://docs.gnark.consensys.net/)
- [Verifiable Credentials Data Model](https://www.w3.org/TR/vc-data-model/)
