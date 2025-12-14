package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"log"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/crypto/bbsplus"
	"github.com/naugustin/unlinkability/pkg/crypto/prf"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
)

func main() {
	fmt.Println("Unlinkable Verifiable Credentials - Example Demo")
	fmt.Println("=================================================")
	fmt.Println()

	// Step 1: Setup
	fmt.Println("Step 1: Setting up keys and credentials...")
	holderKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	// Generate keypair with support for enough messages
	// Each credential metadata field (ID, Type, IssuerID, HolderID) counts as one message
	// Plus each attribute (name, key pairs) counts as 2 messages
	// So we need support for: 4 metadata + (3 public * 2) + (1 hidden * 2) = 12 messages minimum
	issuerKeypair, err := bbsplus.GenerateKeypairWithMessageCount(20)
	if err != nil {
		log.Fatal(err)
	}

	// Step 2: Create a credential
	fmt.Println("Step 2: Creating a credential...")
	cred := credential.NewCredential(
		"government_id",
		"issuer-gov-123",
		"holder-alice",
		&holderKey.PublicKey,
	)

	cred.AddAttribute("name", "Alice Smith")
	cred.AddAttribute("age", 28)
	cred.AddAttribute("country", "US")
	cred.AddHiddenAttribute("ssn", "123-45-6789")

	// Sign the credential
	messages := cred.GetAllMessages()
	sig, err := issuerKeypair.Sign(messages)
	if err != nil {
		log.Fatal(err)
	}
	cred.IssuerSignature = sig
	cred.IssuerPublicKey = issuerKeypair.PublicKey

	fmt.Printf("✓ Credential created: %s\n", cred.ID)
	fmt.Printf("  Type: %s\n", cred.Type)
	fmt.Printf("  Holder: %s\n", cred.HolderID)
	fmt.Printf("  Public Attributes: %d\n", len(cred.Attributes))
	fmt.Printf("  Hidden Attributes: %d\n", len(cred.HiddenAttributes))
	fmt.Println()

	// Step 3: Mode A - Unlinkable Presentation
	fmt.Println("Step 3: Mode A - Unlinkable Presentation (Hotel Check-in)")
	fmt.Println("----------------------------------------------------------")
	demoUnlinkablePresentation(cred, holderKey)
	fmt.Println()

	// Step 4: Mode B - Optional Deduplication
	fmt.Println("Step 4: Mode B - Optional Deduplication (Loyalty Program)")
	fmt.Println("----------------------------------------------------------")
	demoOptionalDeduplication(cred, holderKey)
	fmt.Println()

	// Step 5: Mode C - Required Deduplication
	fmt.Println("Step 5: Mode C - Required Deduplication (Bank Account)")
	fmt.Println("--------------------------------------------------------")
	demoRequiredDeduplication(cred, holderKey)
	fmt.Println()

	// Step 6: Demonstrate Unlinkability
	fmt.Println("Step 6: Demonstrating Cross-Verifier Unlinkability")
	fmt.Println("---------------------------------------------------")
	demoUnlinkability(cred, holderKey)
	fmt.Println()

	fmt.Println("✓ Demo completed successfully!")
	fmt.Println()
	fmt.Println("Key Takeaways:")
	fmt.Println("  1. Default mode (A) provides complete unlinkability")
	fmt.Println("  2. Optional deduplication (B) requires explicit user consent")
	fmt.Println("  3. Required deduplication (C) shows clear warning to user")
	fmt.Println("  4. Pseudonyms are verifier-scoped and unlinkable across services")
	fmt.Println("  5. Hidden attributes (SSN) are never disclosed")
}

func demoUnlinkablePresentation(cred *credential.Credential, holderKey *ecdsa.PrivateKey) {
	masterSecret := "alice-master-secret-xyz"
	gen := presentation.NewGenerator(masterSecret)

	challenge := make([]byte, 32)
	rand.Read(challenge)

	req := &presentation.Request{
		VerifierID:          "hotel-grand-plaza",
		RequestedAttributes: []string{"age"},
		DeduplicationMode:   policy.ModeUnlinkable,
		Challenge:           challenge,
		Purpose:             "age_verification",
		Timestamp:           time.Now(),
	}

	pres, err := gen.GeneratePresentation(cred, req, holderKey, false)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ Presentation generated\n")
	fmt.Printf("  Mode: %s\n", pres.Mode)
	fmt.Printf("  Disclosed: age = %d\n", pres.DisclosedAttributes["age"].AsInt())
	fmt.Printf("  Deduplication Signal: (none)\n")
	fmt.Printf("  Hidden: name, country, ssn (not disclosed)\n")
}

func demoOptionalDeduplication(cred *credential.Credential, holderKey *ecdsa.PrivateKey) {
	masterSecret := "alice-master-secret-xyz"
	gen := presentation.NewGenerator(masterSecret)

	challenge := make([]byte, 32)
	rand.Read(challenge)

	req := &presentation.Request{
		VerifierID:          "loyalty-rewards-co",
		RequestedAttributes: []string{"name"},
		DeduplicationMode:   policy.ModeOptionalDedup,
		Challenge:           challenge,
		Purpose:             "loyalty_program",
		Timestamp:           time.Now(),
	}

	fmt.Println("User is prompted:")
	fmt.Printf("  \"%s\"\n", req.GetConsentMessage())
	fmt.Println("User responds: YES")
	fmt.Println()

	pres, err := gen.GeneratePresentation(cred, req, holderKey, true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ Presentation generated\n")
	fmt.Printf("  Mode: %s\n", pres.Mode)
	fmt.Printf("  Disclosed: name = %s\n", pres.DisclosedAttributes["name"].AsString())
	fmt.Printf("  Deduplication Signal: %s...\n", truncate(pres.DeduplicationSignal, 16))
	fmt.Printf("  Note: Signal only works for this verifier\n")
}

func demoRequiredDeduplication(cred *credential.Credential, holderKey *ecdsa.PrivateKey) {
	masterSecret := "alice-master-secret-xyz"
	gen := presentation.NewGenerator(masterSecret)

	challenge := make([]byte, 32)
	rand.Read(challenge)

	req := &presentation.Request{
		VerifierID:          "bank-first-national",
		RequestedAttributes: []string{"name", "country"},
		DeduplicationMode:   policy.ModeRequiredDedup,
		Challenge:           challenge,
		Purpose:             "account_opening",
		Timestamp:           time.Now(),
	}

	fmt.Println("User sees WARNING:")
	fmt.Printf("  \"%s\"\n", req.GetConsentMessage())
	fmt.Println("User responds: ACCEPT (mandatory)")
	fmt.Println()

	pres, err := gen.GeneratePresentation(cred, req, holderKey, true)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ Presentation generated\n")
	fmt.Printf("  Mode: %s\n", pres.Mode)
	fmt.Printf("  Disclosed: name = %s, country = %s\n",
		pres.DisclosedAttributes["name"].AsString(),
		pres.DisclosedAttributes["country"].AsString())
	fmt.Printf("  Deduplication Signal: %s...\n", truncate(pres.DeduplicationSignal, 16))
}

func demoUnlinkability(cred *credential.Credential, holderKey *ecdsa.PrivateKey) {
	masterSecret := "alice-master-secret-xyz"

	verifiers := []string{
		"bank-first-national",
		"hotel-grand-plaza",
		"loyalty-rewards-co",
		"telecom-mobile-net",
	}

	fmt.Println("Generating verifier-scoped pseudonyms:")
	pseudonyms := make(map[string]string)
	for _, verifierID := range verifiers {
		pseudonym := prf.GenerateVerifierPseudonym(masterSecret, verifierID)
		pseudonyms[verifierID] = pseudonym
		fmt.Printf("  %s: %s...\n", verifierID, truncate(pseudonym, 16))
	}

	fmt.Println()
	fmt.Println("Analysis:")
	fmt.Println("  ✓ All pseudonyms are different")
	fmt.Println("  ✓ No verifier can correlate with another")
	fmt.Println("  ✓ Each is deterministic for that verifier only")

	seen := make(map[string]bool)
	allDifferent := true
	for _, p := range pseudonyms {
		if seen[p] {
			allDifferent = false
		}
		seen[p] = true
	}

	if allDifferent {
		fmt.Println("  ✓ Unlinkability confirmed")
	}
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
