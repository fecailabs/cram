package wordlist

import "testing"

func mustRule(t *testing.T, word, rule, want string) {
	t.Helper()
	got, ok := applyRule(word, rule)
	if !ok {
		t.Fatalf("rule %q rejected %q", rule, word)
	}
	if got != want {
		t.Fatalf("rule %q on %q = %q, want %q", rule, word, got, want)
	}
}

func TestRuleTransforms(t *testing.T) {
	mustRule(t, "ADMIN", "l", "admin")
	mustRule(t, "admin", "u", "ADMIN")
	mustRule(t, "admin", "c", "Admin")
	mustRule(t, "admin", "$1", "admin1")
	mustRule(t, "admin", "^x", "xadmin")
	mustRule(t, "banana", "sa@", "b@n@n@")
	mustRule(t, "abc", "r", "cba")
	mustRule(t, "ab", "d", "abab")
	mustRule(t, "abc", "}", "cab")
	mustRule(t, "abc", "{", "bca")
	mustRule(t, "abc", "]", "ab")
	mustRule(t, "abc", "[", "bc")
	mustRule(t, "admin", "c $1 $2", "Admin12")
	mustRule(t, "pass", "$2 $0 $1 $9", "pass2019")
}

func TestRuleReject(t *testing.T) {
	if _, ok := applyRule("admin", "<4"); ok {
		t.Fatal("<4 should reject length 5")
	}
	if _, ok := applyRule("abc", "<4"); !ok {
		t.Fatal("<4 should keep length 3")
	}
	if _, ok := applyRule("admin", ">4"); !ok {
		t.Fatal(">4 should keep length 5")
	}
	if _, ok := applyRule("zoo", "!z"); ok {
		t.Fatal("!z should reject word with z")
	}
	if _, ok := applyRule("admin", "/z"); ok {
		t.Fatal("/z should reject word without z")
	}
}

func TestParseRuleLines(t *testing.T) {
	rules := ParseRuleLines("l\n# comment\n\n$1\n")
	if len(rules) != 2 || rules[0] != "l" || rules[1] != "$1" {
		t.Fatalf("parsed wrong: %v", rules)
	}
}

func TestApplyRulesEmits(t *testing.T) {
	var out []string
	ApplyRules([]string{"admin"}, []string{"l", "c", "$1"}, func(word string) {
		out = append(out, word)
	})
	if len(out) != 3 || out[0] != "admin" || out[1] != "Admin" || out[2] != "admin1" {
		t.Fatalf("apply wrong: %v", out)
	}
}
