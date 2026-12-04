package main

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fecailabs/cram/internal/attack"
	"github.com/fecailabs/cram/internal/banner"
	"github.com/fecailabs/cram/internal/cli"
	"github.com/fecailabs/cram/internal/httpx"
	"github.com/fecailabs/cram/internal/output"
	"github.com/fecailabs/cram/internal/wordlist"
)

const version = "0.2.0"

func main() {
	config := cli.Parse(os.Args[1:])

	if config.Version {
		fmt.Println(version)
		return
	}

	color := !config.NoColor && isTerminal(os.Stderr)
	if !config.Quiet {
		fmt.Fprint(os.Stderr, banner.Render(version, color))
	}

	switch config.Mode {
	case "gen":
		runGen(config)
	case "http-post", "http-get", "http-basic", "http-digest":
		runAttack(config)
	case "":
		fmt.Fprintln(os.Stderr, usage())
		os.Exit(1)
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n\n%s\n", config.Mode, usage())
		os.Exit(1)
	}
}

func runAttack(config *cli.Config) {
	if config.URL == "" {
		fail("a target URL is required")
	}

	users := collect(config.User, config.Users)
	passwords := collect(config.Pass, config.Passes)
	var combos []attack.Job
	strategy := config.Strategy

	if config.Combo != "" {
		for _, line := range cli.ReadLines(config.Combo) {
			if user, pass, ok := strings.Cut(line, ":"); ok {
				combos = append(combos, attack.Job{User: user, Pass: pass})
			}
		}
		strategy = "stuff"
	}

	if len(passwords) == 0 && len(combos) == 0 {
		passwords = cli.ReadStdin()
	}
	if strategy != "stuff" && (len(users) == 0 || len(passwords) == 0) {
		fail("supply users (-u/-U) and passwords (-p/-P), or a combo list (-C)")
	}

	var decider attack.Decider
	if matcher, ok := attack.NewMatcher(config.Success, config.Fail); ok {
		decider = matcher
	}
	if !config.Auto && decider == nil {
		fail("supply a match rule (-m status:302 / -f body:invalid) or use --auto")
	}

	method := http.MethodPost
	if config.Mode == "http-get" || config.Mode == "http-digest" {
		method = http.MethodGet
	}
	if config.Method != "" {
		method = strings.ToUpper(config.Method)
	}

	headers := parseHeaders(config.Headers)
	if config.ContentType != "" {
		headers["Content-Type"] = config.ContentType
	}

	var csrf *attack.CSRF
	if config.CSRFURL != "" {
		if config.CSRFPat == "" {
			fail("--csrf-url requires --csrf-regex to locate the token")
		}
		pattern, err := regexp.Compile(config.CSRFPat)
		if err != nil {
			fail("invalid --csrf-regex: " + err.Error())
		}
		csrf = &attack.CSRF{URL: config.CSRFURL, Pattern: pattern, Field: config.CSRFKey}
	}

	engine := &attack.Config{
		URL:      config.URL,
		Method:   method,
		Template: config.Data,
		Basic:    config.Mode == "http-basic",
		Digest:   config.Mode == "http-digest",
		Headers:  headers,
		Decider:  decider,
		Auto:     config.Auto,
		CSRF:     csrf,
		Options: httpx.Options{
			Timeout:  time.Duration(config.Timeout) * time.Second,
			Insecure: config.Insecure,
			Proxy:    config.Proxy,
			Agent:    config.Agent,
			Follow:   config.Follow,
		},
		Concurrency: config.Concurrency,
		Delay:       time.Duration(config.DelayMs) * time.Millisecond,
		Jitter:      time.Duration(config.JitterMs) * time.Millisecond,
		StopUser:    !config.NoStopUser,
		StopAll:     config.StopAll,
		Max:         config.Max,
		Retry:       config.Retry,
		Verbose:     config.Verbose,
	}

	jobs := attack.BuildJobs(strategy, users, passwords, combos)
	found := attack.Run(engine, jobs)

	writer, closer := sink(config.Output)
	defer closer()
	color := !config.NoColor && config.Output == "" && isTerminal(os.Stdout)
	output.Found(writer, found, config.JSON, color)

	if !config.Quiet {
		fmt.Fprintf(os.Stderr, "\n%d credential(s) found across %d attempt(s)\n", len(found), len(jobs))
	}
	if len(found) == 0 {
		os.Exit(1)
	}
}

func runGen(config *cli.Config) {
	base := append([]string{}, config.Words...)
	if config.Base != "" {
		base = append(base, cli.ReadLines(config.Base)...)
	}
	base = append(base, cli.ReadStdin()...)

	writer, closer := sink(config.Output)
	defer closer()

	if config.Mask != "" {
		output.Lines(writer, wordlist.Mask(config.Mask, config.Min, config.Max2, config.Limit))
		return
	}

	if len(base) == 0 {
		fail("supply base words (-w, --base, or stdin), or a --mask")
	}

	rules := wordlist.Rules{Years: parseYears(config.Years)}
	for _, rule := range strings.Split(config.Rules, ",") {
		switch strings.TrimSpace(rule) {
		case "case":
			rules.Case = true
		case "leet":
			rules.Leet = true
		case "digits":
			rules.Digits = true
		case "symbols":
			rules.Symbols = true
		case "reverse":
			rules.Reverse = true
		case "years":
		}
	}
	output.Lines(writer, wordlist.Generate(base, rules, config.Min, config.Max2))
}

func collect(single, list string) []string {
	var out []string
	if single != "" {
		out = append(out, single)
	}
	if list != "" {
		out = append(out, cli.ReadLines(list)...)
	}
	return out
}

func parseHeaders(raw []string) map[string]string {
	headers := map[string]string{}
	for _, item := range raw {
		if key, value, ok := strings.Cut(item, ":"); ok {
			headers[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return headers
}

func parseYears(spec string) [2]int {
	bounds := strings.SplitN(spec, "-", 2)
	if len(bounds) != 2 {
		return [2]int{0, 0}
	}
	low, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
	high, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
	if err1 != nil || err2 != nil {
		return [2]int{0, 0}
	}
	return [2]int{low, high}
}

func sink(path string) (*os.File, func()) {
	if path == "" {
		return os.Stdout, func() {}
	}
	file, err := os.Create(path)
	if err != nil {
		fail("output file: " + err.Error())
	}
	return file, func() { file.Close() }
}

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

func usage() string {
	return "usage:\n" +
		"  cram http-post <url> -U users.txt -P pass.txt --data \"user=^USER^&pass=^PASS^\" -m status:302\n" +
		"  cram http-basic <url> -u admin -P pass.txt -m status:200\n" +
		"  cram http-post <url> -C combos.txt --data \"u=^USER^&p=^PASS^\" -f body:invalid\n" +
		"  cram gen -w admin --rules case,leet,years,digits\n" +
		"  cram gen --mask \"?l?l?l?d?d\""
}
