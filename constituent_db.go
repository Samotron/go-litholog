package litholog

// ConstituentDatabase provides guidance on constituent proportions
type ConstituentDatabase struct{}

// NewConstituentDatabase creates a new constituent database instance
func NewConstituentDatabase() *ConstituentDatabase {
	return &ConstituentDatabase{}
}

// ProportionGuidance provides guidance for interpreting proportion terms
type ProportionGuidance struct {
	Term              string
	MinPercentage     float64
	MaxPercentage     float64
	TypicalPercentage float64
}

// GetProportionGuidance returns guidance for a given proportion term
func (db *ConstituentDatabase) GetProportionGuidance(term string) *ProportionGuidance {
	proportions := map[string]ProportionGuidance{
		"trace":      {Term: "trace", MinPercentage: 0, MaxPercentage: 5, TypicalPercentage: 2},
		"slightly":   {Term: "slightly", MinPercentage: 5, MaxPercentage: 20, TypicalPercentage: 10},
		"moderately": {Term: "moderately", MinPercentage: 20, MaxPercentage: 35, TypicalPercentage: 25},
		"very":       {Term: "very", MinPercentage: 35, MaxPercentage: 50, TypicalPercentage: 40},
	}

	if guidance, ok := proportions[term]; ok {
		return &guidance
	}
	return nil
}

// IsValidProportion checks if a term is a valid proportion descriptor
func (db *ConstituentDatabase) IsValidProportion(term string) bool {
	validProportions := []string{"trace", "slightly", "moderately", "very", "with", "and"}
	for _, vp := range validProportions {
		if term == vp {
			return true
		}
	}
	return false
}

// GetSecondaryConstituentName converts an adjective to constituent name
func (db *ConstituentDatabase) GetSecondaryConstituentName(adjective string) string {
	mapping := map[string]string{
		"sandy":    "sand",
		"clayey":   "clay",
		"silty":    "silt",
		"gravelly": "gravel",
		"peaty":    "peat",
		"organic":  "organic matter",
	}

	if name, ok := mapping[adjective]; ok {
		return name
	}
	return adjective
}

// ParseSecondaryConstituent parses secondary constituent information
func (db *ConstituentDatabase) ParseSecondaryConstituent(amount, adjective string) SecondaryConstituent {
	constituentName := db.GetSecondaryConstituentName(adjective)
	return SecondaryConstituent{
		Amount:   amount,
		SoilType: constituentName,
	}
}
