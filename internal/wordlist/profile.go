package wordlist

import "strings"

var symbolSuffixes = []string{"!", "@", "#", "$", ".", "*", "_", "!!", "123", "1234", "!23"}

var commonNumbers = []string{"1", "12", "123", "1234", "12345", "123456", "007", "69", "666", "777", "321", "0"}

func Profile(words, numbers []string, emit func(string)) {
	seen := map[string]bool{}
	add := func(word string) {
		if word == "" || seen[word] {
			return
		}
		seen[word] = true
		emit(word)
	}

	bases := cleanTokens(words)
	nums := cleanTokens(append(append([]string{}, numbers...), commonNumbers...))

	var variants []string
	variantSeen := map[string]bool{}
	pushVariant := func(value string) {
		if value == "" || variantSeen[value] {
			return
		}
		variantSeen[value] = true
		variants = append(variants, value)
	}

	for _, base := range bases {
		for _, variant := range []string{base, strings.ToLower(base), capitalize(base), strings.ToUpper(base), leet.Replace(base), reverse(base)} {
			pushVariant(variant)
		}
	}

	for _, variant := range variants {
		add(variant)
		for _, number := range nums {
			add(variant + number)
			add(number + variant)
		}
		for _, symbol := range symbolSuffixes {
			add(variant + symbol)
		}
		for _, number := range nums {
			for _, symbol := range symbolSuffixes {
				add(variant + number + symbol)
			}
		}
	}

	for _, first := range bases {
		for _, second := range bases {
			if first == second {
				continue
			}
			add(first + second)
			add(capitalize(first) + capitalize(second))
			add(strings.ToLower(first) + strings.ToLower(second))
			for _, number := range nums {
				add(first + second + number)
			}
		}
	}
}

func cleanTokens(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}
