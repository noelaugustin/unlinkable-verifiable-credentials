# Issuer Service

HTTP API service for issuing unlinkable verifiable credentials using BBS+ signatures.

## Features

- **Credential Issuance**: Issue credentials with custom attributes
- **BBS+ Signatures**: Cryptographically secure signatures supporting selective disclosure
- **RESTful API**: Simple HTTP/JSON interface
- **Graceful Shutdown**: Proper signal handling and resource cleanup

## API Endpoints

### POST /api/v1/credentials/issue
Issue a new credential.

**Request:**
```json
{
  "holder_id": "alice-123",
  "type": "government_id",
  "attributes": {
    "name": "Alice Smith",
    "age": 28,
    "country": "USA"
  },
  "valid_days": 365
}
```

**Response:**
```json
{
  "credential": {
    "ID": "uuid",
    "Type": "government_id",
    "IssuerID": "demo-issuer",
    "HolderID": "alice-123",
    "Attributes": {...},
    "IssuedAt": "2024-12-14T...",
    "ExpiresAt": "2025-12-14T..."
  },
  "signature": {...},
  "public_key": {...}
}
```

### GET /api/v1/public-key
Get the issuer's public key for signature verification.

**Response:**
```json
{
  "issuer_id": "demo-issuer",
  "public_key": {...}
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
go build -o bin/issuer ./cmd/issuer
```

## Running

```bash
./bin/issuer --port 3000 --issuer-id "my-issuer" --messages 20
```

**Flags:**
- `--port`: HTTP server port (default: 8080)
- `--issuer-id`: Issuer identifier (default: "default-issuer")
- `--messages`: Maximum number of messages for BBS+ signature (default: 20)

## Testing

```bash
# Run all tests
go test ./pkg/issuer -v

# Test the running service
curl http://localhost:3000/health

# Issue a credential
curl -X POST http://localhost:3000/api/v1/credentials/issue \
  -H "Content-Type: application/json" \
  -d '{
    "holder_id": "test-user",
    "type": "id_card",
    "attributes": {"name": "Test User", "age": 25},
    "valid_days": 365
  }'
```

## Architecture

```
pkg/issuer/
├── service.go       - Business logic for credential issuance
├── service_test.go  - Unit tests for service
├── server.go        - HTTP server and request handlers
└── server_test.go   - HTTP handler tests

cmd/issuer/
└── main.go          - Executable entry point
```

## Implementation Details

### Service Layer (`service.go`)
- `IssueCredential()`: Main issuance logic
  - Validates request
  - Creates credential with metadata
  - Adds attributes with type inference
  - Signs with BBS+
- `prepareMessagesForSigning()`: Converts credential to byte arrays
- `ValidateCredentialRequest()`: Input validation

### HTTP Server (`server.go`)
- Standard library `net/http`
- JSON request/response encoding
- Proper error handling with HTTP status codes
- Health check endpoint

### Default Behavior
- Valid days: 365 if not specified
- Maximum valid days: 3650 (10 years)
- Public attributes: age, country, type, role, level
- Private attributes: All others (name, SSN, etc.)

## Next Steps

- [ ] Add configuration file support
- [ ] Add persistent key storage
- [ ] Add credential revocation
- [ ] Add rate limiting
- [ ] Add audit logging
- [ ] Add database integration for issued credentials
- [ ] Add metrics/monitoring endpoints

## Related

- See `pkg/crypto/bbsplus/` for BBS+ signature implementation
- See `pkg/credential/` for credential data structures
- See `TODO.md` for overall project roadmap
