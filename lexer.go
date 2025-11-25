package litholog

import (
	"strings"
	"unicode"
)

// TokenType represents the type of token identified
type TokenType int

const (
	TokenWord TokenType = iota
	TokenConsistencyRange
	TokenConsistency
	TokenDensity
	TokenProportion
	TokenSoilType
	TokenRockType
	TokenRockStrength
	TokenWeatheringGrade
	TokenRockStructure
	TokenAdjective
	TokenColor
	TokenMoistureContent
	TokenPlasticityIndex
	TokenParticleSize
	TokenUnknown
)

// Token represents a lexical token
type Token struct {
	Type            TokenType
	Value           string
	Start           int
	End             int
	CorrectedFrom   string  // Original value if spelling was corrected
	SimilarityScore float64 // Fuzzy match score if corrected
}

// Lexer tokenizes geological descriptions
type Lexer struct {
	input          string
	tokens         []Token
	fuzzyThreshold float64
}

// NewLexer creates a new lexer instance
func NewLexer(input string) *Lexer {
	return &Lexer{
		input:          input,
		tokens:         make([]Token, 0),
		fuzzyThreshold: 0.80,
	}
}

// Tokenize breaks the input into tokens
func (l *Lexer) Tokenize() ([]Token, error) {
	pos := 0

	for pos < len(l.input) {
		// Skip whitespace
		for pos < len(l.input) && unicode.IsSpace(rune(l.input[pos])) {
			pos++
		}

		if pos >= len(l.input) {
			break
		}

		// Try to match multi-word patterns first
		if token, newPos, ok := l.matchConsistencyRange(pos); ok {
			l.tokens = append(l.tokens, token)
			pos = newPos
			continue
		}

		if token, newPos, ok := l.matchMultiWord(pos); ok {
			l.tokens = append(l.tokens, token)
			pos = newPos
			continue
		}

		// Match single words
		start := pos
		for pos < len(l.input) && !unicode.IsSpace(rune(l.input[pos])) {
			pos++
		}

		word := l.input[start:pos]
		tokenType, corrected, score := l.classifyWord(word)

		token := Token{
			Type:  tokenType,
			Value: word,
			Start: start,
			End:   pos,
		}

		if corrected != "" {
			token.CorrectedFrom = word
			token.Value = corrected
			token.SimilarityScore = score
		}

		l.tokens = append(l.tokens, token)
	}

	return l.tokens, nil
}

// matchConsistencyRange tries to match consistency range patterns
func (l *Lexer) matchConsistencyRange(pos int) (Token, int, bool) {
	patterns := []string{
		"soft to firm",
		"firm to stiff",
		"stiff to very stiff",
		"very soft to soft",
	}

	for _, pattern := range patterns {
		if endPos, ok := l.matchPattern(pattern, pos); ok {
			return Token{
				Type:  TokenConsistencyRange,
				Value: l.input[pos:endPos],
				Start: pos,
				End:   endPos,
			}, endPos, true
		}
	}

	return Token{}, pos, false
}

// matchMultiWord tries to match multi-word patterns
func (l *Lexer) matchMultiWord(pos int) (Token, int, bool) {
	patterns := []struct {
		pattern   string
		tokenType TokenType
	}{
		// Soil patterns
		{"very soft", TokenConsistency},
		{"very stiff", TokenConsistency},
		{"very loose", TokenDensity},
		{"very dense", TokenDensity},
		{"medium dense", TokenDensity},
		// Rock strength patterns
		{"very weak", TokenRockStrength},
		{"moderately weak", TokenRockStrength},
		{"moderately strong", TokenRockStrength},
		{"very strong", TokenRockStrength},
		{"extremely strong", TokenRockStrength},
		// Weathering grade patterns
		{"slightly weathered", TokenWeatheringGrade},
		{"moderately weathered", TokenWeatheringGrade},
		{"highly weathered", TokenWeatheringGrade},
		{"completely weathered", TokenWeatheringGrade},
		// Color patterns
		{"dark gray", TokenColor},
		{"dark grey", TokenColor},
		{"light gray", TokenColor},
		{"light grey", TokenColor},
		{"dark brown", TokenColor},
		{"light brown", TokenColor},
		{"reddish brown", TokenColor},
		{"yellowish brown", TokenColor},
		// Plasticity patterns
		{"non plastic", TokenPlasticityIndex},
		{"non-plastic", TokenPlasticityIndex},
		{"low plasticity", TokenPlasticityIndex},
		{"intermediate plasticity", TokenPlasticityIndex},
		{"high plasticity", TokenPlasticityIndex},
		{"extremely high plasticity", TokenPlasticityIndex},
		// Particle size patterns
		{"fine to medium", TokenParticleSize},
		{"medium to coarse", TokenParticleSize},
		{"fine to coarse", TokenParticleSize},
	}

	for _, p := range patterns {
		if endPos, ok := l.matchPattern(p.pattern, pos); ok {
			return Token{
				Type:  p.tokenType,
				Value: l.input[pos:endPos],
				Start: pos,
				End:   endPos,
			}, endPos, true
		}
	}

	return Token{}, pos, false
}

// matchPattern checks if a pattern matches at the given position
func (l *Lexer) matchPattern(pattern string, pos int) (int, bool) {
	if pos+len(pattern) > len(l.input) {
		return pos, false
	}

	substr := l.input[pos : pos+len(pattern)]
	if strings.EqualFold(substr, pattern) {
		return pos + len(pattern), true
	}

	return pos, false
}

// classifyWord determines the token type of a single word
func (l *Lexer) classifyWord(word string) (TokenType, string, float64) {
	lower := strings.ToLower(strings.TrimSpace(word))

	// Check for consistency
	if _, ok := ParseConsistency(lower); ok {
		return TokenConsistency, "", 0
	}

	// Check for density
	if _, ok := ParseDensity(lower); ok {
		return TokenDensity, "", 0
	}

	// Check for soil type
	if _, ok := ParseSoilType(lower); ok {
		return TokenSoilType, "", 0
	}

	// Check for rock type
	if _, ok := ParseRockType(lower); ok {
		return TokenRockType, "", 0
	}

	// Check for rock strength
	if _, ok := ParseRockStrength(lower); ok {
		return TokenRockStrength, "", 0
	}

	// Check for weathering grade
	if _, ok := ParseWeatheringGrade(lower); ok {
		return TokenWeatheringGrade, "", 0
	}

	// Check for rock structure
	if _, ok := ParseRockStructure(lower); ok {
		return TokenRockStructure, "", 0
	}

	// Check for proportion/amount words
	proportions := []string{"slightly", "moderately", "very", "extremely", "with", "and"}
	for _, prop := range proportions {
		if lower == prop {
			return TokenProportion, "", 0
		}
	}

	// Check for adjectives (sandy, clayey, silty, gravelly)
	adjectives := []string{"sandy", "clayey", "silty", "gravelly", "peaty", "organic"}
	for _, adj := range adjectives {
		if lower == adj {
			return TokenAdjective, "", 0
		}
	}

	// Check for common colors
	colors := []string{"gray", "grey", "brown", "red", "yellow", "orange", "black", "white", "green", "blue", "pink", "purple", "tan", "buff"}
	for _, color := range colors {
		if lower == color {
			return TokenColor, "", 0
		}
	}

	// Check common typos
	if corrected, ok := checkCommonTypos(lower); ok {
		// Re-classify the corrected word
		tokenType, _, _ := l.classifyWord(corrected)
		return tokenType, corrected, 0.95
	}

	// If not classified, try fuzzy matching
	if corrected, score := l.tryFuzzyMatch(lower); corrected != "" && score >= l.fuzzyThreshold {
		tokenType, _, _ := l.classifyWord(corrected)
		return tokenType, corrected, score
	}

	return TokenWord, "", 0
}

// checkCommonTypos checks against a dictionary of common typos
func checkCommonTypos(word string) (string, bool) {
	typos := map[string]string{
		"firn":     "firm",
		"frim":     "firm",
		"stif":     "stiff",
		"clai":     "clay",
		"clau":     "clay",
		"caly":     "clay",
		"snad":     "sand",
		"sant":     "sand",
		"limstone": "limestone",
		"sandston": "sandstone",
		"granit":   "granite",
		"mudston":  "mudstone",
		"graval":   "gravel",
		"gravle":   "gravel",
		"silt":     "silt",
		"silty":    "silty",
		"dens":     "dense",
		"densi":    "dense",
		"loos":     "loose",
		"loosee":   "loose",
		"waek":     "weak",
		"stron":    "strong",
		"strongg":  "strong",
		"wethered": "weathered",
		"weatherd": "weathered",
		"joinet":   "jointed",
		"jointd":   "jointed",
		"fracture": "fractured",
		"fracturd": "fractured",
		"masive":   "massive",
		"massiv":   "massive",
	}

	if corrected, ok := typos[word]; ok {
		return corrected, true
	}

	return "", false
}

// tryFuzzyMatch attempts fuzzy matching against known terms
func (l *Lexer) tryFuzzyMatch(word string) (string, float64) {
	// Collect all known terms
	terms := []string{
		// Consistency
		"very soft", "soft", "firm", "stiff", "very stiff", "hard",
		// Density
		"very loose", "loose", "medium dense", "dense", "very dense",
		// Soil types
		"clay", "silt", "sand", "gravel", "peat", "organic",
		// Rock types
		"limestone", "sandstone", "mudstone", "shale", "granite", "basalt",
		"chalk", "dolomite", "quartzite", "slate", "schist", "gneiss", "marble",
		// Rock strength
		"very weak", "weak", "moderately weak", "moderately strong",
		"strong", "very strong", "extremely strong",
		// Weathering
		"fresh", "slightly weathered", "moderately weathered",
		"highly weathered", "completely weathered",
		// Rock structure
		"massive", "bedded", "jointed", "fractured", "foliated", "laminated",
		// Adjectives
		"sandy", "clayey", "silty", "gravelly",
	}

	bestMatch := ""
	bestScore := 0.0

	for _, term := range terms {
		score := similarityRatio(word, term)
		if score > bestScore {
			bestScore = score
			bestMatch = term
		}
	}

	return bestMatch, bestScore
}
