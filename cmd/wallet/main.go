package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "init":
		cmdInit()
	case "request":
		cmdRequest()
	case "list":
		cmdList()
	case "present":
		cmdPresent()
	case "export":
		cmdExport()
	case "import":
		cmdImport()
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
	fmt.Println("  request   Request a credential from an issuer")
	fmt.Println("  list      List stored credentials")
	fmt.Println("  present   Generate a presentation for a verifier")
	fmt.Println("  export    Export wallet backup")
	fmt.Println("  import    Import wallet from backup")
	fmt.Println("  version   Show version information")
	fmt.Println("  help      Show this help message")
	fmt.Println()
}

func cmdInit() {
	fmt.Println("Initializing wallet...")
	fmt.Println("Status: Not yet implemented")
}

func cmdRequest() {
	fmt.Println("Requesting credential...")
	fmt.Println("Status: Not yet implemented")
}

func cmdList() {
	fmt.Println("Stored Credentials")
	fmt.Println("==================")
	fmt.Println("Status: Not yet implemented")
}

func cmdPresent() {
	fmt.Println("Generating presentation...")
	fmt.Println("Status: Not yet implemented")
}

func cmdExport() {
	fmt.Println("Exporting wallet...")
	fmt.Println("Status: Not yet implemented")
}

func cmdImport() {
	fmt.Println("Importing wallet...")
	fmt.Println("Status: Not yet implemented")
}

func cmdVersion() {
	fmt.Println("Wallet CLI v0.1.0")
	fmt.Println("Build: Development")
}
