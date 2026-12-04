package wordlist

import (
	"strconv"
	"strings"
)

var leet = strings.NewReplacer("a", "@", "e", "3", "i", "1", "o", "0", "s", "$", "A", "@", "E", "3", "I", "1", "O", "0", "S", "$")

const (
	lowers  = "abcdefghijklmnopqrstuvwxyz"
	uppers  = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits  = "0123456789"
	symbols = "!@#$%^&*()-_=+"
)

type Rules struct {
	Case    bool
	Leet    bool
	Years   [2]int
	Digits  bool
	Symbols bool
	Reverse bool
}

func Generate(base []string, rules Rules, minLen, maxLen int) []string {
	seen := map[string]bool{}
	var out []string
	add := func(word string) {
		if word == "" || seen[word] {
			return
		}
		if minLen > 0 && len(word) < minLen {
			return
		}
		if maxLen > 0 && len(word) > maxLen {
			return
		}
		seen[word] = true
		out = append(out, word)
	}

	for _, word := range base {
		variants := []string{word}
		if rules.Case {
			variants = append(variants, strings.ToLower(word), strings.ToUpper(word), capitalize(word))
		}
		if rules.Reverse {
			variants = append(variants, reverse(word))
		}
		expanded := make([]string, 0, len(variants)*2)
		expanded = append(expanded, variants...)
		if rules.Leet {
			for _, variant := range variants {
				expanded = append(expanded, leet.Replace(variant))
			}
		}
		for _, variant := range expanded {
			add(variant)
			if rules.Years[1] >= rules.Years[0] && rules.Years[1] != 0 {
				for year := rules.Years[0]; year <= rules.Years[1]; year++ {
					add(variant + strconv.Itoa(year))
				}
			}
			if rules.Digits {
				for digit := 0; digit <= 99; digit++ {
					add(variant + strconv.Itoa(digit))
				}
			}
			if rules.Symbols {
				for _, symbol := range symbols {
					add(variant + string(symbol))
				}
			}
		}
	}
	return out
}

func Mask(mask string, minLen, maxLen, limit int) []string {
	var sets [][]rune
	runes := []rune(mask)
	for index := 0; index < len(runes); index++ {
		if runes[index] == '?' && index+1 < len(runes) {
			index++
			switch runes[index] {
			case 'l':
				sets = append(sets, []rune(lowers))
			case 'u':
				sets = append(sets, []rune(uppers))
			case 'd':
				sets = append(sets, []rune(digits))
			case 's':
				sets = append(sets, []rune(symbols))
			case 'a':
				sets = append(sets, []rune(lowers+uppers+digits+symbols))
			default:
				sets = append(sets, []rune{runes[index]})
			}
		} else {
			sets = append(sets, []rune{runes[index]})
		}
	}

	out := []string{""}
	for _, set := range sets {
		next := make([]string, 0, len(out)*len(set))
		for _, prefix := range out {
			for _, char := range set {
				next = append(next, prefix+string(char))
			}
			if limit > 0 && len(next) > limit {
				break
			}
		}
		out = next
		if limit > 0 && len(out) > limit {
			out = out[:limit]
		}
	}

	filtered := out[:0]
	for _, word := range out {
		if minLen > 0 && len(word) < minLen {
			continue
		}
		if maxLen > 0 && len(word) > maxLen {
			continue
		}
		filtered = append(filtered, word)
	}
	return filtered
}

func capitalize(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(strings.ToLower(word))
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

func reverse(word string) string {
	runes := []rune(word)
	for left, right := 0, len(runes)-1; left < right; left, right = left+1, right-1 {
		runes[left], runes[right] = runes[right], runes[left]
	}
	return string(runes)
}
