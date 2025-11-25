package litholog

import (
	"fmt"
	"strings"
)

// Generator generates text descriptions from parsed data
type Generator struct{}

// NewGenerator creates a new generator instance
func NewGenerator() *Generator {
	return &Generator{}
}

// Generate creates a BS5930-compliant description from parsed data
func (g *Generator) Generate(desc *SoilDescription) string {
	parts := []string{}

	// Generate based on material type
	if desc.MaterialType == MaterialTypeSoil {
		parts = g.generateSoilDescription(desc)
	} else {
		parts = g.generateRockDescription(desc)
	}

	return strings.Join(parts, " ")
}

// generateSoilDescription generates a soil description
func (g *Generator) generateSoilDescription(desc *SoilDescription) []string {
	parts := []string{}

	// Add consistency or density
	if desc.Consistency != nil {
		parts = append(parts, desc.Consistency.String())
	} else if desc.Density != nil {
		parts = append(parts, desc.Density.String())
	}

	// Add secondary constituents
	for _, sc := range desc.SecondaryConstituents {
		parts = append(parts, sc.Amount)
		// Convert constituent name to adjective form
		adjective := g.toAdjective(sc.SoilType)
		parts = append(parts, adjective)
	}

	// Add primary soil type
	if desc.PrimarySoilType != nil {
		parts = append(parts, desc.PrimarySoilType.String())
	}

	return parts
}

// generateRockDescription generates a rock description
func (g *Generator) generateRockDescription(desc *SoilDescription) []string {
	parts := []string{}

	// Add rock strength
	if desc.RockStrength != nil {
		parts = append(parts, desc.RockStrength.String())
	}

	// Add weathering grade
	if desc.WeatheringGrade != nil {
		parts = append(parts, desc.WeatheringGrade.String())
	}

	// Add rock structure
	if desc.RockStructure != nil {
		parts = append(parts, desc.RockStructure.String())
	}

	// Add primary rock type
	if desc.PrimaryRockType != nil {
		parts = append(parts, desc.PrimaryRockType.String())
	}

	return parts
}

// GenerateConcise creates a concise description (just key properties)
func (g *Generator) GenerateConcise(desc *SoilDescription) string {
	parts := []string{}

	if desc.MaterialType == MaterialTypeSoil {
		if desc.Consistency != nil {
			parts = append(parts, desc.Consistency.String())
		} else if desc.Density != nil {
			parts = append(parts, desc.Density.String())
		}
		if desc.PrimarySoilType != nil {
			parts = append(parts, desc.PrimarySoilType.String())
		}
	} else {
		if desc.RockStrength != nil {
			parts = append(parts, desc.RockStrength.String())
		}
		if desc.PrimaryRockType != nil {
			parts = append(parts, desc.PrimaryRockType.String())
		}
	}

	return strings.Join(parts, " ")
}

// GenerateVerbose creates a verbose description with all available information
func (g *Generator) GenerateVerbose(desc *SoilDescription) string {
	parts := []string{}

	if desc.MaterialType == MaterialTypeSoil {
		parts = g.generateSoilDescription(desc)
	} else {
		parts = g.generateRockDescription(desc)
	}

	// Add strength information if available
	if desc.StrengthParameters != nil {
		sp := desc.StrengthParameters
		typical := sp.Range.GetMidpoint()
		if sp.Range.TypicalValue != nil {
			typical = *sp.Range.TypicalValue
		}
		strengthInfo := fmt.Sprintf("(%s: %.1f-%.1f %s, typical: %.1f)",
			sp.ParameterType.String(),
			sp.Range.LowerBound,
			sp.Range.UpperBound,
			GetUnits(sp.ParameterType),
			typical,
		)
		parts = append(parts, strengthInfo)
	}

	return strings.Join(parts, " ")
}

// toAdjective converts a constituent name to adjective form
func (g *Generator) toAdjective(constituent string) string {
	// Map constituent names to adjective forms
	mapping := map[string]string{
		"sand":           "sandy",
		"clay":           "clayey",
		"silt":           "silty",
		"gravel":         "gravelly",
		"peat":           "peaty",
		"organic matter": "organic",
	}

	if adj, ok := mapping[constituent]; ok {
		return adj
	}
	return constituent
}

// FromJSON generates a description from JSON input
func (g *Generator) FromJSON(jsonStr string) (string, error) {
	desc, err := FromJSON(jsonStr)
	if err != nil {
		return "", err
	}
	return g.Generate(desc), nil
}
