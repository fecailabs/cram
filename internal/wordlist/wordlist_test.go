package wordlist

import (
	"strings"
	"testing"
)

func collect(fn func(func(string))) []string {
	var out []string
	fn(func(word string) { out = append(out, word) })
	return out
}

func TestGenerateLeetAndDedup(t *testing.T) {
	out := collect(func(emit func(string)) {
		Generate([]string{"pass", "pass"}, Rules{Leet: true}, 0, 0, emit)
	})
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "p@$$") {
		t.Fatalf("leet form missing: %v", out)
	}
	seen := map[string]int{}
	for _, word := range out {
		seen[word]++
		if seen[word] > 1 {
			t.Fatalf("duplicate word: %s", word)
		}
	}
}

func TestGenerateYearsAndLength(t *testing.T) {
	out := collect(func(emit func(string)) {
		Generate([]string{"admin"}, Rules{Years: [2]int{2020, 2021}}, 9, 0, emit)
	})
	for _, word := range out {
		if len(word) < 9 {
			t.Fatalf("length filter failed: %s", word)
		}
	}
	if !contains(out, "admin2020") || !contains(out, "admin2021") {
		t.Fatalf("year suffixes missing: %v", out)
	}
}

func TestMaskCountAndFilter(t *testing.T) {
	out := collect(func(emit func(string)) { Mask("?d?d", 0, 0, 0, emit) })
	if len(out) != 100 {
		t.Fatalf("expected 100 combinations, got %d", len(out))
	}
	literal := collect(func(emit func(string)) { Mask("pw?d", 0, 0, 0, emit) })
	if !contains(literal, "pw0") || !contains(literal, "pw9") {
		t.Fatalf("literal mask wrong: %v", literal)
	}
	bounded := collect(func(emit func(string)) { Mask("?l?l?l", 2, 2, 0, emit) })
	if len(bounded) != 0 {
		t.Fatalf("length filter should empty 3-char mask at max 2")
	}
	count := 0
	Mask("?d?d?d", 0, 0, 5, func(string) { count++ })
	if count != 5 {
		t.Fatalf("limit not honoured: %d", count)
	}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
