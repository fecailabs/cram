package attack

import (
	"strconv"
	"strings"

	"github.com/fecailabs/cram/internal/httpx"
)

type Condition struct {
	kind    string
	negate  bool
	text    string
	op      byte
	low     int
	high    int
	seconds float64
}

type Matcher struct {
	success []Condition
	fail    []Condition
}

type Decider interface {
	Succeeded(*httpx.Response) bool
}

type AutoMatcher struct {
	status   int
	length   int
	redirect bool
}

func Calibrate(response *httpx.Response) AutoMatcher {
	return AutoMatcher{status: response.Status, length: response.Length, redirect: response.Location != ""}
}

func (a AutoMatcher) Succeeded(response *httpx.Response) bool {
	if response.Status >= 500 {
		return false
	}
	if response.Status != a.status {
		return true
	}
	if (response.Location != "") != a.redirect {
		return true
	}
	delta := response.Length - a.length
	if delta < 0 {
		delta = -delta
	}
	threshold := a.length / 20
	if threshold < 32 {
		threshold = 32
	}
	return delta > threshold
}

func ParseCondition(spec string) (Condition, bool) {
	condition := Condition{}
	if strings.HasPrefix(spec, "!") {
		condition.negate = true
		spec = spec[1:]
	}
	parts := strings.SplitN(spec, ":", 2)
	if len(parts) != 2 {
		return condition, false
	}
	condition.kind = strings.ToLower(parts[0])
	value := parts[1]
	switch condition.kind {
	case "body", "loc", "header":
		condition.text = value
	case "status":
		if lo, hi, ok := parseRange(value); ok {
			condition.low = lo
			condition.high = hi
		} else {
			return condition, false
		}
	case "len":
		op, number, ok := parseNumeric(value)
		if !ok {
			return condition, false
		}
		condition.op = op
		condition.low = number
	case "time":
		if value == "" {
			return condition, false
		}
		op := value[0]
		rest := value
		if op == '>' || op == '<' || op == '=' {
			rest = value[1:]
		} else {
			op = '>'
		}
		seconds, err := strconv.ParseFloat(rest, 64)
		if err != nil {
			return condition, false
		}
		condition.op = op
		condition.seconds = seconds
	default:
		return condition, false
	}
	return condition, true
}

func parseRange(value string) (int, int, bool) {
	if strings.Contains(value, "-") {
		bounds := strings.SplitN(value, "-", 2)
		lo, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
		hi, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		return lo, hi, true
	}
	single, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, 0, false
	}
	return single, single, true
}

func parseNumeric(value string) (byte, int, bool) {
	if value == "" {
		return 0, 0, false
	}
	op := value[0]
	rest := value
	if op == '>' || op == '<' || op == '=' {
		rest = value[1:]
	} else {
		op = '='
	}
	number, err := strconv.Atoi(rest)
	if err != nil {
		return 0, 0, false
	}
	return op, number, true
}

func (c Condition) eval(response *httpx.Response) bool {
	result := false
	switch c.kind {
	case "body":
		result = strings.Contains(response.Body, c.text)
	case "loc":
		result = strings.Contains(response.Location, c.text)
	case "header":
		if key, val, ok := strings.Cut(c.text, "="); ok {
			result = strings.Contains(response.Headers.Get(key), val)
		} else {
			result = response.Headers.Get(c.text) != ""
		}
	case "status":
		result = response.Status >= c.low && response.Status <= c.high
	case "len":
		result = compare(response.Length, c.op, c.low)
	case "time":
		result = compareFloat(response.Duration.Seconds(), c.op, c.seconds)
	}
	if c.negate {
		return !result
	}
	return result
}

func compare(value int, op byte, target int) bool {
	switch op {
	case '>':
		return value > target
	case '<':
		return value < target
	default:
		return value == target
	}
}

func compareFloat(value float64, op byte, target float64) bool {
	switch op {
	case '<':
		return value < target
	default:
		return value > target
	}
}

func NewMatcher(success, fail []string) (Matcher, bool) {
	matcher := Matcher{}
	for _, spec := range success {
		condition, ok := ParseCondition(spec)
		if !ok {
			return matcher, false
		}
		matcher.success = append(matcher.success, condition)
	}
	for _, spec := range fail {
		condition, ok := ParseCondition(spec)
		if !ok {
			return matcher, false
		}
		matcher.fail = append(matcher.fail, condition)
	}
	return matcher, len(matcher.success)+len(matcher.fail) > 0
}

func (m Matcher) Succeeded(response *httpx.Response) bool {
	for _, condition := range m.fail {
		if condition.eval(response) {
			return false
		}
	}
	for _, condition := range m.success {
		if !condition.eval(response) {
			return false
		}
	}
	return true
}
