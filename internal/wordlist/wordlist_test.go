package wordlist

import (
	"strings"
	"testing"
)

func TestGenerateLeetAndDedup(t *testing.T) {
	out := Generate([]string{"pass", "pass"}, Rules{Leet: true}, 0, 0)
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
	out := Generate([]string{"admin"}, Rules{Years: [2]int{2020, 2021}}, 9, 0)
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
	out := Mask("?d?d", 0, 0, 0)
	if len(out) != 100 {
		t.Fatalf("expected 100 combinations, got %d", len(out))
	}
	literal := Mask("pw?d", 0, 0, 0)
	if !contains(literal, "pw0") || !contains(literal, "pw9") {
		t.Fatalf("literal mask wrong: %v", literal)
	}
	bounded := Mask("?l?l?l", 2, 2, 0)
	if len(bounded) != 0 {
		t.Fatalf("length filter should empty 3-char mask at max 2")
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
