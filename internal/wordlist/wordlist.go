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

func Generate(base []string, rules Rules, minLen, maxLen int, emit func(string)) {
	seen := map[string]bool{}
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
		emit(word)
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
}

func Mask(mask string, minLen, maxLen, limit int, emit func(string)) {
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
	if len(sets) == 0 {
		return
	}
	if minLen > 0 && len(sets) < minLen {
		return
	}
	if maxLen > 0 && len(sets) > maxLen {
		return
	}

	indices := make([]int, len(sets))
	buffer := make([]rune, len(sets))
	count := 0
	for {
		for position, choice := range indices {
			buffer[position] = sets[position][choice]
		}
		emit(string(buffer))
		count++
		if limit > 0 && count >= limit {
			return
		}
		position := len(sets) - 1
		for position >= 0 {
			indices[position]++
			if indices[position] < len(sets[position]) {
				break
			}
			indices[position] = 0
			position--
		}
		if position < 0 {
			return
		}
	}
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
