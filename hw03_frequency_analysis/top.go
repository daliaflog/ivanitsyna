package hw03frequencyanalysis

import (
	"sort"
	"strings"
	"unicode"
)

// Top10 возвращает до десяти самых частых слов с учётом регистра и пунктуации.
func Top10(str string) []string {
	return topWords(str, 10, nil)
}

// Top10Normalized игнорирует регистр и краевую пунктуацию.
func Top10Normalized(str string) []string {
	return topWords(str, 10, normalize)
}

func normalize(word string) string {
	if len(word) > 1 && strings.Trim(word, "-") == "" {
		return word
	}
	return strings.ToLower(strings.TrimFunc(word, unicode.IsPunct))
}

func topWords(str string, limit int, transform func(string) string) []string {
	if limit <= 0 {
		return []string{}
	}

	counts := make(map[string]int)
	for _, word := range strings.Fields(str) {
		if transform != nil {
			word = transform(word)
		}
		if word != "" {
			counts[word]++
		}
	}

	result := make([]string, 0, len(counts))
	for word := range counts {
		result = append(result, word)
	}
	sort.Slice(result, func(i, j int) bool {
		if counts[result[i]] == counts[result[j]] {
			return result[i] < result[j]
		}
		return counts[result[i]] > counts[result[j]]
	})
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}
