package main

import (
	"bufio"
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
	"github.com/fecailabs/cram/internal/crawl"
	"github.com/fecailabs/cram/internal/httpx"
	"github.com/fecailabs/cram/internal/output"
	"github.com/fecailabs/cram/internal/wordlist"
)

const version = "0.7.0"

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

	if config.RawFile != "" && config.Mode != "gen" {
		runAttack(config)
		return
	}

	switch config.Mode {
	case "gen":
		runGen(config)
	case "crawl":
		runCrawl(config)
	case "profile":
		runProfile(config)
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

	target := config.URL
	method := http.MethodPost
	template := config.Data
	headers := parseHeaders(config.Headers)
	basic := config.Mode == "http-basic"
	digest := config.Mode == "http-digest"
	raw := false

	if config.RawFile != "" {
		parsed, ok := cli.ParseRaw(config.RawFile, config.SSL)
		if !ok {
			fail("could not parse raw request file: " + config.RawFile)
		}
		target = parsed.URL
		method = parsed.Method
		template = parsed.Body
		for key, value := range parsed.Headers {
			if _, set := headers[key]; !set {
				headers[key] = value
			}
		}
		basic = false
		digest = false
		raw = true
	} else {
		if config.Mode == "http-get" || config.Mode == "http-digest" {
			method = http.MethodGet
		}
		if config.Method != "" {
			method = strings.ToUpper(config.Method)
		}
	}

	if target == "" {
		fail("a target URL is required (positional, or via -r)")
	}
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
		URL:      target,
		Method:   method,
		Template: template,
		Basic:    basic,
		Digest:   digest,
		Raw:      raw,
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
		ResumePath:  config.Resume,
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
	if config.Mask == "" && !config.Keyboard && len(base) == 0 {
		base = append(base, cli.ReadStdin()...)
	}

	writer, closer := sink(config.Output)
	defer closer()
	buffered := bufio.NewWriterSize(writer, 1<<20)
	defer buffered.Flush()
	emit := func(word string) {
		buffered.WriteString(word)
		buffered.WriteByte('\n')
	}

	if config.Mask != "" {
		wordlist.Mask(config.Mask, config.Min, config.Max2, config.Limit, emit)
		return
	}

	if config.Keyboard {
		wordlist.Keyboard(config.Min, config.Max2, emit)
		return
	}

	if config.Combine != "" {
		if len(base) == 0 {
			fail("supply left-side words (-w or --base) to combine with --combine")
		}
		right := cli.ReadLines(config.Combine)
		var seps []string
		if config.Sep != "" {
			seps = strings.Split(config.Sep, ",")
		}
		wordlist.Combine(base, right, seps, emit)
		return
	}

	if len(base) == 0 {
		fail("supply base words (-w, --base, or stdin), or a --mask")
	}

	if config.RuleFile != "" {
		content, err := os.ReadFile(config.RuleFile)
		if err != nil {
			fail("rule file: " + err.Error())
		}
		wordlist.ApplyRules(base, wordlist.ParseRuleLines(string(content)), emit)
		return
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
	wordlist.Generate(base, rules, config.Min, config.Max2, emit)
}

func runProfile(config *cli.Config) {
	tokens := []string{}
	for _, value := range []string{config.PName, config.PSurname, config.PNick, config.PPartner, config.PChild, config.PPet, config.PCompany} {
		if value != "" {
			tokens = append(tokens, value)
		}
	}
	tokens = append(tokens, config.Words...)

	var numbers []string
	numbers = append(numbers, dateParts(config.PBirth)...)
	numbers = append(numbers, dateParts(config.PPartnerB)...)
	for _, word := range config.Words {
		if isDigits(word) {
			numbers = append(numbers, word)
		}
	}

	if len(tokens) == 0 {
		fail("profile needs at least one of --name, --surname, --nick, --partner, --child, --pet, --company, or -w")
	}

	writer, closer := sink(config.Output)
	defer closer()
	buffered := bufio.NewWriterSize(writer, 1<<20)
	defer buffered.Flush()
	count := 0
	wordlist.Profile(tokens, numbers, func(word string) {
		buffered.WriteString(word)
		buffered.WriteByte('\n')
		count++
	})
	if !config.Quiet {
		fmt.Fprintf(os.Stderr, "\n%d candidate(s) generated\n", count)
	}
}

func dateParts(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	var parts []string
	if len(value) == 4 {
		parts = append(parts, value, value[2:])
	}
	if len(value) == 8 {
		day, month, year := value[0:2], value[2:4], value[4:8]
		parts = append(parts, day, month, year, year[2:], day+month, month+day, day+month+year[2:])
	}
	parts = append(parts, value)
	return parts
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func runCrawl(config *cli.Config) {
	if config.URL == "" {
		fail("crawl needs a target URL")
	}
	client := httpx.New(httpx.Options{
		Timeout:  time.Duration(config.Timeout) * time.Second,
		Insecure: config.Insecure,
		Proxy:    config.Proxy,
		Agent:    config.Agent,
		Follow:   true,
	})
	words := crawl.Crawl(client, config.URL, crawl.Options{
		Depth:         config.Depth,
		MaxPages:      config.MaxPages,
		MinLen:        config.Min,
		IncludeDigits: config.Digits,
		Lowercase:     config.Lower,
	})

	writer, closer := sink(config.Output)
	defer closer()
	buffered := bufio.NewWriterSize(writer, 1<<20)
	defer buffered.Flush()
	for _, word := range words {
		buffered.WriteString(word)
		buffered.WriteByte('\n')
	}
	if !config.Quiet {
		fmt.Fprintf(os.Stderr, "\n%d unique words collected\n", len(words))
	}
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
		"  cram gen --mask \"?l?l?l?d?d\"\n" +
		"  cram gen --base words.txt --rulefile rules.rule\n" +
		"  cram gen --keyboard --min 6 --maxlen 10\n" +
		"  cram gen --base first.txt --combine second.txt --sep -,_,.\n" +
		"  cram crawl https://host --depth 1 --min 4 -o words.txt\n" +
		"  cram profile --name alex --surname carter --birth 15081990 --pet rex"
}
