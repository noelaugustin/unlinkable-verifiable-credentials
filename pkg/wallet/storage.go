package wallet

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"golang.org/x/crypto/pbkdf2"
)

var (
	ErrWalletExists       = errors.New("wallet already exists")
	ErrWalletNotFound     = errors.New("wallet not found")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrCredentialNotFound = errors.New("credential not found")
)

// Wallet manages credentials and holder keys
type Wallet struct {
	path         string
	masterSecret []byte
	holderKey    *ecdsa.PrivateKey
	credentials  map[string]*StoredCredential
}

// StoredCredential wraps a credential with metadata
type StoredCredential struct {
	Credential *credential.Credential `json:"credential"`
	AddedAt    time.Time              `json:"added_at"`
	Nickname   string                 `json:"nickname,omitempty"`
}

// walletData is the encrypted wallet file format
type walletData struct {
	EncryptedMasterSecret []byte                       `json:"encrypted_master_secret"`
	EncryptedHolderKey    []byte                       `json:"encrypted_holder_key"`
	Credentials           map[string]*StoredCredential `json:"credentials"`
	Salt                  []byte                       `json:"salt"`
	CreatedAt             time.Time                    `json:"created_at"`
}

// Init creates a new wallet at the given path
func Init(path string, password string) error {
	// Check if wallet already exists
	if _, err := os.Stat(path); err == nil {
		return ErrWalletExists
	}

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create wallet directory: %w", err)
	}

	// Generate master secret (32 bytes)
	masterSecret := make([]byte, 32)
	if _, err := rand.Read(masterSecret); err != nil {
		return fmt.Errorf("failed to generate master secret: %w", err)
	}

	// Generate holder keypair
	holderKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("failed to generate holder key: %w", err)
	}

	// Create wallet
	w := &Wallet{
		path:         path,
		masterSecret: masterSecret,
		holderKey:    holderKey,
		credentials:  make(map[string]*StoredCredential),
	}

	// Save with encryption
	if err := w.save(password); err != nil {
		return fmt.Errorf("failed to save wallet: %w", err)
	}

	return nil
}

// Load opens an existing wallet
func Load(path string, password string) (*Wallet, error) {
	// Check if wallet exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, ErrWalletNotFound
	}

	// Read encrypted data
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read wallet: %w", err)
	}

	var wd walletData
	if err := json.Unmarshal(data, &wd); err != nil {
		return nil, fmt.Errorf("failed to parse wallet: %w", err)
	}

	// Derive encryption key from password
	key := pbkdf2.Key([]byte(password), wd.Salt, 100000, 32, sha256.New)

	// Decrypt master secret
	masterSecret, err := decrypt(wd.EncryptedMasterSecret, key)
	if err != nil {
		return nil, ErrInvalidPassword
	}

	// Decrypt holder key
	holderKeyBytes, err := decrypt(wd.EncryptedHolderKey, key)
	if err != nil {
		return nil, ErrInvalidPassword
	}

	holderKey, err := unmarshalPrivateKey(holderKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal holder key: %w", err)
	}

	return &Wallet{
		path:         path,
		masterSecret: masterSecret,
		holderKey:    holderKey,
		credentials:  wd.Credentials,
	}, nil
}

// AddCredential stores a credential in the wallet
func (w *Wallet) AddCredential(cred *credential.Credential, nickname string) (string, error) {
	if cred == nil {
		return "", errors.New("credential is nil")
	}

	id := cred.ID
	if id == "" {
		return "", errors.New("credential has no ID")
	}

	w.credentials[id] = &StoredCredential{
		Credential: cred,
		AddedAt:    time.Now(),
		Nickname:   nickname,
	}

	return id, nil
}

// GetCredential retrieves a credential by ID
func (w *Wallet) GetCredential(id string) (*credential.Credential, error) {
	stored, ok := w.credentials[id]
	if !ok {
		return nil, ErrCredentialNotFound
	}
	return stored.Credential, nil
}

// ListCredentials returns all stored credentials
func (w *Wallet) ListCredentials() []*StoredCredential {
	creds := make([]*StoredCredential, 0, len(w.credentials))
	for _, stored := range w.credentials {
		creds = append(creds, stored)
	}
	return creds
}

// DeleteCredential removes a credential from the wallet
func (w *Wallet) DeleteCredential(id string) error {
	if _, ok := w.credentials[id]; !ok {
		return ErrCredentialNotFound
	}
	delete(w.credentials, id)
	return nil
}

// GetMasterSecret returns the wallet's master secret
func (w *Wallet) GetMasterSecret() []byte {
	return w.masterSecret
}

// GetHolderKey returns the wallet's holder private key
func (w *Wallet) GetHolderKey() *ecdsa.PrivateKey {
	return w.holderKey
}

// Save persists the wallet to disk with encryption
func (w *Wallet) Save(password string) error {
	return w.save(password)
}

// save is the internal save method
func (w *Wallet) save(password string) error {
	// Generate salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	// Derive encryption key from password
	key := pbkdf2.Key([]byte(password), salt, 100000, 32, sha256.New)

	// Encrypt master secret
	encryptedMasterSecret, err := encrypt(w.masterSecret, key)
	if err != nil {
		return fmt.Errorf("failed to encrypt master secret: %w", err)
	}

	// Marshal and encrypt holder key
	holderKeyBytes, err := marshalPrivateKey(w.holderKey)
	if err != nil {
		return fmt.Errorf("failed to marshal holder key: %w", err)
	}

	encryptedHolderKey, err := encrypt(holderKeyBytes, key)
	if err != nil {
		return fmt.Errorf("failed to encrypt holder key: %w", err)
	}

	// Create wallet data
	wd := walletData{
		EncryptedMasterSecret: encryptedMasterSecret,
		EncryptedHolderKey:    encryptedHolderKey,
		Credentials:           w.credentials,
		Salt:                  salt,
		CreatedAt:             time.Now(),
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(wd, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal wallet: %w", err)
	}

	// Write to file with secure permissions
	if err := os.WriteFile(w.path, data, 0600); err != nil {
		return fmt.Errorf("failed to write wallet: %w", err)
	}

	return nil
}

// encrypt encrypts data using AES-GCM
func encrypt(plaintext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// decrypt decrypts data using AES-GCM
func decrypt(ciphertext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}

	nonce := ciphertext[:gcm.NonceSize()]
	ciphertext = ciphertext[gcm.NonceSize():]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// marshalPrivateKey converts ECDSA private key to bytes
func marshalPrivateKey(key *ecdsa.PrivateKey) ([]byte, error) {
	return key.D.Bytes(), nil
}

// unmarshalPrivateKey converts bytes to ECDSA private key
func unmarshalPrivateKey(data []byte) (*ecdsa.PrivateKey, error) {
	key := new(ecdsa.PrivateKey)
	key.PublicKey.Curve = elliptic.P256()
	key.D = new(big.Int).SetBytes(data)
	key.PublicKey.X, key.PublicKey.Y = key.PublicKey.Curve.ScalarBaseMult(data)
	return key, nil
}
