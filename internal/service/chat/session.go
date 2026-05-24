package chat

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

var profanityList = []string{
	"damn", "hell", "crap", "stupid", "idiot", "moron",
	// Add more as needed - this is a lightweight filter
}

// GenerateSessionName creates a session name from the first user message
func GenerateSessionName(question string) string {
	if question == "" {
		return "New Session"
	}

	// Extract keywords (first 3-5 meaningful words)
	words := extractMeaningfulWords(question)
	if len(words) >= 3 {
		name := strings.Join(words[:min(5, len(words))], " ")
		if len(name) > 50 {
			name = name[:50]
		}
		if containsProfanity(name) {
			return fallbackName(question)
		}
		return name
	}

	return fallbackName(question)
}

// fallbackName returns the first 30 characters of the question
func fallbackName(question string) string {
	if len(question) <= 30 {
		return question
	}
	return question[:30]
}

// extractMeaningfulWords filters out stop words and short words
func extractMeaningfulWords(text string) []string {
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"may": true, "might": true, "must": true, "shall": true, "can": true,
		"need": true, "dare": true, "ought": true, "used": true, "to": true,
		"of": true, "in": true, "for": true, "on": true, "with": true,
		"at": true, "by": true, "from": true, "as": true, "into": true,
		"through": true, "during": true, "before": true, "after": true,
		"above": true, "below": true, "between": true, "under": true,
		"and": true, "but": true, "or": true, "yet": true, "so": true,
		"if": true, "because": true, "although": true, "though": true,
		"while": true, "where": true, "when": true, "that": true,
		"which": true, "who": true, "whom": true, "whose": true,
		"what": true, "this": true, "these": true, "those": true,
		"i": true, "you": true, "he": true, "she": true, "it": true,
		"we": true, "they": true, "me": true, "him": true, "her": true,
		"us": true, "them": true, "my": true, "your": true, "his": true,
		"its": true, "our": true, "their": true, "mine": true, "yours": true,
		"hers": true, "ours": true, "theirs": true, "myself": true,
		"yourself": true, "himself": true, "herself": true, "itself": true,
		"ourselves": true, "yourselves": true, "themselves": true,
	}

	words := strings.Fields(text)
	var meaningful []string
	for _, word := range words {
		cleaned := strings.ToLower(strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		}))
		if len(cleaned) > 2 && !stopWords[cleaned] {
			meaningful = append(meaningful, cleaned)
		}
	}
	return meaningful
}

// containsProfanity checks if text contains offensive words
func containsProfanity(text string) bool {
	lower := strings.ToLower(text)
	for _, word := range profanityList {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// MakeUniqueName appends a discriminator if needed
func MakeUniqueName(name string, existingNames []string) string {
	if !contains(existingNames, name) {
		return name
	}

	// Try timestamp discriminator
	discriminator := time.Now().Format("2006-01-02")
	newName := name + " (" + discriminator + ")"
	if !contains(existingNames, newName) {
		return newName
	}

	// Try sequential number
	for i := 1; i <= 999; i++ {
		newName = fmt.Sprintf("%s (%d)", name, i)
		if !contains(existingNames, newName) {
			return newName
		}
	}

	return name + " (duplicate)"
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
