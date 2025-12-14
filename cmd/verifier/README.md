# Verifier Service

The Verifier Service is responsible for verifying credential presentations submitted by users. It implements a challenge-response protocol to ensure presentation freshness and supports multiple deduplication modes for privacy-preserving verification.

## Features

- **Challenge-Response Protocol**: Generates random challenges to prevent replay attacks
- **Challenge Management**: Automatic expiration and cleanup of expired challenges
- **BBS+ Proof Verification**: Verifies selective disclosure proofs with unlinkability
- **Deduplication Tracking**: Supports linkable, pseudonymous, and unlinkable modes
- **Policy Enforcement**: Validates predicate proofs (age verification, range checks, etc.)
- **RESTful API**: Clean HTTP endpoints for integration

## API Endpoints

### POST /api/v1/presentations/challenge

Creates a verification challenge that must be included in the presentation.

**Request:**
```json
{
  "required_attributes": ["age", "country"],
  "predicates": [
    {
      "attribute": "age",
      "operator": ">=",
      "value": 18
    }
  ],
  "deduplication_mode": "unlinkable",
  "purpose": "Age verification for service access"
}
```

**Response:**
```json
{
  "challenge_id": "550e8400-e29b-41d4-a716-446655440000",
  "challenge": "a1b2c3d4e5f6...",
  "verifier_id": "default-verifier",
  "deduplication_mode": "unlinkable",
  "expires_at": "2024-01-15T10:30:00Z"
}
```

### POST /api/v1/presentations/verify

Verifies a credential presentation against a challenge.

**Request:**
```json
{
  "challenge_id": "550e8400-e29b-41d4-a716-446655440000",
  "presentation": {
    "credential_type": "NationalID",
    "challenge": "a1b2c3d4e5f6...",
    "disclosed_attributes": {
      "age": {"type": "int", "value": 25},
      "country": {"type": "string", "value": "US"}
    },
    "proof": { ... }
  },
  "issuer_public_key": { ... }
}
```

**Response:**
```json
{
  "valid": true,
  "credential_type": "NationalID",
  "disclosed_attributes": {
    "age": 25,
    "country": "US"
  },
  "deduplication_signal": "pseudonym_abc123...",
  "is_new_user": true,
  "errors": []
}
```

### GET /api/v1/verifier-id

Returns the verifier's unique identifier.

**Response:**
```json
{
  "verifier_id": "default-verifier"
}
```

### GET /health

Health check endpoint.

**Response:**
```json
{
  "status": "ok"
}
```

## Building

```bash
# Build the verifier executable
go build -o bin/verifier cmd/verifier/main.go

# Run tests
go test ./pkg/verifier -v
```

## Running

```bash
# Start with default settings (port 8081)
./bin/verifier

# Customize settings
./bin/verifier \
  --port 8081 \
  --verifier-id "my-verifier" \
  --challenge-timeout 10m
```

**Command-line flags:**
- `--port`: HTTP server port (default: 8081)
- `--verifier-id`: Unique identifier for this verifier (default: "default-verifier")
- `--challenge-timeout`: Challenge expiration duration (default: 5m)

## Architecture

### Service Layer (`pkg/verifier/service.go`)

The core service manages:
- **Challenge Generation**: Creates cryptographically secure random challenges
- **Challenge Storage**: In-memory map with automatic cleanup
- **Presentation Verification**: Multi-step validation process
- **Deduplication Tracking**: Maintains pseudonym database

**Verification Flow:**
1. Check challenge exists and hasn't expired
2. Verify challenge bytes match
3. Verify all required attributes are disclosed
4. Verify BBS+ proof cryptographically
5. Check deduplication signal (if required)
6. Validate predicate proofs
7. Clean up used challenge

### HTTP Server (`pkg/verifier/server.go`)

RESTful API server with:
- JSON request/response handling
- Proper error responses
- Content-Type headers
- Route handling via http.ServeMux

### Main Executable (`cmd/verifier/main.go`)

Production-ready server with:
- Command-line flag parsing
- Graceful shutdown (SIGINT/SIGTERM)
- HTTP server timeouts
- Structured logging

## Implementation Details

### Deduplication Modes

1. **Unlinkable**: No deduplication, maximum privacy
2. **Pseudonymous**: Track pseudonyms across presentations
3. **Linkable**: Direct identifier tracking

### Challenge Timeout

Challenges automatically expire after the configured timeout (default 5 minutes). Expired challenges are cleaned up on:
- Access attempts
- Periodic cleanup (triggered by new challenge creation)

### Thread Safety

- Service uses `sync.RWMutex` for concurrent challenge access
- Safe for multiple goroutines

### Testing

Comprehensive test coverage:
- Service logic tests (13 tests)
- HTTP handler tests (9 tests)
- Challenge lifecycle tests
- Error case handling
- Timeout validation
- Deduplication tracking

Run tests:
```bash
go test ./pkg/verifier -v
```

## Example Usage

```bash
# Terminal 1: Start verifier
./bin/verifier --port 8081 --verifier-id "my-verifier"

# Terminal 2: Create challenge
curl -X POST http://localhost:8081/api/v1/presentations/challenge \
  -H "Content-Type: application/json" \
  -d '{
    "required_attributes": ["age"],
    "predicates": [{"attribute": "age", "operator": ">=", "value": 18}],
    "deduplication_mode": "unlinkable"
  }'

# Response:
# {
#   "challenge_id": "abc123...",
#   "challenge": "deadbeef...",
#   "verifier_id": "my-verifier",
#   "deduplication_mode": "unlinkable",
#   "expires_at": "2024-01-15T10:30:00Z"
# }

# Terminal 2: Verify presentation
curl -X POST http://localhost:8081/api/v1/presentations/verify \
  -H "Content-Type: application/json" \
  -d '{
    "challenge_id": "abc123...",
    "presentation": {...},
    "issuer_public_key": {...}
  }'

# Response:
# {
#   "valid": true,
#   "credential_type": "NationalID",
#   "disclosed_attributes": {"age": 25},
#   "is_new_user": true,
#   "errors": []
# }
```

## Security Considerations

- Challenges are 32 bytes of cryptographically secure randomness
- Automatic challenge expiration prevents replay attacks
- Thread-safe challenge storage prevents race conditions
- BBS+ proofs provide cryptographic unlinkability
- No sensitive data logged

## Future Enhancements

- [ ] Persistent challenge storage (Redis/database)
- [ ] Rate limiting per IP/pseudonym
- [ ] Metrics and monitoring (Prometheus)
- [ ] TLS/HTTPS support
- [ ] Admin API for challenge management
- [ ] Full ZKP predicate validation integration
