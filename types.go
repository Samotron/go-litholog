package litholog

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MaterialType represents whether the material is soil or rock
type MaterialType int

const (
	MaterialTypeSoil MaterialType = iota
	MaterialTypeRock
)

func (m MaterialType) String() string {
	switch m {
	case MaterialTypeSoil:
		return "soil"
	case MaterialTypeRock:
		return "rock"
	default:
		return "unknown"
	}
}

func (m MaterialType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

// Consistency represents soil consistency (very soft to hard)
type Consistency int

const (
	ConsistencyVerySoft Consistency = iota
	ConsistencySoft
	ConsistencyFirm
	ConsistencyStiff
	ConsistencyVeryStiff
	ConsistencyHard
	ConsistencySoftToFirm
	ConsistencyFirmToStiff
	ConsistencyStiffToVeryStiff
)

func (c Consistency) String() string {
	switch c {
	case ConsistencyVerySoft:
		return "very soft"
	case ConsistencySoft:
		return "soft"
	case ConsistencyFirm:
		return "firm"
	case ConsistencyStiff:
		return "stiff"
	case ConsistencyVeryStiff:
		return "very stiff"
	case ConsistencyHard:
		return "hard"
	case ConsistencySoftToFirm:
		return "soft to firm"
	case ConsistencyFirmToStiff:
		return "firm to stiff"
	case ConsistencyStiffToVeryStiff:
		return "stiff to very stiff"
	default:
		return ""
	}
}

func (c Consistency) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

func ParseConsistency(s string) (Consistency, bool) {
	lower := strings.ToLower(strings.TrimSpace(s))
	switch lower {
	case "very soft":
		return ConsistencyVerySoft, true
	case "soft":
		return ConsistencySoft, true
	case "firm":
		return ConsistencyFirm, true
	case "stiff":
		return ConsistencyStiff, true
	case "very stiff":
		return ConsistencyVeryStiff, true
	case "hard":
		return ConsistencyHard, true
	case "soft to firm":
		return ConsistencySoftToFirm, true
	case "firm to stiff":
		return ConsistencyFirmToStiff, true
	case "stiff to very stiff":
		return ConsistencyStiffToVeryStiff, true
	default:
		return 0, false
	}
}

// Density represents soil density (very loose to very dense)
type Density int

const (
	DensityVeryLoose Density = iota
	DensityLoose
	DensityMediumDense
	DensityDense
	DensityVeryDense
)

func (d Density) String() string {
	switch d {
	case DensityVeryLoose:
		return "very loose"
	case DensityLoose:
		return "loose"
	case DensityMediumDense:
		return "medium dense"
	case DensityDense:
		return "dense"
	case DensityVeryDense:
		return "very dense"
	default:
		return ""
	}
}

func (d Density) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func ParseDensity(s string) (Density, bool) {
	lower := strings.ToLower(strings.TrimSpace(s))
	switch lower {
	case "very loose":
		return DensityVeryLoose, true
	case "loose":
		return DensityLoose, true
	case "medium dense":
		return DensityMediumDense, true
	case "dense":
		return DensityDense, true
	case "very dense":
		return DensityVeryDense, true
	default:
		return 0, false
	}
}

// SoilType represents primary soil types
type SoilType int

const (
	SoilTypeClay SoilType = iota
	SoilTypeSilt
	SoilTypeSand
	SoilTypeGravel
	SoilTypePeat
	SoilTypeOrganic
)

func (s SoilType) String() string {
	switch s {
	case SoilTypeClay:
		return "CLAY"
	case SoilTypeSilt:
		return "SILT"
	case SoilTypeSand:
		return "SAND"
	case SoilTypeGravel:
		return "GRAVEL"
	case SoilTypePeat:
		return "PEAT"
	case SoilTypeOrganic:
		return "ORGANIC"
	default:
		return ""
	}
}

func (s SoilType) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func ParseSoilType(str string) (SoilType, bool) {
	lower := strings.ToLower(strings.TrimSpace(str))
	switch lower {
	case "clay":
		return SoilTypeClay, true
	case "silt":
		return SoilTypeSilt, true
	case "sand":
		return SoilTypeSand, true
	case "gravel":
		return SoilTypeGravel, true
	case "peat":
		return SoilTypePeat, true
	case "organic":
		return SoilTypeOrganic, true
	default:
		return 0, false
	}
}

// RockType represents primary rock types
type RockType int

const (
	RockTypeLimestone RockType = iota
	RockTypeSandstone
	RockTypeMudstone
	RockTypeShale
	RockTypeGranite
	RockTypeBasalt
	RockTypeChalk
	RockTypeDolomite
	RockTypeQuartzite
	RockTypeSlate
	RockTypeSchist
	RockTypeGneiss
	RockTypeMarble
	RockTypeConglomerate
	RockTypeBreccia
)

func (r RockType) String() string {
	switch r {
	case RockTypeLimestone:
		return "LIMESTONE"
	case RockTypeSandstone:
		return "SANDSTONE"
	case RockTypeMudstone:
		return "MUDSTONE"
	case RockTypeShale:
		return "SHALE"
	case RockTypeGranite:
		return "GRANITE"
	case RockTypeBasalt:
		return "BASALT"
	case RockTypeChalk:
		return "CHALK"
	case RockTypeDolomite:
		return "DOLOMITE"
	case RockTypeQuartzite:
		return "QUARTZITE"
	case RockTypeSlate:
		return "SLATE"
	case RockTypeSchist:
		return "SCHIST"
	case RockTypeGneiss:
		return "GNEISS"
	case RockTypeMarble:
		return "MARBLE"
	case RockTypeConglomerate:
		return "CONGLOMERATE"
	case RockTypeBreccia:
		return "BRECCIA"
	default:
		return ""
	}
}

func (r RockType) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func ParseRockType(str string) (RockType, bool) {
	lower := strings.ToLower(strings.TrimSpace(str))
	switch lower {
	case "limestone":
		return RockTypeLimestone, true
	case "sandstone":
		return RockTypeSandstone, true
	case "mudstone":
		return RockTypeMudstone, true
	case "shale":
		return RockTypeShale, true
	case "granite":
		return RockTypeGranite, true
	case "basalt":
		return RockTypeBasalt, true
	case "chalk":
		return RockTypeChalk, true
	case "dolomite":
		return RockTypeDolomite, true
	case "quartzite":
		return RockTypeQuartzite, true
	case "slate":
		return RockTypeSlate, true
	case "schist":
		return RockTypeSchist, true
	case "gneiss":
		return RockTypeGneiss, true
	case "marble":
		return RockTypeMarble, true
	case "conglomerate":
		return RockTypeConglomerate, true
	case "breccia":
		return RockTypeBreccia, true
	default:
		return 0, false
	}
}

// RockStrength represents rock strength classification
type RockStrength int

const (
	RockStrengthVeryWeak RockStrength = iota
	RockStrengthWeak
	RockStrengthModeratelyWeak
	RockStrengthModeratelyStrong
	RockStrengthStrong
	RockStrengthVeryStrong
	RockStrengthExtremelyStrong
)

func (r RockStrength) String() string {
	switch r {
	case RockStrengthVeryWeak:
		return "very weak"
	case RockStrengthWeak:
		return "weak"
	case RockStrengthModeratelyWeak:
		return "moderately weak"
	case RockStrengthModeratelyStrong:
		return "moderately strong"
	case RockStrengthStrong:
		return "strong"
	case RockStrengthVeryStrong:
		return "very strong"
	case RockStrengthExtremelyStrong:
		return "extremely strong"
	default:
		return ""
	}
}

func (r RockStrength) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func ParseRockStrength(str string) (RockStrength, bool) {
	lower := strings.ToLower(strings.TrimSpace(str))
	switch lower {
	case "very weak":
		return RockStrengthVeryWeak, true
	case "weak":
		return RockStrengthWeak, true
	case "moderately weak":
		return RockStrengthModeratelyWeak, true
	case "moderately strong":
		return RockStrengthModeratelyStrong, true
	case "strong":
		return RockStrengthStrong, true
	case "very strong":
		return RockStrengthVeryStrong, true
	case "extremely strong":
		return RockStrengthExtremelyStrong, true
	default:
		return 0, false
	}
}

// WeatheringGrade represents weathering grade for rocks
type WeatheringGrade int

const (
	WeatheringFresh WeatheringGrade = iota
	WeatheringSlightly
	WeatheringModerately
	WeatheringHighly
	WeatheringCompletely
)

func (w WeatheringGrade) String() string {
	switch w {
	case WeatheringFresh:
		return "fresh"
	case WeatheringSlightly:
		return "slightly weathered"
	case WeatheringModerately:
		return "moderately weathered"
	case WeatheringHighly:
		return "highly weathered"
	case WeatheringCompletely:
		return "completely weathered"
	default:
		return ""
	}
}

func (w WeatheringGrade) MarshalJSON() ([]byte, error) {
	return json.Marshal(w.String())
}

func ParseWeatheringGrade(str string) (WeatheringGrade, bool) {
	lower := strings.ToLower(strings.TrimSpace(str))
	switch lower {
	case "fresh":
		return WeatheringFresh, true
	case "slightly weathered":
		return WeatheringSlightly, true
	case "moderately weathered":
		return WeatheringModerately, true
	case "highly weathered":
		return WeatheringHighly, true
	case "completely weathered":
		return WeatheringCompletely, true
	default:
		return 0, false
	}
}

// RockStructure represents rock structural features
type RockStructure int

const (
	RockStructureMassive RockStructure = iota
	RockStructureBedded
	RockStructureJointed
	RockStructureFractured
	RockStructureFoliated
	RockStructureLaminated
)

func (r RockStructure) String() string {
	switch r {
	case RockStructureMassive:
		return "massive"
	case RockStructureBedded:
		return "bedded"
	case RockStructureJointed:
		return "jointed"
	case RockStructureFractured:
		return "fractured"
	case RockStructureFoliated:
		return "foliated"
	case RockStructureLaminated:
		return "laminated"
	default:
		return ""
	}
}

func (r RockStructure) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func ParseRockStructure(str string) (RockStructure, bool) {
	lower := strings.ToLower(strings.TrimSpace(str))
	switch lower {
	case "massive":
		return RockStructureMassive, true
	case "bedded":
		return RockStructureBedded, true
	case "jointed":
		return RockStructureJointed, true
	case "fractured":
		return RockStructureFractured, true
	case "foliated":
		return RockStructureFoliated, true
	case "laminated":
		return RockStructureLaminated, true
	default:
		return 0, false
	}
}

// Color represents geological material colors
type Color int

const (
	ColorGray Color = iota
	ColorGrey
	ColorBrown
	ColorRed
	ColorYellow
	ColorOrange
	ColorBlack
	ColorWhite
	ColorGreen
	ColorBlue
	ColorPink
	ColorPurple
	ColorTan
	ColorBuff
	ColorDarkGray
	ColorLightGray
	ColorDarkBrown
	ColorLightBrown
	ColorReddishBrown
	ColorYellowishBrown
)

func (c Color) String() string {
	switch c {
	case ColorGray:
		return "gray"
	case ColorGrey:
		return "grey"
	case ColorBrown:
		return "brown"
	case ColorRed:
		return "red"
	case ColorYellow:
		return "yellow"
	case ColorOrange:
		return "orange"
	case ColorBlack:
		return "black"
	case ColorWhite:
		return "white"
	case ColorGreen:
		return "green"
	case ColorBlue:
		return "blue"
	case ColorPink:
		return "pink"
	case ColorPurple:
		return "purple"
	case ColorTan:
		return "tan"
	case ColorBuff:
		return "buff"
	case ColorDarkGray:
		return "dark gray"
	case ColorLightGray:
		return "light gray"
	case ColorDarkBrown:
		return "dark brown"
	case ColorLightBrown:
		return "light brown"
	case ColorReddishBrown:
		return "reddish brown"
	case ColorYellowishBrown:
		return "yellowish brown"
	default:
		return ""
	}
}

func (c Color) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

// SecondaryConstituent represents secondary soil components
type SecondaryConstituent struct {
	Amount   string `json:"amount"`
	SoilType string `json:"soil_type"`
}

// StrengthParameterType represents the type of strength measurement
type StrengthParameterType int

const (
	StrengthParameterUCS StrengthParameterType = iota
	StrengthParameterUndrainedShear
	StrengthParameterSPTN
	StrengthParameterFrictionAngle
)

func (s StrengthParameterType) String() string {
	switch s {
	case StrengthParameterUCS:
		return "UCS"
	case StrengthParameterUndrainedShear:
		return "undrained_shear_strength"
	case StrengthParameterSPTN:
		return "SPT_N_value"
	case StrengthParameterFrictionAngle:
		return "friction_angle"
	default:
		return ""
	}
}

func (s StrengthParameterType) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// StrengthRange represents a range of strength values
type StrengthRange struct {
	LowerBound   float64  `json:"lower_bound"`
	UpperBound   float64  `json:"upper_bound"`
	TypicalValue *float64 `json:"typical_value,omitempty"`
}

// GetMidpoint returns the midpoint of the range
func (s StrengthRange) GetMidpoint() float64 {
	return (s.LowerBound + s.UpperBound) / 2.0
}

// StrengthParameters represents strength measurement data
type StrengthParameters struct {
	ParameterType StrengthParameterType `json:"parameter_type"`
	Range         StrengthRange         `json:"value_range"`
	Confidence    float64               `json:"confidence"`
}

// SoilDescription represents a fully parsed geological description
type SoilDescription struct {
	RawDescription        string                 `json:"raw_description"`
	MaterialType          MaterialType           `json:"material_type"`
	Consistency           *Consistency           `json:"consistency,omitempty"`
	Density               *Density               `json:"density,omitempty"`
	PrimarySoilType       *SoilType              `json:"primary_soil_type,omitempty"`
	RockStrength          *RockStrength          `json:"rock_strength,omitempty"`
	WeatheringGrade       *WeatheringGrade       `json:"weathering_grade,omitempty"`
	RockStructure         *RockStructure         `json:"rock_structure,omitempty"`
	PrimaryRockType       *RockType              `json:"primary_rock_type,omitempty"`
	SecondaryConstituents []SecondaryConstituent `json:"secondary_constituents,omitempty"`
	StrengthParameters    *StrengthParameters    `json:"strength_parameters,omitempty"`
	Color                 *Color                 `json:"color,omitempty"`
	MoistureContent       string                 `json:"moisture_content,omitempty"`
	Confidence            float64                `json:"confidence"`
	IsValid               bool                   `json:"is_valid"`
	ValidationErrors      []string               `json:"validation_errors,omitempty"`
	SpellingCorrections   []SpellingCorrection   `json:"spelling_corrections,omitempty"`
}

// SpellingCorrection represents a spelling correction made during parsing
type SpellingCorrection struct {
	Original        string  `json:"original"`
	Corrected       string  `json:"corrected"`
	SimilarityScore float64 `json:"similarity_score"`
}

// ToJSON converts the description to JSON string
func (s *SoilDescription) ToJSON() (string, error) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal to JSON: %w", err)
	}
	return string(data), nil
}

// FromJSON parses a JSON string into a SoilDescription
func FromJSON(jsonStr string) (*SoilDescription, error) {
	var desc SoilDescription
	if err := json.Unmarshal([]byte(jsonStr), &desc); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}
	return &desc, nil
}
