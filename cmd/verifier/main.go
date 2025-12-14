package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Verifier Service v0.1.0")
	fmt.Println("========================")
	fmt.Println()
	fmt.Println("This service verifies credential presentations.")
	fmt.Println()
	fmt.Println("Status: Not yet implemented")
	fmt.Println()
	fmt.Println("TODO:")
	fmt.Println("  - Implement HTTP/gRPC server")
	fmt.Println("  - Add presentation verification endpoint")
	fmt.Println("  - Add policy engine")
	fmt.Println("  - Add deduplication tracking")
	fmt.Println("  - Add challenge generation")
	fmt.Println()
	fmt.Println("See IMPLEMENTATION_PLAN.md for details")

	os.Exit(0)
}
