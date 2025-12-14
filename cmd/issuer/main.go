package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Issuer Service v0.1.0")
	fmt.Println("======================")
	fmt.Println()
	fmt.Println("This service issues unlinkable verifiable credentials.")
	fmt.Println()
	fmt.Println("Status: Not yet implemented")
	fmt.Println()
	fmt.Println("TODO:")
	fmt.Println("  - Implement HTTP/gRPC server")
	fmt.Println("  - Add credential issuance endpoint")
	fmt.Println("  - Add key management")
	fmt.Println("  - Add database integration")
	fmt.Println("  - Add audit logging")
	fmt.Println()
	fmt.Println("See IMPLEMENTATION_PLAN.md for details")

	os.Exit(0)
}
