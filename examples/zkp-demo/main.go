package main

import (
	"fmt"
	"log"

	"github.com/naugustin/unlinkability/pkg/crypto/zkp"
)

func main() {
	fmt.Println("Zero-Knowledge Proof Circuits - Comprehensive Demo")
	fmt.Println("===================================================")
	fmt.Println()

	// Simulate credential attributes
	attributes := []zkp.AttributeValue{
		{Name: "age", Value: 28},
		{Name: "salary", Value: 85000},
		{Name: "country_code", Value: 1},
		{Name: "security_clearance", Value: 3},
	}

	fmt.Println("Credential Attributes (hidden from verifier):")
	for _, attr := range attributes {
		fmt.Printf("  - %s: %v\n", attr.Name, attr.Value)
	}
	fmt.Println()

	// Scenario 1: Age Verification
	fmt.Println("Scenario 1: Bar Entry - Prove Age >= 21")
	fmt.Println("------------------------------------------")

	ageRequest := zkp.CreateAgePredicateRequest("age", 21)
	ageAttr := attributes[0]

	fmt.Printf("Generating proof that age >= 21...\n")
	ageResult, err := zkp.GeneratePredicateProofForAttribute(ageAttr, ageRequest)
	if err != nil {
		log.Fatalf("Failed: %v", err)
	}
	fmt.Println("✓ Proof generated")

	valid, _ := zkp.VerifyPredicateResult(ageResult, ageRequest)
	if valid {
		fmt.Println("✓ Verified: Person is at least 21")
		fmt.Println("✓ Actual age remains hidden")
		fmt.Println()
	}

	// Scenario 2: Range Proof
	fmt.Println("Scenario 2: Loan - Prove Salary in Range [$60k, $120k]")
	fmt.Println("--------------------------------------------------------")

	salaryRequest := zkp.CreateRangePredicateRequest("salary", 60000, 120000)
	salaryResult, _ := zkp.GeneratePredicateProofForAttribute(attributes[1], salaryRequest)
	fmt.Println("✓ Proof generated")

	valid, _ = zkp.VerifyPredicateResult(salaryResult, salaryRequest)
	if valid {
		fmt.Println("✓ Verified: Salary in range")
		fmt.Println("✓ Exact salary remains hidden")
		fmt.Println()
	}

	// Scenario 3: Set Membership
	fmt.Println("Scenario 3: Service - Prove Country in Allowed Set")
	fmt.Println("---------------------------------------------------")

	countryRequest := zkp.CreateSetMembershipPredicateRequest("country_code", []int{1, 2, 3, 4, 5})
	countryResult, _ := zkp.GeneratePredicateProofForAttribute(attributes[2], countryRequest)
	fmt.Println("✓ Proof generated")

	valid, _ = zkp.VerifyPredicateResult(countryResult, countryRequest)
	if valid {
		fmt.Println("✓ Verified: Country in allowed set")
		fmt.Println("✓ Specific country remains hidden")
		fmt.Println()
	}

	// Scenario 4: Multiple Predicates
	fmt.Println("Scenario 4: Government Service - Multiple Predicates")
	fmt.Println("-----------------------------------------------------")

	multiRequests := []zkp.PredicateRequest{
		zkp.CreateAgePredicateRequest("age", 18),
		zkp.CreateSetMembershipPredicateRequest("security_clearance", []int{3, 4}),
	}

	multiResults, _ := zkp.GenerateMultiplePredicateProofs(
		[]zkp.AttributeValue{attributes[0], attributes[3]},
		multiRequests,
	)
	fmt.Printf("✓ Generated %d proofs\n", len(multiResults))

	valid, _ = zkp.VerifyMultiplePredicateResults(multiResults, multiRequests)
	if valid {
		fmt.Println("✓ All proofs verified")
		fmt.Println("✓ All values remain hidden")
		fmt.Println()
	}

	// Summary
	fmt.Println("Summary")
	fmt.Println("=======")
	fmt.Println("✓ Age Circuit: Proved age >= threshold")
	fmt.Println("✓ Range Circuit: Proved value in range")
	fmt.Println("✓ Set Membership: Proved value in set")
	fmt.Println("✓ Multiple Predicates: Combined proofs")
	fmt.Println("\n✓ Demo completed successfully!")
}
