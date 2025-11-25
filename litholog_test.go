package litholog_test

import (
	"encoding/json"
	"testing"

	"github.com/samotron/go-litholog"
)

func TestParseSimpleSoilDescription(t *testing.T) {
	parser := litholog.NewParser()

	tests := []struct {
		description      string
		expectedMaterial litholog.MaterialType
		wantError        bool
	}{
		{"Firm CLAY", litholog.MaterialTypeSoil, false},
		{"Dense SAND", litholog.MaterialTypeSoil, false},
		{"Strong LIMESTONE", litholog.MaterialTypeRock, false},
		{"", litholog.MaterialTypeSoil, true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			result, err := parser.Parse(tt.description)

			if tt.wantError {
				if err == nil {
					t.Errorf("expected error, got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result.MaterialType != tt.expectedMaterial {
				t.Errorf("expected material type %v, got %v", tt.expectedMaterial, result.MaterialType)
			}
		})
	}
}

func TestParseFirmClay(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Firm CLAY")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.MaterialType != litholog.MaterialTypeSoil {
		t.Errorf("expected soil, got %v", result.MaterialType)
	}

	if result.Consistency == nil {
		t.Fatal("expected consistency to be set")
	}

	if *result.Consistency != litholog.ConsistencyFirm {
		t.Errorf("expected firm consistency, got %v", *result.Consistency)
	}

	if result.PrimarySoilType == nil {
		t.Fatal("expected primary soil type to be set")
	}

	if *result.PrimarySoilType != litholog.SoilTypeClay {
		t.Errorf("expected clay, got %v", *result.PrimarySoilType)
	}

	if result.StrengthParameters == nil {
		t.Fatal("expected strength parameters to be set")
	}

	if result.StrengthParameters.ParameterType != litholog.StrengthParameterUndrainedShear {
		t.Errorf("expected undrained shear strength parameter")
	}
}

func TestParseDenseSand(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Dense SAND")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Density == nil {
		t.Fatal("expected density to be set")
	}

	if *result.Density != litholog.DensityDense {
		t.Errorf("expected dense, got %v", *result.Density)
	}

	if result.PrimarySoilType == nil {
		t.Fatal("expected primary soil type to be set")
	}

	if *result.PrimarySoilType != litholog.SoilTypeSand {
		t.Errorf("expected sand, got %v", *result.PrimarySoilType)
	}

	if result.StrengthParameters == nil {
		t.Fatal("expected strength parameters to be set")
	}

	if result.StrengthParameters.ParameterType != litholog.StrengthParameterSPTN {
		t.Errorf("expected SPT N-value parameter")
	}
}

func TestParseRockDescription(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Strong LIMESTONE")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.MaterialType != litholog.MaterialTypeRock {
		t.Errorf("expected rock, got %v", result.MaterialType)
	}

	if result.RockStrength == nil {
		t.Fatal("expected rock strength to be set")
	}

	if *result.RockStrength != litholog.RockStrengthStrong {
		t.Errorf("expected strong, got %v", *result.RockStrength)
	}

	if result.PrimaryRockType == nil {
		t.Fatal("expected primary rock type to be set")
	}

	if *result.PrimaryRockType != litholog.RockTypeLimestone {
		t.Errorf("expected limestone, got %v", *result.PrimaryRockType)
	}
}

func TestParseComplexDescription(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Firm to stiff slightly sandy gravelly CLAY")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Consistency == nil {
		t.Fatal("expected consistency to be set")
	}

	if *result.Consistency != litholog.ConsistencyFirmToStiff {
		t.Errorf("expected firm to stiff, got %v", *result.Consistency)
	}

	if len(result.SecondaryConstituents) != 2 {
		t.Fatalf("expected 2 secondary constituents, got %d", len(result.SecondaryConstituents))
	}

	// Check for sandy and gravelly constituents
	foundSandy := false
	foundGravelly := false
	for _, sc := range result.SecondaryConstituents {
		if sc.SoilType == "sand" {
			foundSandy = true
		}
		if sc.SoilType == "gravel" {
			foundGravelly = true
		}
	}

	if !foundSandy {
		t.Error("expected to find sandy constituent")
	}
	if !foundGravelly {
		t.Error("expected to find gravelly constituent")
	}
}

func TestParseWeatheredRock(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Moderately strong slightly weathered jointed SANDSTONE")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.RockStrength == nil {
		t.Fatal("expected rock strength to be set")
	}

	if *result.RockStrength != litholog.RockStrengthModeratelyStrong {
		t.Errorf("expected moderately strong, got %v", *result.RockStrength)
	}

	if result.WeatheringGrade == nil {
		t.Fatal("expected weathering grade to be set")
	}

	if *result.WeatheringGrade != litholog.WeatheringSlightly {
		t.Errorf("expected slightly weathered, got %v", *result.WeatheringGrade)
	}

	if result.RockStructure == nil {
		t.Fatal("expected rock structure to be set")
	}

	if *result.RockStructure != litholog.RockStructureJointed {
		t.Errorf("expected jointed, got %v", *result.RockStructure)
	}
}

func TestJSONOutput(t *testing.T) {
	parser := litholog.NewParser()
	result, err := parser.Parse("Firm CLAY")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	jsonStr, err := result.ToJSON()
	if err != nil {
		t.Fatalf("failed to convert to JSON: %v", err)
	}

	// Verify it's valid JSON
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &jsonData); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Check key fields
	if jsonData["material_type"] != "soil" {
		t.Errorf("expected material_type to be 'soil'")
	}

	if jsonData["consistency"] != "firm" {
		t.Errorf("expected consistency to be 'firm'")
	}

	if jsonData["primary_soil_type"] != "CLAY" {
		t.Errorf("expected primary_soil_type to be 'CLAY'")
	}
}

func TestGenerator(t *testing.T) {
	parser := litholog.NewParser()
	generator := litholog.NewGenerator()

	result, err := parser.Parse("Firm CLAY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	generated := generator.Generate(result)

	// Check that generated description contains key terms
	if !contains(generated, "firm") && !contains(generated, "Firm") {
		t.Errorf("generated description should contain 'firm': %s", generated)
	}

	if !contains(generated, "CLAY") && !contains(generated, "clay") {
		t.Errorf("generated description should contain 'clay': %s", generated)
	}
}

func TestGeneratorConcise(t *testing.T) {
	parser := litholog.NewParser()
	generator := litholog.NewGenerator()

	result, err := parser.Parse("Firm slightly sandy CLAY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	concise := generator.GenerateConcise(result)

	// Concise should be shorter and contain only key info
	if !contains(concise, "firm") && !contains(concise, "Firm") {
		t.Errorf("concise description should contain 'firm': %s", concise)
	}

	if !contains(concise, "CLAY") && !contains(concise, "clay") {
		t.Errorf("concise description should contain 'clay': %s", concise)
	}
}

func TestBatchParsing(t *testing.T) {
	parser := litholog.NewParser()

	descriptions := []string{
		"Firm CLAY",
		"Dense SAND",
		"Strong LIMESTONE",
	}

	results, err := parser.ParseBatch(descriptions)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	// Check first result
	if results[0].MaterialType != litholog.MaterialTypeSoil {
		t.Errorf("first result should be soil")
	}

	// Check third result
	if results[2].MaterialType != litholog.MaterialTypeRock {
		t.Errorf("third result should be rock")
	}
}

func TestSpellingCorrection(t *testing.T) {
	parser := litholog.NewParser()

	// Test with a typo
	result, err := parser.Parse("Firn CLAI")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should still parse correctly despite typos
	if result.Consistency == nil || *result.Consistency != litholog.ConsistencyFirm {
		t.Error("should correct 'firn' to 'firm'")
	}

	if result.PrimarySoilType == nil || *result.PrimarySoilType != litholog.SoilTypeClay {
		t.Error("should correct 'clai' to 'clay'")
	}

	// Check that corrections were recorded
	if len(result.SpellingCorrections) == 0 {
		t.Error("expected spelling corrections to be recorded")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
