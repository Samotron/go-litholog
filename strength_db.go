package litholog

// StrengthDatabase provides correlations between descriptive terms and quantitative strength parameters
type StrengthDatabase struct{}

// NewStrengthDatabase creates a new strength database instance
func NewStrengthDatabase() *StrengthDatabase {
	return &StrengthDatabase{}
}

// cohesiveStrengthDB maps consistency to undrained shear strength (kPa)
var cohesiveStrengthDB = map[Consistency]StrengthRange{
	ConsistencyVerySoft:         {LowerBound: 0, UpperBound: 12, TypicalValue: ptr(6.0)},
	ConsistencySoft:             {LowerBound: 12, UpperBound: 25, TypicalValue: ptr(18.0)},
	ConsistencyFirm:             {LowerBound: 25, UpperBound: 50, TypicalValue: ptr(37.0)},
	ConsistencyStiff:            {LowerBound: 50, UpperBound: 100, TypicalValue: ptr(75.0)},
	ConsistencyVeryStiff:        {LowerBound: 100, UpperBound: 200, TypicalValue: ptr(150.0)},
	ConsistencyHard:             {LowerBound: 200, UpperBound: 400, TypicalValue: ptr(300.0)},
	ConsistencySoftToFirm:       {LowerBound: 12, UpperBound: 50, TypicalValue: ptr(31.0)},
	ConsistencyFirmToStiff:      {LowerBound: 25, UpperBound: 100, TypicalValue: ptr(62.0)},
	ConsistencyStiffToVeryStiff: {LowerBound: 50, UpperBound: 200, TypicalValue: ptr(125.0)},
}

// granularStrengthDB maps density to SPT N-value
var granularStrengthDB = map[Density]StrengthRange{
	DensityVeryLoose:   {LowerBound: 0, UpperBound: 4, TypicalValue: ptr(2.0)},
	DensityLoose:       {LowerBound: 4, UpperBound: 10, TypicalValue: ptr(7.0)},
	DensityMediumDense: {LowerBound: 10, UpperBound: 30, TypicalValue: ptr(20.0)},
	DensityDense:       {LowerBound: 30, UpperBound: 50, TypicalValue: ptr(40.0)},
	DensityVeryDense:   {LowerBound: 50, UpperBound: 100, TypicalValue: ptr(75.0)},
}

// rockStrengthDB maps rock strength to UCS (MPa)
var rockStrengthDB = map[RockStrength]StrengthRange{
	RockStrengthVeryWeak:         {LowerBound: 0.25, UpperBound: 1.0, TypicalValue: ptr(0.6)},
	RockStrengthWeak:             {LowerBound: 1.0, UpperBound: 5.0, TypicalValue: ptr(2.5)},
	RockStrengthModeratelyWeak:   {LowerBound: 5.0, UpperBound: 12.5, TypicalValue: ptr(8.0)},
	RockStrengthModeratelyStrong: {LowerBound: 12.5, UpperBound: 50.0, TypicalValue: ptr(25.0)},
	RockStrengthStrong:           {LowerBound: 50.0, UpperBound: 100.0, TypicalValue: ptr(75.0)},
	RockStrengthVeryStrong:       {LowerBound: 100.0, UpperBound: 200.0, TypicalValue: ptr(150.0)},
	RockStrengthExtremelyStrong:  {LowerBound: 200.0, UpperBound: 500.0, TypicalValue: ptr(300.0)},
}

// ptr is a helper to create a pointer to a float64
func ptr(f float64) *float64 {
	return &f
}

// GetStrengthParameters returns strength parameters based on material properties
func (db *StrengthDatabase) GetStrengthParameters(
	materialType MaterialType,
	consistency *Consistency,
	density *Density,
	rockStrength *RockStrength,
	primarySoilType *SoilType,
) *StrengthParameters {

	switch materialType {
	case MaterialTypeSoil:
		// For cohesive soils, use undrained shear strength
		if primarySoilType != nil && isCohesive(*primarySoilType) {
			if consistency != nil {
				if strengthRange, ok := cohesiveStrengthDB[*consistency]; ok {
					return &StrengthParameters{
						ParameterType: StrengthParameterUndrainedShear,
						Range:         strengthRange,
						Confidence:    0.8,
					}
				}
			}
		} else if primarySoilType != nil && isGranular(*primarySoilType) {
			// For granular soils, use SPT N-value
			if density != nil {
				if strengthRange, ok := granularStrengthDB[*density]; ok {
					return &StrengthParameters{
						ParameterType: StrengthParameterSPTN,
						Range:         strengthRange,
						Confidence:    0.75, // Slightly lower confidence for SPT correlations
					}
				}
			}
		}
	case MaterialTypeRock:
		// For rock, use unconfined compressive strength
		if rockStrength != nil {
			if strengthRange, ok := rockStrengthDB[*rockStrength]; ok {
				return &StrengthParameters{
					ParameterType: StrengthParameterUCS,
					Range:         strengthRange,
					Confidence:    0.7, // Lower confidence for rock strength correlations
				}
			}
		}
	}

	return nil
}

// isCohesive checks if a soil type is cohesive
func isCohesive(soilType SoilType) bool {
	return soilType == SoilTypeClay || soilType == SoilTypeSilt
}

// isGranular checks if a soil type is granular
func isGranular(soilType SoilType) bool {
	return soilType == SoilTypeSand || soilType == SoilTypeGravel
}

// GetUnits returns the units for a strength parameter type
func GetUnits(paramType StrengthParameterType) string {
	switch paramType {
	case StrengthParameterUCS:
		return "MPa"
	case StrengthParameterUndrainedShear:
		return "kPa"
	case StrengthParameterSPTN:
		return "blows/300mm"
	case StrengthParameterFrictionAngle:
		return "degrees"
	default:
		return ""
	}
}
