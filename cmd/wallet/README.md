# Wallet CLI

The Wallet CLI is a command-line tool for managing unlinkable verifiable credentials. It provides secure storage, credential management, and presentation generation with full support for all three deduplication modes.

## Features

- **Secure Storage**: AES-GCM encryption with PBKDF2 key derivation (100k iterations)
- **Credential Management**: Add, list, and delete credentials
- **Presentation Generation**: Create presentations with selective disclosure and consent
- **Three Deduplication Modes**: Unlinkable, Optional, Required
- **Verifier Integration**: Automatic challenge fetching from verifier endpoints
- **Password Protection**: Encrypted master secret and holder keys

## Installation

```bash
go build -o bin/wallet ./cmd/wallet
```

## Quick Start

### 1. Initialize Wallet

Create a new encrypted wallet:

```bash
./bin/wallet init
# or specify custom path
./bin/wallet init --path ~/my-wallet.json
```

You'll be prompted for a password. **Keep this password safe** - it cannot be recovered!

### 2. Add a Credential

Add a credential from a JSON file (e.g., received from issuer):

```bash
./bin/wallet add --file credential.json --nickname "My ID Card"
```

### 3. List Credentials

View all stored credentials:

```bash
./bin/wallet list
```

Output:
```
Stored Credentials
==================

ID:       abc123...
Nickname: My ID Card
Type:     government_id
Issuer:   demo-issuer
Added:    2024-12-14 10:30:00
Expires:  2025-12-14 10:30:00
Status:   ✅ Valid

Total: 1 credential(s)
```

### 4. Generate Presentation

Create a presentation for a verifier:

```bash
# With verifier URL (automatic challenge fetch)
./bin/wallet present \
  --credential abc123... \
  --verifier-url http://localhost:8081 \
  --attrs age,country \
  --mode unlinkable \
  --output presentation.json

# With verifier ID (manual challenge)
./bin/wallet present \
  --credential abc123... \
  --verifier my-verifier \
  --attrs age,country \
  --mode optional
```

### 5. Delete Credential

Remove a credential from the wallet:

```bash
./bin/wallet delete --credential abc123...
```

## Commands

### init

Initialize a new wallet.

```bash
wallet init [--path PATH]
```

**Flags:**
- `--path`: Wallet file path (default: `~/.wallet/wallet.json`)

**Environment Variables:**
- `WALLET_PATH`: Default wallet path

### add

Add a credential to the wallet.

```bash
wallet add --file FILE [--nickname NAME] [--path PATH]
```

**Flags:**
- `--file`: Credential JSON file (required)
- `--nickname`: Optional nickname for the credential
- `--path`: Wallet file path

### list

List all stored credentials.

```bash
wallet list [--path PATH]
```

**Flags:**
- `--path`: Wallet file path

### present

Generate a presentation for a verifier.

```bash
wallet present --credential ID [--verifier-url URL | --verifier ID] [options]
```

**Flags:**
- `--credential`: Credential ID (required)
- `--verifier-url`: Verifier URL for automatic challenge fetch
- `--verifier`: Verifier ID for manual challenge
- `--attrs`: Comma-separated list of attributes to disclose
- `--mode`: Presentation mode: `unlinkable`, `optional`, `required` (default: `unlinkable`)
- `--output`: Output file (default: stdout)
- `--path`: Wallet file path

**Presentation Modes:**

1. **Unlinkable** (default): Maximum privacy, no tracking across presentations
   ```bash
   --mode unlinkable
   ```

2. **Optional**: User can consent to allow tracking for this verifier
   ```bash
   --mode optional
   ```
   You'll be prompted for consent when generating the presentation.

3. **Required**: Mandatory tracking (e.g., for compliance)
   ```bash
   --mode required
   ```
   A warning will be displayed before generation.

### delete

Delete a credential from the wallet.

```bash
wallet delete --credential ID [--path PATH]
```

**Flags:**
- `--credential`: Credential ID (required)
- `--path`: Wallet file path

### version

Show version information.

```bash
wallet version
```

## Usage Examples

### Complete Flow

```bash
# 1. Initialize wallet
./bin/wallet init
Enter wallet password: ****
Confirm password: ****
✅ Wallet initialized successfully

# 2. Request credential from issuer (manual step - use curl or HTTP client)
curl -X POST http://localhost:8080/api/v1/credentials/issue \
  -H "Content-Type: application/json" \
  -d '{
    "holder_id": "alice-123",
    "type": "government_id",
    "attributes": {"age": 25, "country": "USA"},
    "valid_days": 365
  }' > credential.json

# 3. Add credential to wallet
./bin/wallet add --file credential.json --nickname "Gov ID"
Enter wallet password: ****
✅ Credential added successfully

# 4. List credentials
./bin/wallet list
Enter wallet password: ****
[credentials displayed]

# 5. Present to verifier with automatic challenge
./bin/wallet present \
  --credential [ID from list] \
  --verifier-url http://localhost:8081 \
  --attrs age \
  --mode unlinkable \
  --output presentation.json
Enter wallet password: ****
✅ Received challenge from verifier default-verifier
✅ Presentation saved to presentation.json

# 6. Verify presentation (manual step - send to verifier)
curl -X POST http://localhost:8081/api/v1/presentations/verify \
  -H "Content-Type: application/json" \
  -d @presentation.json
```

### Multi-Verifier Scenario

```bash
# Present to Verifier A (unlinkable)
./bin/wallet present \
  --credential [ID] \
  --verifier-url http://verifier-a:8081 \
  --attrs age,country \
  --mode unlinkable

# Present to Verifier B (unlinkable)
./bin/wallet present \
  --credential [ID] \
  --verifier-url http://verifier-b:8081 \
  --attrs age \
  --mode unlinkable

# Result: Verifier A and B cannot link these presentations!
```

### Consent-Based Tracking

```bash
# Present with optional deduplication
./bin/wallet present \
  --credential [ID] \
  --verifier my-bank \
  --attrs age,country \
  --mode optional

# Output:
# ⚠️  Deduplication Consent Required
# 
# The verifier 'my-bank' requests optional deduplication.
# If you consent, this verifier can track your presentations.
# 
# Do you consent? (yes/no): yes
# 
# ✅ Presentation saved to presentation.json
# 📝 Deduplication Signal: abc123...
#    (This verifier can track you across presentations)
```

## Security Considerations

### Password Security

- **Password-based encryption**: Wallet is encrypted with AES-GCM using a key derived from your password
- **Key derivation**: PBKDF2 with 100,000 iterations and SHA-256
- **No password recovery**: If you forget your password, the wallet cannot be recovered
- **Secure input**: Passwords are hidden during entry (uses `golang.org/x/term`)

### File Permissions

- Wallet files are created with `0600` permissions (read/write for owner only)
- Wallet directory is created with `0700` permissions (full access for owner only)

### Master Secret

- A 32-byte master secret is generated during wallet initialization
- Used for generating verifier-scoped pseudonyms in optional/required modes
- Encrypted and never stored in plaintext

### Holder Key

- ECDSA P-256 keypair generated during initialization
- Used to bind credentials to the holder
- Encrypted private key stored in wallet

## Storage Format

The wallet is stored as an encrypted JSON file:

```json
{
  "encrypted_master_secret": "...",
  "encrypted_holder_key": "...",
  "credentials": {
    "cred-id-1": {
      "credential": { ... },
      "added_at": "2024-12-14T10:30:00Z",
      "nickname": "My ID"
    }
  },
  "salt": "...",
  "created_at": "2024-12-14T10:00:00Z"
}
```

## Troubleshooting

### "wallet already exists"

The wallet file already exists at the specified path. Use a different path or delete the existing wallet.

### "wallet not found"

No wallet exists at the specified path. Run `wallet init` first.

### "invalid password"

The password you entered is incorrect. Wallet decryption failed.

### "credential not found"

The credential ID doesn't exist in the wallet. Use `wallet list` to see available credentials.

### "Error getting challenge from verifier"

The verifier URL is unreachable or returned an error. Check:
- Verifier is running
- URL is correct (should end with base URL, not `/challenge`)
- Network connectivity

## Environment Variables

- `WALLET_PATH`: Default wallet file path
  ```bash
  export WALLET_PATH=~/my-custom-wallet.json
  ./bin/wallet list
  ```

## Architecture

### Components

1. **Storage Layer** (`pkg/wallet/storage.go`)
   - Encrypted wallet management
   - Credential CRUD operations
   - Password-based encryption/decryption

2. **CLI Layer** (`cmd/wallet/main.go`)
   - Command parsing and validation
   - User interaction (password input, consent prompts)
   - Integration with issuer/verifier APIs
   - Presentation generation

### Dependencies

- `github.com/naugustin/unlinkability/pkg/credential` - Credential structures
- `github.com/naugustin/unlinkability/pkg/policy` - Deduplication modes
- `github.com/naugustin/unlinkability/pkg/protocol/presentation` - Presentation generation
- `golang.org/x/crypto/pbkdf2` - Key derivation
- `golang.org/x/term` - Secure password input

## Future Enhancements

- [ ] Request credentials directly from issuer API
- [ ] Export/import wallet backups
- [ ] Configuration file support
- [ ] Multiple wallet profiles
- [ ] Credential metadata editing
- [ ] Credential search/filtering
- [ ] Interactive TUI mode
- [ ] Auto-renewal reminders
- [ ] Batch operations
- [ ] Credential templates

## License

See LICENSE file in the root directory.
