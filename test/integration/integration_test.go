package integration

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/naugustin/unlinkability/pkg/issuer"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
	"github.com/naugustin/unlinkability/pkg/verifier"
	"github.com/naugustin/unlinkability/pkg/wallet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEndToEndCredentialLifecycle tests the complete flow:
// 1. Issuer issues a credential
// 2. Holder stores it in wallet
// 3. Holder generates presentation for verifier
// 4. Verifier validates the presentation
func TestEndToEndCredentialLifecycle(t *testing.T) {
	// Setup issuer
	// Need enough messages for: ID, IssuerID, HolderID, Type, IssuedAt, ExpiresAt + attributes
	// With 3 attributes (name, age, country), that's 6 + 3*2 (name+value) = 12 messages
	issuerKeypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	require.NoError(t, err)

	issuerServer := issuer.NewServer(issuerKeypair, "test-issuer")
	issuerTS := httptest.NewServer(issuerServer)
	defer issuerTS.Close()

	// Setup verifier
	verifierServer := verifier.NewServer("test-verifier", 5*time.Minute)
	verifierTS := httptest.NewServer(verifierServer)
	defer verifierTS.Close()

	// Setup wallet
	walletPath := t.TempDir() + "/wallet.json"
	err = wallet.Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := wallet.Load(walletPath, "test-password")
	require.NoError(t, err)

	// Step 1: Issue credential
	issueReq := map[string]interface{}{
		"holder_id": "alice-123",
		"type":      "government_id",
		"attributes": map[string]interface{}{
			"name":    "Alice Smith",
			"age":     28,
			"country": "USA",
		},
		"valid_days": 365,
	}

	issueReqJSON, _ := json.Marshal(issueReq)
	resp, err := http.Post(issuerTS.URL+"/api/v1/credentials/issue", "application/json", bytes.NewReader(issueReqJSON))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var issueResp issuer.IssuanceResponse
	err = json.NewDecoder(resp.Body).Decode(&issueResp)
	require.NoError(t, err)
	resp.Body.Close()

	assert.NotNil(t, issueResp.Credential)
	assert.NotNil(t, issueResp.Signature)
	assert.NotNil(t, issueResp.PublicKey)

	// Step 2: Store in wallet
	cred := issueResp.Credential
	cred.IssuerSignature = issueResp.Signature
	cred.IssuerPublicKey = issueResp.PublicKey
	cred.HolderKey = &w.GetHolderKey().PublicKey // Set holder's public key

	credID, err := w.AddCredential(cred, "Test Credential")
	require.NoError(t, err)
	assert.NotEmpty(t, credID)

	// Retrieve credential from wallet to ensure it round-trips correctly
	cred, err = w.GetCredential(credID)
	require.NoError(t, err)

	// Step 3: Request challenge from verifier
	challengeReq := map[string]interface{}{
		"required_attributes": []string{"age", "country"},
		"deduplication_mode":  "unlinkable",
	}

	challengeReqJSON, _ := json.Marshal(challengeReq)
	resp, err = http.Post(verifierTS.URL+"/api/v1/presentations/challenge", "application/json", bytes.NewReader(challengeReqJSON))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var challengeResp verifier.ChallengeResponse
	err = json.NewDecoder(resp.Body).Decode(&challengeResp)
	require.NoError(t, err)
	resp.Body.Close()

	assert.NotEmpty(t, challengeResp.ChallengeID)
	assert.NotEmpty(t, challengeResp.Challenge)

	// Step 4: Generate presentation
	challenge, err := hex.DecodeString(challengeResp.Challenge)
	require.NoError(t, err)

	presReq := &presentation.Request{
		Challenge:           challenge,
		VerifierID:          challengeResp.VerifierID,
		RequestedAttributes: []string{"age", "country"},
		DeduplicationMode:   policy.ModeUnlinkable,
		Timestamp:           time.Now(),
	}

	generator := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret()))
	pres, err := generator.GeneratePresentation(cred, presReq, w.GetHolderKey(), true)
	require.NoError(t, err)
	assert.NotNil(t, pres)

	// Step 5: Verify presentation
	verifyReq := &verifier.VerificationRequest{
		ChallengeID:     challengeResp.ChallengeID,
		Presentation:    pres,
		IssuerPublicKey: issueResp.PublicKey,
	}

	verifyReqJSON, _ := json.Marshal(verifyReq)
	resp, err = http.Post(verifierTS.URL+"/api/v1/presentations/verify", "application/json", bytes.NewReader(verifyReqJSON))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var verifyResp verifier.VerificationResponse
	err = json.NewDecoder(resp.Body).Decode(&verifyResp)
	require.NoError(t, err)
	resp.Body.Close()

	// Assertions
	assert.True(t, verifyResp.Valid, "Presentation should be valid")
	assert.Empty(t, verifyResp.Errors, "Should have no errors")
	assert.Equal(t, "government_id", verifyResp.CredentialType)
	assert.Contains(t, verifyResp.DisclosedAttributes, "age")
	assert.Contains(t, verifyResp.DisclosedAttributes, "country")
	assert.Equal(t, "", verifyResp.DeduplicationSignal, "Unlinkable mode should have no dedup signal")
}

// TestAllPresentationModes tests all three deduplication modes
func TestAllPresentationModes(t *testing.T) {
	// Setup
	issuerKeypair, err := bbsplus.GenerateKeypairWithMessageCount(10)
	require.NoError(t, err)

	issuerService := issuer.NewService(issuerKeypair, "test-issuer")
	verifierService := verifier.NewService("test-verifier", 5*time.Minute)

	walletPath := t.TempDir() + "/wallet.json"
	err = wallet.Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := wallet.Load(walletPath, "test-password")
	require.NoError(t, err)

	// Issue credential
	issueReq := &issuer.IssuanceRequest{
		HolderID: "alice-123",
		Type:     "test_credential",
		Attributes: map[string]interface{}{
			"name": "Alice",
			"age":  25,
		},
		ValidDays: 365,
	}

	issueResp, err := issuerService.IssueCredential(issueReq)
	require.NoError(t, err)

	cred := issueResp.Credential
	cred.IssuerSignature = issueResp.Signature
	cred.IssuerPublicKey = issueResp.PublicKey
	cred.HolderKey = &w.GetHolderKey().PublicKey

	credID, err := w.AddCredential(cred, "Test")
	require.NoError(t, err)

	// Retrieve credential from wallet
	cred, err = w.GetCredential(credID)
	require.NoError(t, err)

	modes := []struct {
		name          string
		mode          policy.DeduplicationMode
		expectSignal  bool
		userConsent   bool
		shouldSucceed bool
	}{
		{"Unlinkable", policy.ModeUnlinkable, false, true, true},
		{"Optional_WithConsent", policy.ModeOptionalDedup, true, true, true},
		{"Optional_NoConsent", policy.ModeOptionalDedup, false, false, false},
		{"Required", policy.ModeRequiredDedup, true, true, true},
	}

	for _, tc := range modes {
		t.Run(tc.name, func(t *testing.T) {
			// Create challenge
			challengeReq := &verifier.PresentationRequest{
				RequiredAttributes: []string{"age"},
				DeduplicationMode:  tc.mode.String(),
			}

			challengeResp, err := verifierService.CreateChallenge(challengeReq)
			require.NoError(t, err)

			// Generate presentation
			challenge, _ := hex.DecodeString(challengeResp.Challenge)
			presReq := &presentation.Request{
				Challenge:           challenge,
				VerifierID:          challengeResp.VerifierID,
				RequestedAttributes: []string{"age"},
				DeduplicationMode:   tc.mode,
				Timestamp:           time.Now(),
			}

			pres, err := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret())).
				GeneratePresentation(cred, presReq, w.GetHolderKey(), tc.userConsent)

			if tc.shouldSucceed {
				require.NoError(t, err)
				assert.NotNil(t, pres)

				if tc.expectSignal {
					assert.NotEmpty(t, pres.DeduplicationSignal, "Should have dedup signal")
				} else {
					assert.Empty(t, pres.DeduplicationSignal, "Should not have dedup signal")
				}

				// Verify presentation
				verifyReq := &verifier.VerificationRequest{
					ChallengeID:     challengeResp.ChallengeID,
					Presentation:    pres,
					IssuerPublicKey: issueResp.PublicKey,
				}

				verifyResp, err := verifierService.VerifyPresentation(verifyReq)
				require.NoError(t, err)
				assert.True(t, verifyResp.Valid, "Presentation should be valid")
			} else {
				require.Error(t, err, "Should fail without consent")
				assert.Equal(t, presentation.ErrConsentRequired, err)
			}
		})
	}
}

// TestCrossVerifierUnlinkability ensures presentations to different verifiers cannot be linked
func TestCrossVerifierUnlinkability(t *testing.T) {
	// Setup
	issuerKeypair, err := bbsplus.GenerateKeypairWithMessageCount(10)
	require.NoError(t, err)

	issuerService := issuer.NewService(issuerKeypair, "test-issuer")

	// Create two verifiers
	verifier1 := verifier.NewService("verifier-1", 5*time.Minute)
	verifier2 := verifier.NewService("verifier-2", 5*time.Minute)

	walletPath := t.TempDir() + "/wallet.json"
	err = wallet.Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := wallet.Load(walletPath, "test-password")
	require.NoError(t, err)

	// Issue credential
	issueReq := &issuer.IssuanceRequest{
		HolderID: "alice-123",
		Type:     "test_credential",
		Attributes: map[string]interface{}{
			"name": "Alice",
			"age":  25,
		},
		ValidDays: 365,
	}

	issueResp, err := issuerService.IssueCredential(issueReq)
	require.NoError(t, err)

	cred := issueResp.Credential
	cred.IssuerSignature = issueResp.Signature
	cred.IssuerPublicKey = issueResp.PublicKey
	cred.HolderKey = &w.GetHolderKey().PublicKey

	credID, err := w.AddCredential(cred, "Test")
	require.NoError(t, err)

	// Retrieve credential from wallet
	cred, err = w.GetCredential(credID)
	require.NoError(t, err)

	// Present to Verifier 1 (unlinkable mode)
	challenge1Req := &verifier.PresentationRequest{
		RequiredAttributes: []string{"age"},
		DeduplicationMode:  "unlinkable",
	}
	challenge1Resp, err := verifier1.CreateChallenge(challenge1Req)
	require.NoError(t, err)

	challenge1, _ := hex.DecodeString(challenge1Resp.Challenge)
	pres1Req := &presentation.Request{
		Challenge:           challenge1,
		VerifierID:          "verifier-1",
		RequestedAttributes: []string{"age"},
		DeduplicationMode:   policy.ModeUnlinkable,
		Timestamp:           time.Now(),
	}

	pres1, err := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret())).
		GeneratePresentation(cred, pres1Req, w.GetHolderKey(), true)
	require.NoError(t, err)

	// Present to Verifier 2 (unlinkable mode)
	challenge2Req := &verifier.PresentationRequest{
		RequiredAttributes: []string{"age"},
		DeduplicationMode:  "unlinkable",
	}
	challenge2Resp, err := verifier2.CreateChallenge(challenge2Req)
	require.NoError(t, err)

	challenge2, _ := hex.DecodeString(challenge2Resp.Challenge)
	pres2Req := &presentation.Request{
		Challenge:           challenge2,
		VerifierID:          "verifier-2",
		RequestedAttributes: []string{"age"},
		DeduplicationMode:   policy.ModeUnlinkable,
		Timestamp:           time.Now(),
	}

	pres2, err := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret())).
		GeneratePresentation(cred, pres2Req, w.GetHolderKey(), true)
	require.NoError(t, err)

	// Verify both presentations are valid
	verify1Req := &verifier.VerificationRequest{
		ChallengeID:     challenge1Resp.ChallengeID,
		Presentation:    pres1,
		IssuerPublicKey: issueResp.PublicKey,
	}
	verify1Resp, err := verifier1.VerifyPresentation(verify1Req)
	require.NoError(t, err)
	assert.True(t, verify1Resp.Valid)

	verify2Req := &verifier.VerificationRequest{
		ChallengeID:     challenge2Resp.ChallengeID,
		Presentation:    pres2,
		IssuerPublicKey: issueResp.PublicKey,
	}
	verify2Resp, err := verifier2.VerifyPresentation(verify2Req)
	require.NoError(t, err)
	assert.True(t, verify2Resp.Valid)

	// Assert unlinkability: proofs should be different
	assert.NotEqual(t, pres1.Proof, pres2.Proof, "Proofs should be different")
	assert.Empty(t, pres1.DeduplicationSignal, "Should have no dedup signal in unlinkable mode")
	assert.Empty(t, pres2.DeduplicationSignal, "Should have no dedup signal in unlinkable mode")

	// The key test: presentations should look completely different
	// In practice, verifiers cannot correlate these presentations
	assert.NotEqual(t, pres1, pres2, "Presentations should be unlinkable")
}

// TestPseudonymousModeLinkability tests that pseudonymous mode allows tracking within a verifier
func TestPseudonymousModeLinkability(t *testing.T) {
	// Setup
	issuerKeypair, err := bbsplus.GenerateKeypairWithMessageCount(10)
	require.NoError(t, err)

	issuerService := issuer.NewService(issuerKeypair, "test-issuer")
	verifierService := verifier.NewService("test-verifier", 5*time.Minute)

	walletPath := t.TempDir() + "/wallet.json"
	err = wallet.Init(walletPath, "test-password")
	require.NoError(t, err)

	w, err := wallet.Load(walletPath, "test-password")
	require.NoError(t, err)

	// Issue credential
	issueReq := &issuer.IssuanceRequest{
		HolderID: "alice-123",
		Type:     "test_credential",
		Attributes: map[string]interface{}{
			"name": "Alice",
			"age":  25,
		},
		ValidDays: 365,
	}

	issueResp, err := issuerService.IssueCredential(issueReq)
	require.NoError(t, err)

	cred := issueResp.Credential
	cred.IssuerSignature = issueResp.Signature
	cred.IssuerPublicKey = issueResp.PublicKey
	cred.HolderKey = &w.GetHolderKey().PublicKey

	credID, err := w.AddCredential(cred, "Test")
	require.NoError(t, err)

	// Retrieve credential from wallet
	cred, err = w.GetCredential(credID)
	require.NoError(t, err)

	// Generate two presentations to the same verifier in optional dedup mode
	var signal1, signal2 string

	for i := 0; i < 2; i++ {
		challengeReq := &verifier.PresentationRequest{
			RequiredAttributes: []string{"age"},
			DeduplicationMode:  "optional",
		}
		challengeResp, err := verifierService.CreateChallenge(challengeReq)
		require.NoError(t, err)

		challenge, _ := hex.DecodeString(challengeResp.Challenge)
		presReq := &presentation.Request{
			Challenge:           challenge,
			VerifierID:          "test-verifier",
			RequestedAttributes: []string{"age"},
			DeduplicationMode:   policy.ModeOptionalDedup,
			Timestamp:           time.Now(),
		}

		pres, err := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret())).
			GeneratePresentation(cred, presReq, w.GetHolderKey(), true)
		require.NoError(t, err)

		if i == 0 {
			signal1 = pres.DeduplicationSignal
		} else {
			signal2 = pres.DeduplicationSignal
		}
	}

	// Assert: Same verifier should get same pseudonym
	assert.NotEmpty(t, signal1, "Should have dedup signal")
	assert.NotEmpty(t, signal2, "Should have dedup signal")
	assert.Equal(t, signal1, signal2, "Same verifier should get same pseudonym for tracking")
}
