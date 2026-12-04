package wordlist

import (
	"strings"
	"testing"
)

func TestKeyboardWalks(t *testing.T) {
	out := collect(func(emit func(string)) { Keyboard(4, 8, emit) })
	joined := "\n" + strings.Join(out, "\n") + "\n"
	for _, want := range []string{"qwer", "qwerty", "asdf", "1qaz", "1qaz2wsx"} {
		if !strings.Contains(joined, "\n"+want+"\n") {
			t.Fatalf("missing keyboard walk %q", want)
		}
	}
	for _, word := range out {
		if len(word) < 4 || len(word) > 8 {
			t.Fatalf("length out of bounds: %q", word)
		}
	}
}

func TestCombine(t *testing.T) {
	var out []string
	Combine([]string{"red", "blue"}, []string{"fox", "car"}, []string{"", "-"}, func(word string) {
		out = append(out, word)
	})
	if len(out) != 8 {
		t.Fatalf("expected 8 combinations, got %d: %v", len(out), out)
	}
	if !contains(out, "redfox") || !contains(out, "blue-car") {
		t.Fatalf("combinations wrong: %v", out)
	}
}
