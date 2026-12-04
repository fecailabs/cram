package crawl

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/fecailabs/cram/internal/httpx"
)

var (
	scriptStyle = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	tagPattern  = regexp.MustCompile(`(?s)<[^>]*>`)
	hrefPattern = regexp.MustCompile(`(?i)href\s*=\s*["']([^"'#]+)["']`)
)

type Options struct {
	Depth         int
	MaxPages      int
	MinLen        int
	IncludeDigits bool
	Lowercase     bool
}

func Crawl(client *httpx.Client, start string, options Options) []string {
	base, err := url.Parse(start)
	if err != nil {
		return nil
	}
	if options.MinLen <= 0 {
		options.MinLen = 3
	}
	if options.MaxPages <= 0 {
		options.MaxPages = 50
	}

	type item struct {
		link  string
		depth int
	}
	queue := []item{{start, 0}}
	visited := map[string]bool{start: true}
	wordSeen := map[string]bool{}
	var words []string
	pages := 0

	for len(queue) > 0 && pages < options.MaxPages {
		current := queue[0]
		queue = queue[1:]
		response, err := client.Send("GET", current.link, "", nil)
		if err != nil {
			continue
		}
		pages++

		for _, word := range extractWords(response.Body, options) {
			if !wordSeen[word] {
				wordSeen[word] = true
				words = append(words, word)
			}
		}

		if current.depth >= options.Depth {
			continue
		}
		for _, link := range extractLinks(base, response.Body) {
			if !visited[link] {
				visited[link] = true
				queue = append(queue, item{link, current.depth + 1})
			}
		}
	}
	return words
}

func extractWords(body string, options Options) []string {
	cleaned := scriptStyle.ReplaceAllString(body, " ")
	cleaned = tagPattern.ReplaceAllString(cleaned, " ")
	var words []string
	var token strings.Builder
	flush := func() {
		if token.Len() == 0 {
			return
		}
		word := token.String()
		token.Reset()
		if len([]rune(word)) < options.MinLen {
			return
		}
		if options.Lowercase {
			word = strings.ToLower(word)
		}
		words = append(words, word)
	}
	for _, char := range cleaned {
		letter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
		digit := char >= '0' && char <= '9'
		if letter || (options.IncludeDigits && digit) {
			token.WriteRune(char)
		} else {
			flush()
		}
	}
	flush()
	return words
}

func extractLinks(base *url.URL, body string) []string {
	var links []string
	for _, match := range hrefPattern.FindAllStringSubmatch(body, -1) {
		reference, err := url.Parse(strings.TrimSpace(match[1]))
		if err != nil {
			continue
		}
		resolved := base.ResolveReference(reference)
		if resolved.Scheme != "http" && resolved.Scheme != "https" {
			continue
		}
		if resolved.Host != base.Host {
			continue
		}
		resolved.Fragment = ""
		links = append(links, resolved.String())
	}
	return links
}
