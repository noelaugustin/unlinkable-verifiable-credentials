package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/naugustin/unlinkability/pkg/credential"
	"github.com/naugustin/unlinkability/pkg/policy"
	"github.com/naugustin/unlinkability/pkg/protocol/presentation"
	"github.com/naugustin/unlinkability/pkg/wallet"
	"golang.org/x/term"
)

const (
	defaultWalletPath = "~/.wallet/wallet.json"
)

var walletPath string

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "init":
		cmdInit()
	case "add":
		cmdAdd()
	case "list":
		cmdList()
	case "present":
		cmdPresent()
	case "delete":
		cmdDelete()
	case "version":
		cmdVersion()
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Wallet CLI v0.1.0")
	fmt.Println("==================")
	fmt.Println()
	fmt.Println("Manage unlinkable verifiable credentials")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  wallet <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  init      Initialize a new wallet")
	fmt.Println("  add       Add a credential to the wallet")
	fmt.Println("  list      List stored credentials")
	fmt.Println("  present   Generate a presentation for a verifier")
	fmt.Println("  delete    Delete a credential from the wallet")
	fmt.Println("  version   Show version information")
	fmt.Println("  help      Show this help message")
	fmt.Println()
	fmt.Println("Environment Variables:")
	fmt.Println("  WALLET_PATH   Path to wallet file (default: ~/.wallet/wallet.json)")
	fmt.Println()
}

func cmdInit() {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	path := fs.String("path", "", "Wallet file path (default: ~/.wallet/wallet.json)")
	fs.Parse(os.Args[2:])

	// Get wallet path
	walletPath := getWalletPath(*path)

	fmt.Println("Initializing wallet at", walletPath)
	fmt.Println()

	// Get password
	password, err := readPassword("Enter wallet password: ")
	if err != nil {
		fmt.Printf("Error reading password: %v\n", err)
		os.Exit(1)
	}

	confirmPassword, err := readPassword("Confirm password: ")
	if err != nil {
		fmt.Printf("Error reading password: %v\n", err)
		os.Exit(1)
	}

	if password != confirmPassword {
		fmt.Println("Passwords do not match")
		os.Exit(1)
	}

	// Initialize wallet
	if err := wallet.Init(walletPath, password); err != nil {
		if err == wallet.ErrWalletExists {
			fmt.Println("Wallet already exists at", walletPath)
			os.Exit(1)
		}
		fmt.Printf("Error initializing wallet: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ Wallet initialized successfully")
	fmt.Println("   Path:", walletPath)
	fmt.Println()
	fmt.Println("⚠️  Keep your password safe - it cannot be recovered!")
}

func cmdAdd() {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	path := fs.String("path", "", "Wallet file path")
	file := fs.String("file", "", "Credential JSON file")
	nickname := fs.String("nickname", "", "Credential nickname")
	fs.Parse(os.Args[2:])

	if *file == "" {
		fmt.Println("Error: --file is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	// Get wallet path and load wallet
	walletPath := getWalletPath(*path)
	w, err := loadWallet(walletPath)
	if err != nil {
		fmt.Printf("Error loading wallet: %v\n", err)
		os.Exit(1)
	}

	// Read credential file
	data, err := os.ReadFile(*file)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Parse credential
	var cred credential.Credential
	if err := json.Unmarshal(data, &cred); err != nil {
		fmt.Printf("Error parsing credential: %v\n", err)
		os.Exit(1)
	}

	// Add to wallet
	id, err := w.AddCredential(&cred, *nickname)
	if err != nil {
		fmt.Printf("Error adding credential: %v\n", err)
		os.Exit(1)
	}

	// Save wallet
	password, err := readPassword("Enter wallet password: ")
	if err != nil {
		fmt.Printf("Error reading password: %v\n", err)
		os.Exit(1)
	}

	if err := w.Save(password); err != nil {
		fmt.Printf("Error saving wallet: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ Credential added successfully")
	fmt.Println("   ID:", id)
	if *nickname != "" {
		fmt.Println("   Nickname:", *nickname)
	}
}

func cmdList() {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	path := fs.String("path", "", "Wallet file path")
	fs.Parse(os.Args[2:])

	// Load wallet
	walletPath := getWalletPath(*path)
	w, err := loadWallet(walletPath)
	if err != nil {
		fmt.Printf("Error loading wallet: %v\n", err)
		os.Exit(1)
	}

	// List credentials
	creds := w.ListCredentials()

	fmt.Println()
	fmt.Println("Stored Credentials")
	fmt.Println("==================")
	fmt.Println()

	if len(creds) == 0 {
		fmt.Println("No credentials found")
		return
	}

	for _, stored := range creds {
		fmt.Printf("ID:       %s\n", stored.Credential.ID)
		if stored.Nickname != "" {
			fmt.Printf("Nickname: %s\n", stored.Nickname)
		}
		fmt.Printf("Type:     %s\n", stored.Credential.Type)
		fmt.Printf("Issuer:   %s\n", stored.Credential.IssuerID)
		fmt.Printf("Added:    %s\n", stored.AddedAt.Format("2006-01-02 15:04:05"))
		if stored.Credential.ExpiresAt != nil {
			fmt.Printf("Expires:  %s\n", stored.Credential.ExpiresAt.Format("2006-01-02 15:04:05"))
			if stored.Credential.IsExpired() {
				fmt.Println("Status:   ⚠️  EXPIRED")
			} else {
				fmt.Println("Status:   ✅ Valid")
			}
		}
		fmt.Println()
	}

	fmt.Printf("Total: %d credential(s)\n", len(creds))
}

func cmdPresent() {
	fs := flag.NewFlagSet("present", flag.ExitOnError)
	path := fs.String("path", "", "Wallet file path")
	credID := fs.String("credential", "", "Credential ID")
	verifierID := fs.String("verifier", "", "Verifier ID")
	verifierURL := fs.String("verifier-url", "", "Verifier URL for challenge")
	mode := fs.String("mode", "unlinkable", "Presentation mode (unlinkable, pseudonymous, linkable)")
	attrs := fs.String("attrs", "", "Comma-separated list of attributes to disclose")
	output := fs.String("output", "", "Output file (default: stdout)")
	fs.Parse(os.Args[2:])

	if *credID == "" {
		fmt.Println("Error: --credential is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	if *verifierID == "" && *verifierURL == "" {
		fmt.Println("Error: --verifier or --verifier-url is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	// Load wallet
	walletPath := getWalletPath(*path)
	w, err := loadWallet(walletPath)
	if err != nil {
		fmt.Printf("Error loading wallet: %v\n", err)
		os.Exit(1)
	}

	// Get credential
	cred, err := w.GetCredential(*credID)
	if err != nil {
		fmt.Printf("Error getting credential: %v\n", err)
		os.Exit(1)
	}

	// Get challenge from verifier if URL provided
	var challenge []byte
	if *verifierURL != "" {
		challenge, *verifierID, err = getChallenge(*verifierURL, *attrs)
		if err != nil {
			fmt.Printf("Error getting challenge from verifier: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Received challenge from verifier %s\n", *verifierID)
	} else {
		// Generate a random challenge for testing
		challenge = make([]byte, 32)
		fmt.Println("⚠️  No verifier URL provided, using random challenge")
	}

	// Parse presentation mode
	dedupMode := policy.ModeUnlinkable
	switch *mode {
	case "unlinkable":
		dedupMode = policy.ModeUnlinkable
	case "optional":
		dedupMode = policy.ModeOptionalDedup
	case "required":
		dedupMode = policy.ModeRequiredDedup
	default:
		fmt.Printf("Invalid mode: %s\n", *mode)
		os.Exit(1)
	}

	// Parse attributes
	var requestedAttrs []string
	if *attrs != "" {
		requestedAttrs = strings.Split(*attrs, ",")
	}

	// Create presentation request
	req := &presentation.Request{
		Challenge:           challenge,
		VerifierID:          *verifierID,
		RequestedAttributes: requestedAttrs,
		DeduplicationMode:   dedupMode,
		Timestamp:           time.Now(),
	}

	// Check if consent is needed
	userConsent := true
	if req.RequiresConsent() {
		fmt.Println()
		fmt.Println(req.GetConsentMessage())
		fmt.Print("Do you consent? (yes/no): ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))
		userConsent = (response == "yes" || response == "y")

		if !userConsent {
			fmt.Println("Presentation cancelled")
			os.Exit(0)
		}
	}

	// Generate presentation
	generator := presentation.NewGenerator(hex.EncodeToString(w.GetMasterSecret()))
	pres, err := generator.GeneratePresentation(cred, req, w.GetHolderKey(), userConsent)
	if err != nil {
		fmt.Printf("Error generating presentation: %v\n", err)
		os.Exit(1)
	}

	// Serialize presentation
	presJSON, err := json.MarshalIndent(pres, "", "  ")
	if err != nil {
		fmt.Printf("Error serializing presentation: %v\n", err)
		os.Exit(1)
	}

	// Output
	if *output != "" {
		if err := os.WriteFile(*output, presJSON, 0644); err != nil {
			fmt.Printf("Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n✅ Presentation saved to %s\n", *output)
	} else {
		fmt.Println()
		fmt.Println("Presentation:")
		fmt.Println(string(presJSON))
	}

	// Show deduplication info
	if dedupMode != policy.ModeUnlinkable && pres.DeduplicationSignal != "" {
		pseudonym := pres.DeduplicationSignal
		if len(pseudonym) > 16 {
			pseudonym = pseudonym[:16] + "..."
		}
		fmt.Printf("\n📝 Deduplication Signal: %s\n", pseudonym)
		fmt.Println("   (This verifier can track you across presentations)")
	}
}

func cmdDelete() {
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	path := fs.String("path", "", "Wallet file path")
	credID := fs.String("credential", "", "Credential ID")
	fs.Parse(os.Args[2:])

	if *credID == "" {
		fmt.Println("Error: --credential is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	// Load wallet
	walletPath := getWalletPath(*path)
	w, err := loadWallet(walletPath)
	if err != nil {
		fmt.Printf("Error loading wallet: %v\n", err)
		os.Exit(1)
	}

	// Delete credential
	if err := w.DeleteCredential(*credID); err != nil {
		fmt.Printf("Error deleting credential: %v\n", err)
		os.Exit(1)
	}

	// Save wallet
	password, err := readPassword("Enter wallet password: ")
	if err != nil {
		fmt.Printf("Error reading password: %v\n", err)
		os.Exit(1)
	}

	if err := w.Save(password); err != nil {
		fmt.Printf("Error saving wallet: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Println("✅ Credential deleted successfully")
}

func cmdVersion() {
	fmt.Println("Wallet CLI v0.1.0")
	fmt.Println("Build: Development")
}

// Helper functions

func getWalletPath(path string) string {
	if path != "" {
		return path
	}
	if envPath := os.Getenv("WALLET_PATH"); envPath != "" {
		return envPath
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".wallet", "wallet.json")
}

func loadWallet(path string) (*wallet.Wallet, error) {
	password, err := readPassword("Enter wallet password: ")
	if err != nil {
		return nil, err
	}

	return wallet.Load(path, password)
}

func readPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}

func getChallenge(verifierURL string, attrs string) ([]byte, string, error) {
	// Parse attributes
	var requestedAttrs []string
	if attrs != "" {
		requestedAttrs = strings.Split(attrs, ",")
	}

	// Create challenge request
	reqBody := map[string]interface{}{
		"required_attributes": requestedAttrs,
		"deduplication_mode":  "unlinkable",
	}

	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", err
	}

	// Send request
	resp, err := http.Post(verifierURL+"/api/v1/presentations/challenge", "application/json", bytes.NewReader(reqJSON))
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("verifier returned %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var challengeResp struct {
		ChallengeID       string    `json:"challenge_id"`
		Challenge         string    `json:"challenge"`
		VerifierID        string    `json:"verifier_id"`
		DeduplicationMode string    `json:"deduplication_mode"`
		ExpiresAt         time.Time `json:"expires_at"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&challengeResp); err != nil {
		return nil, "", err
	}

	// Decode challenge hex
	challenge, err := hex.DecodeString(challengeResp.Challenge)
	if err != nil {
		return nil, "", err
	}

	return challenge, challengeResp.VerifierID, nil
}
