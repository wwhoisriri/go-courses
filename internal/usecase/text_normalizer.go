package usecase

import (
	"strings"
	"unicode"

	"github.com/kljensen/snowball/english"
)

func normalizeWords(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	stemmed := make([]string, 0, len(words))
	for _, word := range words {
		if stem := english.Stem(word, false); stem != "" {
			stemmed = append(stemmed, stem)
		}
	}

	return stemmed
}
