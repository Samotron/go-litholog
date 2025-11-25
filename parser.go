package litholog

import (
	"fmt"
	"strings"
)

// Parser parses geological descriptions according to BS5930 standard
type Parser struct {
	strengthDB    *StrengthDatabase
	constituentDB *ConstituentDatabase
}

// NewParser creates a new parser instance
func NewParser() *Parser {
	return &Parser{
		strengthDB:    NewStrengthDatabase(),
		constituentDB: NewConstituentDatabase(),
	}
}

// Parse parses a geological description string
func (p *Parser) Parse(description string) (*SoilDescription, error) {
	if strings.TrimSpace(description) == "" {
		return nil, fmt.Errorf("empty description")
	}

	// Create lexer and tokenize
	lexer := NewLexer(description)
	tokens, err := lexer.Tokenize()
	if err != nil {
		return nil, fmt.Errorf("tokenization failed: %w", err)
	}

	// Determine material type
	materialType := p.determineMaterialType(tokens)

	// Initialize result
	result := &SoilDescription{
		RawDescription: description,
		MaterialType:   materialType,
		Confidence:     0.95,
		IsValid:        true,
	}

	// Parse tokens
	result, err = p.parseTokens(tokens, result)
	if err != nil {
		return nil, fmt.Errorf("parsing failed: %w", err)
	}

	// Collect spelling corrections
	for _, token := range tokens {
		if token.CorrectedFrom != "" {
			result.SpellingCorrections = append(result.SpellingCorrections, SpellingCorrection{
				Original:        token.CorrectedFrom,
				Corrected:       token.Value,
				SimilarityScore: token.SimilarityScore,
			})
		}
	}

	// Add strength parameters if applicable
	strengthParams := p.strengthDB.GetStrengthParameters(
		result.MaterialType,
		result.Consistency,
		result.Density,
		result.RockStrength,
		result.PrimarySoilType,
	)
	result.StrengthParameters = strengthParams

	// Validate the result
	p.validate(result)

	return result, nil
}

// determineMaterialType determines if the material is soil or rock
func (p *Parser) determineMaterialType(tokens []Token) MaterialType {
	// Check for rock-specific tokens
	for _, token := range tokens {
		switch token.Type {
		case TokenRockType, TokenRockStrength, TokenWeatheringGrade, TokenRockStructure:
			return MaterialTypeRock
		}
	}

	// Check for rock type names in word tokens
	for _, token := range tokens {
		if token.Type == TokenWord {
			if _, ok := ParseRockType(token.Value); ok {
				return MaterialTypeRock
			}
		}
	}

	// Default to soil if no rock indicators found
	return MaterialTypeSoil
}

// parseTokens processes tokens and populates the description
func (p *Parser) parseTokens(tokens []Token, result *SoilDescription) (*SoilDescription, error) {
	secondaryConstituents := []SecondaryConstituent{}

	var currentProportion string

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		switch token.Type {
		case TokenConsistency, TokenConsistencyRange:
			if consistency, ok := ParseConsistency(token.Value); ok {
				result.Consistency = &consistency
			}

		case TokenDensity:
			if density, ok := ParseDensity(token.Value); ok {
				result.Density = &density
			}

		case TokenSoilType:
			if soilType, ok := ParseSoilType(token.Value); ok {
				// Check if this is primary or secondary
				if result.PrimarySoilType == nil {
					result.PrimarySoilType = &soilType
				}
			}

		case TokenRockType:
			if rockType, ok := ParseRockType(token.Value); ok {
				result.PrimaryRockType = &rockType
			}

		case TokenRockStrength:
			if rockStrength, ok := ParseRockStrength(token.Value); ok {
				result.RockStrength = &rockStrength
			}

		case TokenWeatheringGrade:
			if weathering, ok := ParseWeatheringGrade(token.Value); ok {
				result.WeatheringGrade = &weathering
			}

		case TokenRockStructure:
			if structure, ok := ParseRockStructure(token.Value); ok {
				result.RockStructure = &structure
			}

		case TokenProportion:
			// Store proportion for the next adjective
			currentProportion = strings.ToLower(token.Value)

		case TokenAdjective:
			// This is a secondary constituent
			amount := "slightly" // default
			if currentProportion != "" {
				amount = currentProportion
				currentProportion = "" // reset
			}

			constituent := p.constituentDB.ParseSecondaryConstituent(amount, strings.ToLower(token.Value))
			secondaryConstituents = append(secondaryConstituents, constituent)

		case TokenColor:
			// Could be stored but not in the simple version
			// For now, we skip color information
		}
	}

	result.SecondaryConstituents = secondaryConstituents

	return result, nil
}

// validate performs validation on the parsed description
func (p *Parser) validate(result *SoilDescription) {
	errors := []string{}

	// Validate soil descriptions
	if result.MaterialType == MaterialTypeSoil {
		if result.PrimarySoilType == nil {
			errors = append(errors, "soil description missing primary soil type")
			result.Confidence *= 0.5
		}

		// Check for consistency or density
		if result.Consistency == nil && result.Density == nil {
			errors = append(errors, "soil description missing consistency or density")
			result.Confidence *= 0.7
		}

		// Validate consistency/density match with soil type
		if result.PrimarySoilType != nil {
			if isCohesive(*result.PrimarySoilType) && result.Consistency == nil {
				errors = append(errors, "cohesive soil should have consistency")
				result.Confidence *= 0.8
			}
			if isGranular(*result.PrimarySoilType) && result.Density == nil {
				errors = append(errors, "granular soil should have density")
				result.Confidence *= 0.8
			}
		}
	}

	// Validate rock descriptions
	if result.MaterialType == MaterialTypeRock {
		if result.PrimaryRockType == nil {
			errors = append(errors, "rock description missing primary rock type")
			result.Confidence *= 0.5
		}

		if result.RockStrength == nil {
			errors = append(errors, "rock description missing strength classification")
			result.Confidence *= 0.7
		}
	}

	// Set validation results
	if len(errors) > 0 {
		result.IsValid = false
		result.ValidationErrors = errors
	}
}

// ParseBatch parses multiple descriptions
func (p *Parser) ParseBatch(descriptions []string) ([]*SoilDescription, error) {
	results := make([]*SoilDescription, 0, len(descriptions))

	for _, desc := range descriptions {
		result, err := p.Parse(desc)
		if err != nil {
			// Return partial results with error
			return results, fmt.Errorf("failed to parse description '%s': %w", desc, err)
		}
		results = append(results, result)
	}

	return results, nil
}
