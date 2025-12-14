# Unlinkable Verifiable Credentials with Optional Deduplication
## Final Product & Protocol Specification

---

## 1. Purpose

This document specifies a privacy-preserving credential system that enables:

- **Strong unlinkability by default**
- **Selective disclosure of attributes**
- **Optional, verifier-scoped deduplication**
- **Policy-driven required deduplication**
- **Controlled deanonymization by the issuer**
- **Cryptographic accountability without global identifiers**

The system is designed to support real-world use cases such as:
- banking and telecom abuse prevention
- regulatory compliance
- anonymous access and check-ins
- consent-based personalization

without enabling cross-service tracking.

---

## 2. Core Design Principle (READ THIS FIRST)

> **Unlinkability is the default.  
> Deduplication is an explicit, opt-in capability.  
> Identity recovery is exceptional and governed.**

If deduplication “just happens”, the system is broken.

---

## 3. Actors & Roles

### 3.1 Issuer
- Issues credentials
- Defines credential semantics
- Maintains issuance records (Option A)
- Or holds / participates in escrow keys (Option B)
- Does **not** participate in routine verification

### 3.2 Holder
- Controls the credential
- Decides what to disclose
- Decides whether to enable deduplication (when optional)
- Must be explicitly informed when deduplication is required

### 3.3 Verifier
- Requests proofs
- Declares deduplication requirements
- Must not infer identity
- Must not correlate outside approved scope

### 3.4 Optional Authorities
- Escrow key holders
- Regulators / courts
- Participate only in deanonymization

---

## 4. Threat Model (Explicit)

The system assumes:
- Verifiers may be curious or colluding
- Verifiers may store all transcripts
- Network observers exist
- Issuers are governed but powerful

The system **does not** protect against:
- A fully malicious issuer
- Device fingerprinting outside the protocol
- User coercion outside wallet UX safeguards

---

## 5. Core Properties

### 5.1 Unlinkability
No verifier can determine whether two presentations come from the same holder unless the holder **explicitly enables deduplication for that verifier**.

### 5.2 Selective Disclosure
Only requested attributes are revealed. Hidden attributes remain undiscoverable by inference.

### 5.3 Non-Correlation
Presentations contain no stable identifiers, serial numbers, or reusable ciphertexts.

---

## 6. Credential Structure (Conceptual)

Each credential contains:
- Public attributes (e.g. age, country)
- Hidden attributes
- A **sealed identity component**
- Issuer authenticity protection
- Holder-bound usage capability

**No component of the credential is ever presented verbatim.**

---

## 7. Presentation Modes (CRITICAL)

The system supports **three mutually exclusive presentation modes**.

### 7.1 Mode A — Pure Unlinkable Presentation (Default)

**Used for:**
- Hotel check-in
- Age verification
- Access control
- One-time eligibility checks

**Verifier learns:**
- Requested attributes are valid
- Credential is authentic

**Verifier cannot learn:**
- Whether they have seen this user before
- Any stable identifier

This mode **must be the default**.

---

### 7.2 Mode B — Optional Deduplication (User-Volunteered)

**Used for:**
- Loyalty programs
- Optional fraud reduction
- Personalization with consent

**Flow:**
1. Verifier declares: “Deduplication supported but optional”
2. Wallet explicitly asks user for consent
3. User opts in
4. Holder generates a **verifier-scoped deduplication signal**

**Verifier learns:**
- “This is the same user as before *for me*”

**Verifier still cannot learn:**
- Identity
- Cross-verifier linkage
- Credential identifier

---

### 7.3 Mode C — Required Deduplication (Policy-Enforced)

**Used for:**
- Banks
- Telecom providers
- Financial quotas
- Abuse prevention
- Regulatory compliance

**Flow:**
1. Verifier declares: “Deduplication required”
2. Wallet shows a clear warning to user
3. User accepts or aborts

**Verifier learns:**
- “This is the same user as before *within my service*”

**Verifier still cannot learn:**
- Identity
- Activity at other verifiers
- Government ID

---

## 8. Deduplication Design (VERY IMPORTANT)

### 8.1 What Deduplication Is NOT
- NOT identity
- NOT a credential ID
- NOT a serial number
- NOT reusable across verifiers

### 8.2 What Deduplication IS
A **verifier-scoped, purpose-bound, consented same-user signal**.

Properties:
- Unique per verifier
- Optional per purpose
- Cryptographically unlinkable elsewhere
- Rotatable (time-bound if desired)

---

## 9. Verifier Deduplication Policy Declaration

Verifiers must declare deduplication requirements explicitly:

```text
Requested attributes:
- Age ≥ 18

Deduplication:
- Optional
