package litholog

import (
	"strings"
)

// levenshteinDistance calculates the Levenshtein distance between two strings
func levenshteinDistance(s1, s2 string) int {
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}

	// Create matrix
	matrix := make([][]int, len(s1)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(s2)+1)
	}

	// Initialize first row and column
	for i := 0; i <= len(s1); i++ {
		matrix[i][0] = i
	}
	for j := 0; j <= len(s2); j++ {
		matrix[0][j] = j
	}

	// Fill matrix
	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			cost := 0
			if s1[i-1] != s2[j-1] {
				cost = 1
			}

			matrix[i][j] = min(
				matrix[i-1][j]+1,      // deletion
				matrix[i][j-1]+1,      // insertion
				matrix[i-1][j-1]+cost, // substitution
			)
		}
	}

	return matrix[len(s1)][len(s2)]
}

// min returns the minimum of three integers
func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// similarityRatio calculates similarity between two strings (0.0 to 1.0)
// Uses Levenshtein distance normalized by the length of the longer string
func similarityRatio(s1, s2 string) float64 {
	s1Lower := strings.ToLower(s1)
	s2Lower := strings.ToLower(s2)

	if s1Lower == s2Lower {
		return 1.0
	}

	distance := levenshteinDistance(s1Lower, s2Lower)
	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}

	if maxLen == 0 {
		return 1.0
	}

	return 1.0 - float64(distance)/float64(maxLen)
}

// fuzzyMatchCaseInsensitive finds the best match for target in options
// Returns the matched string and true if a match above threshold is found
func fuzzyMatchCaseInsensitive(target string, options []string, threshold float64) (string, bool) {
	bestMatch := ""
	bestScore := 0.0

	for _, option := range options {
		score := similarityRatio(target, option)
		if score > bestScore {
			bestScore = score
			bestMatch = option
		}
	}

	if bestScore >= threshold {
		return bestMatch, true
	}

	return "", false
}

// findClosestMatch returns the closest matching string from a list
func findClosestMatch(target string, candidates []string) (string, float64) {
	if len(candidates) == 0 {
		return "", 0.0
	}

	bestMatch := candidates[0]
	bestScore := similarityRatio(target, candidates[0])

	for i := 1; i < len(candidates); i++ {
		score := similarityRatio(target, candidates[i])
		if score > bestScore {
			bestScore = score
			bestMatch = candidates[i]
		}
	}

	return bestMatch, bestScore
}
