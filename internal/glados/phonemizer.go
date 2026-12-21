package glados

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// The tokenization and phoneme mapping follow nimaid/GLaDOS-TTS, MIT licensed.
const punctuation = "().,:?!/–- "
const delimiters = "().,:?!/– "

var numberPattern = regexp.MustCompile(`[0-9]+`)

var smallNumbers = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
var tens = []string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}

func numberWords(n uint64) string {
	if n < 20 {
		return smallNumbers[n]
	}
	if n < 100 {
		if n%10 == 0 {
			return tens[n/10]
		}
		return tens[n/10] + "-" + smallNumbers[n%10]
	}
	if n < 1000 {
		prefix := smallNumbers[n/100] + " hundred"
		if n%100 == 0 {
			return prefix
		}
		return prefix + " and " + numberWords(n%100)
	}
	for _, group := range []struct {
		size uint64
		name string
	}{{1_000_000_000_000_000_000, "quintillion"}, {1_000_000_000_000_000, "quadrillion"}, {1_000_000_000_000, "trillion"}, {1_000_000_000, "billion"}, {1_000_000, "million"}, {1000, "thousand"}} {
		if n >= group.size {
			prefix := numberWords(n/group.size) + " " + group.name
			if n%group.size == 0 {
				return prefix
			}
			if n%group.size < 100 {
				return prefix + " and " + numberWords(n%group.size)
			}
			return prefix + ", " + numberWords(n%group.size)
		}
	}
	return ""
}

func normalize(text string) string {
	// Match the upstream normalization by converting the parts separately.
	decimal := regexp.MustCompile(`([0-9]+)\.([0-9]+)`)
	text = decimal.ReplaceAllStringFunc(text, func(value string) string {
		parts := strings.SplitN(value, ".", 2)
		return parts[0] + " point " + parts[1]
	})
	text = numberPattern.ReplaceAllStringFunc(text, func(value string) string {
		n, err := strconv.ParseUint(value, 10, 64)
		if err == nil {
			return numberWords(n)
		}
		var digits []string
		for _, r := range value {
			digits = append(digits, smallNumbers[r-'0'])
		}
		return strings.Join(digits, " ")
	})
	text = strings.ReplaceAll(text, "%", " percent ")
	text = strings.ReplaceAll(text, "/", " slash ")
	return strings.Join(strings.Fields(text), " ")
}

func splitText(text string) []string {
	var words []string
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(punctuation, r) {
			continue
		}
		if strings.ContainsRune(delimiters, r) {
			flush()
			words = append(words, string(r))
		} else {
			word.WriteRune(r)
		}
	}
	flush()
	return words
}

func splitWord(word string) []string {
	runes := []rune(word)
	var expanded strings.Builder
	for i, r := range runes {
		expanded.WriteRune(r)
		if i+1 < len(runes) && unicode.IsUpper(runes[i+1]) {
			expanded.WriteByte('-')
		}
	}
	var parts []string
	var part strings.Builder
	for _, r := range expanded.String() {
		if r == '-' {
			parts = append(parts, part.String(), "-")
			part.Reset()
		} else {
			part.WriteRune(r)
		}
	}
	parts = append(parts, part.String())
	return parts
}

type predictor func([]string) (map[string]string, error)

func phonemize(text string, dictionary map[string]string, predict predictor) (string, error) {
	words := splitText(normalize(text))
	values := make(map[string]string, len(words))
	missing := make(map[string]bool)
	parts := make(map[string][]string)
	lookup := func(word string) (string, bool) {
		if word == "" || (len([]rune(word)) == 1 && strings.Contains(punctuation, word)) {
			return word, true
		}
		value, ok := dictionary[strings.ToLower(word)]
		if ok {
			return value, true
		}
		value, ok = dictionary[word]
		if ok {
			return value, true
		}
		title := []rune(strings.ToLower(word))
		if len(title) > 0 {
			title[0] = unicode.ToTitle(title[0])
			value, ok = dictionary[string(title)]
		}
		return value, ok
	}
	for _, word := range words {
		if _, ok := values[word]; ok {
			continue
		}
		if value, ok := lookup(word); ok {
			values[word] = value
			continue
		}
		pieces := splitWord(word)
		if len(pieces) <= 1 {
			missing[word] = true
			continue
		}
		parts[word] = pieces
		for _, part := range pieces {
			if value, ok := lookup(part); ok {
				values[part] = value
			} else {
				missing[part] = true
			}
		}
	}
	if len(missing) > 0 {
		unknown := make([]string, 0, len(missing))
		for word := range missing {
			unknown = append(unknown, word)
		}
		predictions, err := predict(unknown)
		if err != nil {
			return "", err
		}
		for _, word := range unknown {
			value, ok := predictions[word]
			if !ok {
				return "", fmt.Errorf("phonemizer did not return %q", word)
			}
			values[word] = value
		}
	}
	var result strings.Builder
	for _, word := range words {
		if pieces, ok := parts[word]; ok {
			for _, part := range pieces {
				result.WriteString(values[part])
			}
		} else {
			result.WriteString(values[word])
		}
	}
	if result.Len() == 0 {
		return "", fmt.Errorf("text contains no pronounceable characters")
	}
	return result.String(), nil
}
