package attack

import (
	"testing"

	"github.com/fecailabs/cram/internal/httpx"
)

func TestSubstituteEscapes(t *testing.T) {
	got := substitute("u=^USER^&p=^PASS^", "a b", "p&d", "")
	if got != "u=a+b&p=p%26d" {
		t.Fatalf("unexpected substitution: %s", got)
	}
}

func TestBuildJobsStrategies(t *testing.T) {
	users := []string{"a", "b"}
	passwords := []string{"1", "2"}
	brute := BuildJobs("brute", users, passwords, nil)
	if len(brute) != 4 || brute[0] != (Job{"a", "1"}) || brute[1] != (Job{"a", "2"}) {
		t.Fatalf("brute order wrong: %+v", brute)
	}
	spray := BuildJobs("spray", users, passwords, nil)
	if spray[0] != (Job{"a", "1"}) || spray[1] != (Job{"b", "1"}) {
		t.Fatalf("spray order wrong: %+v", spray)
	}
	combos := []Job{{"x", "y"}}
	if stuff := BuildJobs("stuff", users, passwords, combos); len(stuff) != 1 || stuff[0] != combos[0] {
		t.Fatalf("stuff wrong: %+v", stuff)
	}
}

func TestMatcherStatusAndFail(t *testing.T) {
	matcher, ok := NewMatcher([]string{"status:302"}, []string{"body:invalid"})
	if !ok {
		t.Fatal("matcher should build")
	}
	if !matcher.Succeeded(&httpx.Response{Status: 302, Body: "ok"}) {
		t.Fatal("302 clean body should succeed")
	}
	if matcher.Succeeded(&httpx.Response{Status: 302, Body: "invalid creds"}) {
		t.Fatal("fail rule should veto")
	}
	if matcher.Succeeded(&httpx.Response{Status: 200, Body: "ok"}) {
		t.Fatal("200 should not match status:302")
	}
}

func TestMatcherLenAndNegate(t *testing.T) {
	matcher, _ := NewMatcher([]string{"len:>5", "!body:denied"}, nil)
	if !matcher.Succeeded(&httpx.Response{Length: 10, Body: "welcome"}) {
		t.Fatal("len>5 and not denied should pass")
	}
	if matcher.Succeeded(&httpx.Response{Length: 10, Body: "denied"}) {
		t.Fatal("negated body should veto")
	}
	if _, ok := NewMatcher([]string{"bogus"}, nil); ok {
		t.Fatal("invalid spec should fail to build")
	}
}
