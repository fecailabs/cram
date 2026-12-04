package wordlist

import "strings"

var keyboardSequences = []string{
	"`1234567890-=",
	"qwertyuiop[]\\",
	"asdfghjkl;'",
	"zxcvbnm,./",
	"1qaz",
	"2wsx",
	"3edc",
	"4rfv",
	"5tgb",
	"6yhn",
	"7ujm",
	"8ik,",
	"9ol.",
	"1qaz2wsx",
	"2wsx3edc",
	"1q2w3e4r",
	"q1w2e3r4",
	"zaq12wsx",
	"1qazxsw2",
	"qazwsx",
	"qazwsxedc",
	"1234qwer",
	"asdfzxcv",
}

var shiftRow = map[rune]rune{
	'1': '!', '2': '@', '3': '#', '4': '$', '5': '%',
	'6': '^', '7': '&', '8': '*', '9': '(', '0': ')',
	'-': '_', '=': '+', '[': '{', ']': '}', ';': ':',
	'\'': '"', ',': '<', '.': '>', '/': '?', '\\': '|',
}

func Keyboard(minLen, maxLen int, emit func(string)) {
	if minLen <= 0 {
		minLen = 4
	}
	if maxLen <= 0 {
		maxLen = 8
	}
	seen := map[string]bool{}
	add := func(word string) {
		if len(word) < minLen || len(word) > maxLen || seen[word] {
			return
		}
		seen[word] = true
		emit(word)
	}
	for _, sequence := range keyboardSequences {
		runes := []rune(sequence)
		for start := 0; start < len(runes); start++ {
			for end := start + 1; end <= len(runes); end++ {
				segment := runes[start:end]
				if len(segment) < minLen || len(segment) > maxLen {
					continue
				}
				forward := string(segment)
				add(forward)
				add(reverseString(forward))
				add(strings.ToUpper(forward))
				add(shiftString(segment))
			}
		}
	}
}

func shiftString(segment []rune) string {
	out := make([]rune, len(segment))
	for index, char := range segment {
		if char >= 'a' && char <= 'z' {
			out[index] = char - 32
		} else if replacement, ok := shiftRow[char]; ok {
			out[index] = replacement
		} else {
			out[index] = char
		}
	}
	return string(out)
}

func reverseString(value string) string {
	return string(reverseRunes([]rune(value)))
}
