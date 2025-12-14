package wallet

import (
	"os"
	"testing"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	// Check wallet file exists
	_, err = os.Stat(walletPath)
	assert.NoError(t, err)
}

func TestInit_AlreadyExists(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	// Try to init again
	err = Init(walletPath, "test-password")
	assert.Equal(t, ErrWalletExists, err)
}

func TestLoad(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	// Init wallet
	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	// Load wallet
	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)
	assert.NotNil(t, w)
	assert.NotNil(t, w.masterSecret)
	assert.NotNil(t, w.holderKey)
	assert.Len(t, w.masterSecret, 32)
}

func TestLoad_WrongPassword(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	// Init wallet
	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	// Load with wrong password
	_, err = Load(walletPath, "wrong-password")
	assert.Equal(t, ErrInvalidPassword, err)
}

func TestLoad_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/nonexistent.json"

	_, err := Load(walletPath, "test-password")
	assert.Equal(t, ErrWalletNotFound, err)
}

func TestAddCredential(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	// Init and load wallet
	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	// Create credential
	cred := &credential.Credential{
		ID:       "test-cred-1",
		Type:     "TestCredential",
		IssuerID: "test-issuer",
		HolderID: "test-holder",
	}

	// Add credential
	id, err := w.AddCredential(cred, "Test Cred")
	require.NoError(t, err)
	assert.Equal(t, "test-cred-1", id)

	// Verify credential is stored
	stored, err := w.GetCredential(id)
	require.NoError(t, err)
	assert.Equal(t, cred.ID, stored.ID)
	assert.Equal(t, cred.Type, stored.Type)
}

func TestAddCredential_Nil(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	_, err = w.AddCredential(nil, "")
	assert.Error(t, err)
}

func TestGetCredential_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	_, err = w.GetCredential("nonexistent")
	assert.Equal(t, ErrCredentialNotFound, err)
}

func TestListCredentials(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	// Add multiple credentials
	for i := 1; i <= 3; i++ {
		cred := &credential.Credential{
			ID:       "cred-" + string(rune('0'+i)),
			Type:     "TestCredential",
			IssuerID: "test-issuer",
			HolderID: "test-holder",
		}
		_, err := w.AddCredential(cred, "")
		require.NoError(t, err)
	}

	// List credentials
	creds := w.ListCredentials()
	assert.Len(t, creds, 3)
}

func TestDeleteCredential(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	// Add credential
	cred := &credential.Credential{
		ID:       "test-cred-1",
		Type:     "TestCredential",
		IssuerID: "test-issuer",
		HolderID: "test-holder",
	}
	id, err := w.AddCredential(cred, "")
	require.NoError(t, err)

	// Delete credential
	err = w.DeleteCredential(id)
	require.NoError(t, err)

	// Verify deleted
	_, err = w.GetCredential(id)
	assert.Equal(t, ErrCredentialNotFound, err)
}

func TestDeleteCredential_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	err = w.DeleteCredential("nonexistent")
	assert.Equal(t, ErrCredentialNotFound, err)
}

func TestSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	// Init wallet
	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	// Load and add credential
	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	cred := &credential.Credential{
		ID:       "test-cred-1",
		Type:     "TestCredential",
		IssuerID: "test-issuer",
		HolderID: "test-holder",
		IssuedAt: time.Now(),
	}
	_, err = w.AddCredential(cred, "My Credential")
	require.NoError(t, err)

	// Save wallet
	err = w.Save("test-password")
	require.NoError(t, err)

	// Load again
	w2, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	// Verify credential persisted
	stored, err := w2.GetCredential("test-cred-1")
	require.NoError(t, err)
	assert.Equal(t, "test-cred-1", stored.ID)
	assert.Equal(t, "TestCredential", stored.Type)
}

func TestGetMasterSecret(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	secret := w.GetMasterSecret()
	assert.Len(t, secret, 32)
}

func TestGetHolderKey(t *testing.T) {
	tmpDir := t.TempDir()
	walletPath := tmpDir + "/wallet.json"

	err := Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := Load(walletPath, "test-password")
	require.NoError(t, err)

	key := w.GetHolderKey()
	assert.NotNil(t, key)
	assert.NotNil(t, key.D)
	assert.NotNil(t, key.PublicKey.X)
	assert.NotNil(t, key.PublicKey.Y)
}
