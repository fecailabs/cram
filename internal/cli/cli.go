package cli

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Mode        string
	URL         string
	User        string
	Pass        string
	Users       string
	Passes      string
	Combo       string
	Data        string
	Success     []string
	Fail        []string
	CSRFURL     string
	CSRFPat     string
	CSRFKey     string
	Headers     []string
	Strategy    string
	Auto        bool
	Retry       int
	Verbose     bool
	Method      string
	ContentType string
	RawFile     string
	SSL         bool
	Resume      string
	Concurrency int
	DelayMs     int
	JitterMs    int
	NoStopUser  bool
	StopAll     bool
	Max         int
	Timeout     int
	Insecure    bool
	Follow      bool
	Proxy       string
	Agent       string
	Output      string
	JSON        bool
	NoColor     bool
	Quiet       bool
	Version     bool
	Base        string
	Words       []string
	Mask        string
	Rules       string
	RuleFile    string
	Keyboard    bool
	Combine     string
	Sep         string
	Depth       int
	MaxPages    int
	Digits      bool
	Lower       bool
	Min         int
	Max2        int
	Years       string
	Limit       int
	PName       string
	PSurname    string
	PNick       string
	PPartner    string
	PChild      string
	PPet        string
	PCompany    string
	PBirth      string
	PPartnerB   string
}

func Parse(args []string) *Config {
	config := &Config{
		Strategy:    "brute",
		Concurrency: 10,
		Timeout:     10,
		Agent:       "cram",
		Rules:       "case,leet,years,digits",
		Years:       "2015-2030",
		Limit:       5000000,
	}
	valueFlags := map[string]bool{
		"u": true, "p": true, "U": true, "P": true, "C": true, "data": true, "m": true,
		"f": true, "csrf-url": true, "csrf-regex": true, "csrf-field": true, "H": true,
		"strategy": true, "c": true, "d": true, "jitter": true, "max": true, "t": true,
		"proxy": true, "a": true, "o": true, "base": true, "w": true, "mask": true,
		"rules": true, "min": true, "maxlen": true, "years": true, "limit": true,
		"retry": true, "X": true, "content-type": true, "r": true, "resume": true,
		"rulefile": true, "combine": true, "sep": true, "depth": true, "max-pages": true,
		"name": true, "surname": true, "nick": true, "partner": true, "child": true,
		"pet": true, "company": true, "birth": true, "pbirth": true,
	}
	var positional []string
	index := 0
	for index < len(args) {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			name := strings.TrimLeft(token, "-")
			inline := ""
			hasInline := false
			if pos := strings.Index(name, "="); pos >= 0 {
				inline = name[pos+1:]
				name = name[:pos]
				hasInline = true
			}
			value := ""
			if valueFlags[name] {
				if hasInline {
					value = inline
				} else if index+1 < len(args) {
					index++
					value = args[index]
				}
			}
			apply(config, name, value)
		} else {
			positional = append(positional, token)
		}
		index++
	}

	if len(positional) > 0 {
		config.Mode = positional[0]
	}
	if len(positional) > 1 {
		config.URL = positional[1]
	}
	return config
}

func apply(config *Config, name, value string) {
	switch name {
	case "u":
		config.User = value
	case "p":
		config.Pass = value
	case "U":
		config.Users = value
	case "P":
		config.Passes = value
	case "C":
		config.Combo = value
	case "data":
		config.Data = value
	case "m":
		config.Success = append(config.Success, value)
	case "f":
		config.Fail = append(config.Fail, value)
	case "csrf-url":
		config.CSRFURL = value
	case "csrf-regex":
		config.CSRFPat = value
	case "csrf-field":
		config.CSRFKey = value
	case "H":
		config.Headers = append(config.Headers, value)
	case "strategy":
		config.Strategy = value
	case "auto":
		config.Auto = true
	case "retry":
		config.Retry = atoi(value, 0)
	case "v", "verbose":
		config.Verbose = true
	case "X":
		config.Method = value
	case "content-type":
		config.ContentType = value
	case "r":
		config.RawFile = value
	case "ssl":
		config.SSL = true
	case "resume":
		config.Resume = value
	case "c":
		config.Concurrency = atoi(value, config.Concurrency)
	case "d":
		config.DelayMs = atoi(value, 0)
	case "jitter":
		config.JitterMs = atoi(value, 0)
	case "no-stop":
		config.NoStopUser = true
	case "stop-all":
		config.StopAll = true
	case "max":
		config.Max = atoi(value, 0)
	case "t":
		config.Timeout = atoi(value, config.Timeout)
	case "k":
		config.Insecure = true
	case "follow":
		config.Follow = true
	case "proxy":
		config.Proxy = value
	case "a":
		config.Agent = value
	case "o":
		config.Output = value
	case "json":
		config.JSON = true
	case "nc":
		config.NoColor = true
	case "q":
		config.Quiet = true
	case "version", "V":
		config.Version = true
	case "base":
		config.Base = value
	case "w":
		config.Words = append(config.Words, value)
	case "mask":
		config.Mask = value
	case "rules":
		config.Rules = value
	case "rulefile":
		config.RuleFile = value
	case "keyboard":
		config.Keyboard = true
	case "combine":
		config.Combine = value
	case "sep":
		config.Sep = value
	case "depth":
		config.Depth = atoi(value, 0)
	case "max-pages":
		config.MaxPages = atoi(value, 0)
	case "digits":
		config.Digits = true
	case "lower":
		config.Lower = true
	case "name":
		config.PName = value
	case "surname":
		config.PSurname = value
	case "nick":
		config.PNick = value
	case "partner":
		config.PPartner = value
	case "child":
		config.PChild = value
	case "pet":
		config.PPet = value
	case "company":
		config.PCompany = value
	case "birth":
		config.PBirth = value
	case "pbirth":
		config.PPartnerB = value
	case "min":
		config.Min = atoi(value, 0)
	case "maxlen":
		config.Max2 = atoi(value, 0)
	case "years":
		config.Years = value
	case "limit":
		config.Limit = atoi(value, config.Limit)
	}
}

func atoi(value string, fallback int) int {
	if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
		return parsed
	}
	return fallback
}

type Raw struct {
	Method  string
	URL     string
	Body    string
	Headers map[string]string
}

func ParseRaw(path string, ssl bool) (*Raw, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	headerPart := text
	body := ""
	if split := strings.Index(text, "\n\n"); split >= 0 {
		headerPart = text[:split]
		body = strings.TrimLeft(text[split+2:], "\n")
	}
	lines := strings.Split(headerPart, "\n")
	if len(lines) == 0 {
		return nil, false
	}
	fields := strings.Fields(lines[0])
	if len(fields) < 2 {
		return nil, false
	}
	raw := &Raw{Method: strings.ToUpper(fields[0]), Headers: map[string]string{}, Body: strings.TrimRight(body, "\n")}
	path2 := fields[1]
	host := ""
	for _, line := range lines[1:] {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		lower := strings.ToLower(key)
		if lower == "host" {
			host = value
			continue
		}
		if lower == "content-length" {
			continue
		}
		raw.Headers[key] = value
	}
	scheme := "http"
	if ssl {
		scheme = "https"
	}
	if strings.HasPrefix(path2, "http://") || strings.HasPrefix(path2, "https://") {
		raw.URL = path2
	} else {
		raw.URL = scheme + "://" + host + path2
	}
	return raw, true
}

func ReadLines(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	return scanLines(file)
}

func ReadStdin() []string {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	return scanLines(os.Stdin)
}

func scanLines(file *os.File) []string {
	var out []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}
