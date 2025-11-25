package main

import (
	"fmt"
	"log"

	"github.com/samotron/go-litholog"
)

func main() {
	// Create a new parser
	parser := litholog.NewParser()

	// Example 1: Parse a simple soil description
	fmt.Println("=== Example 1: Simple Soil Description ===")
	result1, err := parser.Parse("Firm CLAY")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result1)

	// Example 2: Parse a complex soil description with secondary constituents
	fmt.Println("\n=== Example 2: Complex Soil Description ===")
	result2, err := parser.Parse("Firm to stiff slightly sandy gravelly CLAY")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result2)

	// Example 3: Parse a granular soil description
	fmt.Println("\n=== Example 3: Granular Soil Description ===")
	result3, err := parser.Parse("Dense SAND")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result3)

	// Example 4: Parse a rock description
	fmt.Println("\n=== Example 4: Rock Description ===")
	result4, err := parser.Parse("Strong LIMESTONE")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result4)

	// Example 5: Parse a weathered rock description
	fmt.Println("\n=== Example 5: Weathered Rock Description ===")
	result5, err := parser.Parse("Moderately strong slightly weathered jointed SANDSTONE")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result5)

	// Example 6: Parse with spelling corrections
	fmt.Println("\n=== Example 6: Spelling Correction ===")
	result6, err := parser.Parse("Firn CLAI")
	if err != nil {
		log.Fatal(err)
	}
	printResult(result6)

	// Example 7: Generate descriptions from parsed data
	fmt.Println("\n=== Example 7: Description Generation ===")
	generator := litholog.NewGenerator()

	generated := generator.Generate(result1)
	fmt.Printf("Generated (standard): %s\n", generated)

	concise := generator.GenerateConcise(result1)
	fmt.Printf("Generated (concise): %s\n", concise)

	verbose := generator.GenerateVerbose(result1)
	fmt.Printf("Generated (verbose): %s\n", verbose)

	// Example 8: Batch parsing
	fmt.Println("\n=== Example 8: Batch Parsing ===")
	descriptions := []string{
		"Firm CLAY",
		"Dense SAND",
		"Strong LIMESTONE",
		"Stiff silty CLAY",
	}

	results, err := parser.ParseBatch(descriptions)
	if err != nil {
		log.Fatal(err)
	}

	for i, result := range results {
		fmt.Printf("\nDescription %d: %s\n", i+1, result.RawDescription)
		fmt.Printf("  Material Type: %s\n", result.MaterialType)
		fmt.Printf("  Confidence: %.2f\n", result.Confidence)
		fmt.Printf("  Valid: %v\n", result.IsValid)
	}

	// Example 9: JSON output
	fmt.Println("\n=== Example 9: JSON Output ===")
	jsonStr, err := result2.ToJSON()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(jsonStr)
}

func printResult(result *litholog.SoilDescription) {
	fmt.Printf("Raw Description: %s\n", result.RawDescription)
	fmt.Printf("Material Type: %s\n", result.MaterialType)

	if result.Consistency != nil {
		fmt.Printf("Consistency: %s\n", result.Consistency)
	}

	if result.Density != nil {
		fmt.Printf("Density: %s\n", result.Density)
	}

	if result.PrimarySoilType != nil {
		fmt.Printf("Primary Soil Type: %s\n", result.PrimarySoilType)
	}

	if result.PrimaryRockType != nil {
		fmt.Printf("Primary Rock Type: %s\n", result.PrimaryRockType)
	}

	if result.RockStrength != nil {
		fmt.Printf("Rock Strength: %s\n", result.RockStrength)
	}

	if result.WeatheringGrade != nil {
		fmt.Printf("Weathering Grade: %s\n", result.WeatheringGrade)
	}

	if result.RockStructure != nil {
		fmt.Printf("Rock Structure: %s\n", result.RockStructure)
	}

	if len(result.SecondaryConstituents) > 0 {
		fmt.Println("Secondary Constituents:")
		for _, sc := range result.SecondaryConstituents {
			fmt.Printf("  - %s %s\n", sc.Amount, sc.SoilType)
		}
	}

	if result.StrengthParameters != nil {
		sp := result.StrengthParameters
		typical := sp.Range.GetMidpoint()
		if sp.Range.TypicalValue != nil {
			typical = *sp.Range.TypicalValue
		}
		fmt.Printf("Strength Parameters:\n")
		fmt.Printf("  Type: %s\n", sp.ParameterType)
		fmt.Printf("  Range: %.1f - %.1f %s\n", sp.Range.LowerBound, sp.Range.UpperBound, litholog.GetUnits(sp.ParameterType))
		fmt.Printf("  Typical: %.1f %s\n", typical, litholog.GetUnits(sp.ParameterType))
		fmt.Printf("  Confidence: %.2f\n", sp.Confidence)
	}

	if len(result.SpellingCorrections) > 0 {
		fmt.Println("Spelling Corrections:")
		for _, sc := range result.SpellingCorrections {
			fmt.Printf("  '%s' -> '%s' (similarity: %.2f)\n", sc.Original, sc.Corrected, sc.SimilarityScore)
		}
	}

	fmt.Printf("Confidence: %.2f\n", result.Confidence)
	fmt.Printf("Valid: %v\n", result.IsValid)

	if len(result.ValidationErrors) > 0 {
		fmt.Println("Validation Errors:")
		for _, err := range result.ValidationErrors {
			fmt.Printf("  - %s\n", err)
		}
	}
}
