package wordlist

import "strings"

func ApplyRules(base []string, rules []string, emit func(string)) {
	for _, word := range base {
		for _, rule := range rules {
			if out, ok := applyRule(word, rule); ok {
				emit(out)
			}
		}
	}
}

func ParseRuleLines(content string) []string {
	var rules []string
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimRight(line, "\r")
		if trimmed == "" || strings.HasPrefix(strings.TrimSpace(trimmed), "#") {
			continue
		}
		rules = append(rules, trimmed)
	}
	return rules
}

func decodePos(char rune) int {
	switch {
	case char >= '0' && char <= '9':
		return int(char - '0')
	case char >= 'A' && char <= 'Z':
		return int(char-'A') + 10
	default:
		return 0
	}
}

func applyRule(word, rule string) (string, bool) {
	w := []rune(word)
	r := []rune(rule)
	index := 0

	next := func() (rune, bool) {
		if index < len(r) {
			char := r[index]
			index++
			return char, true
		}
		return 0, false
	}

	for index < len(r) {
		op := r[index]
		index++
		switch op {
		case ' ', ':':
		case 'l':
			w = []rune(strings.ToLower(string(w)))
		case 'u':
			w = []rune(strings.ToUpper(string(w)))
		case 'c':
			w = caseFirst(w, true)
		case 'C':
			w = caseFirst(w, false)
		case 't':
			w = toggleAll(w)
		case 'T':
			if char, ok := next(); ok {
				pos := decodePos(char)
				if pos < len(w) {
					w[pos] = swapCase(w[pos])
				}
			}
		case 'r':
			w = reverseRunes(w)
		case 'd':
			w = append(w, append([]rune(nil), w...)...)
		case 'f':
			w = append(w, reverseRunes(append([]rune(nil), w...))...)
		case 'p':
			if char, ok := next(); ok {
				count := decodePos(char)
				original := append([]rune(nil), w...)
				for repeat := 0; repeat < count; repeat++ {
					w = append(w, original...)
				}
			}
		case '{':
			if len(w) > 1 {
				w = append(w[1:], w[0])
			}
		case '}':
			if len(w) > 1 {
				w = append([]rune{w[len(w)-1]}, w[:len(w)-1]...)
			}
		case '[':
			if len(w) > 0 {
				w = w[1:]
			}
		case ']':
			if len(w) > 0 {
				w = w[:len(w)-1]
			}
		case 'D':
			if char, ok := next(); ok {
				pos := decodePos(char)
				if pos < len(w) {
					w = append(w[:pos], w[pos+1:]...)
				}
			}
		case 'z':
			if char, ok := next(); ok && len(w) > 0 {
				count := decodePos(char)
				prefix := make([]rune, count)
				for position := range prefix {
					prefix[position] = w[0]
				}
				w = append(prefix, w...)
			}
		case 'Z':
			if char, ok := next(); ok && len(w) > 0 {
				count := decodePos(char)
				last := w[len(w)-1]
				for repeat := 0; repeat < count; repeat++ {
					w = append(w, last)
				}
			}
		case 'q':
			doubled := make([]rune, 0, len(w)*2)
			for _, char := range w {
				doubled = append(doubled, char, char)
			}
			w = doubled
		case '$':
			if char, ok := next(); ok {
				w = append(w, char)
			}
		case '^':
			if char, ok := next(); ok {
				w = append([]rune{char}, w...)
			}
		case 's':
			first, ok1 := next()
			second, ok2 := next()
			if ok1 && ok2 {
				w = []rune(strings.ReplaceAll(string(w), string(first), string(second)))
			}
		case '@':
			if char, ok := next(); ok {
				w = []rune(strings.ReplaceAll(string(w), string(char), ""))
			}
		case 'o':
			pos, ok1 := next()
			char, ok2 := next()
			if ok1 && ok2 {
				at := decodePos(pos)
				if at < len(w) {
					w[at] = char
				}
			}
		case 'i':
			pos, ok1 := next()
			char, ok2 := next()
			if ok1 && ok2 {
				at := decodePos(pos)
				if at <= len(w) {
					w = append(w[:at], append([]rune{char}, w[at:]...)...)
				}
			}
		case '<':
			if char, ok := next(); ok && !(len(w) < decodePos(char)) {
				return "", false
			}
		case '>':
			if char, ok := next(); ok && !(len(w) > decodePos(char)) {
				return "", false
			}
		case '!':
			if char, ok := next(); ok && strings.ContainsRune(string(w), char) {
				return "", false
			}
		case '/':
			if char, ok := next(); ok && !strings.ContainsRune(string(w), char) {
				return "", false
			}
		}
	}
	return string(w), true
}

func caseFirst(w []rune, upperFirst bool) []rune {
	if len(w) == 0 {
		return w
	}
	lowered := []rune(strings.ToLower(string(w)))
	if upperFirst {
		lowered[0] = []rune(strings.ToUpper(string(lowered[0])))[0]
	} else {
		upper := []rune(strings.ToUpper(string(w)))
		upper[0] = lowered[0]
		return upper
	}
	return lowered
}

func toggleAll(w []rune) []rune {
	out := make([]rune, len(w))
	for index, char := range w {
		out[index] = swapCase(char)
	}
	return out
}

func swapCase(char rune) rune {
	lower := []rune(strings.ToLower(string(char)))[0]
	if char == lower {
		return []rune(strings.ToUpper(string(char)))[0]
	}
	return lower
}

func reverseRunes(w []rune) []rune {
	for left, right := 0, len(w)-1; left < right; left, right = left+1, right-1 {
		w[left], w[right] = w[right], w[left]
	}
	return w
}
