package httpx

import (
	"crypto/tls"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type Options struct {
	Timeout  time.Duration
	Insecure bool
	Proxy    string
	Agent    string
	Jar      bool
	Follow   bool
}

type Client struct {
	inner *http.Client
	agent string
}

type Response struct {
	Status   int
	Body     string
	Length   int
	Duration time.Duration
	Location string
	Headers  http.Header
}

func New(options Options) *Client {
	transport := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: options.Insecure},
		MaxIdleConnsPerHost: 64,
		DisableKeepAlives:   false,
	}
	if options.Proxy != "" {
		if parsed, err := url.Parse(options.Proxy); err == nil {
			transport.Proxy = http.ProxyURL(parsed)
		}
	}
	client := &http.Client{
		Timeout:   options.Timeout,
		Transport: transport,
	}
	if !options.Follow {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	if options.Jar {
		if jar, err := cookiejar.New(nil); err == nil {
			client.Jar = jar
		}
	}
	agent := options.Agent
	if agent == "" {
		agent = "cram"
	}
	return &Client{inner: client, agent: agent}
}

func (c *Client) Send(method, target, body string, headers map[string]string) (*Response, error) {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request, err := http.NewRequest(method, target, reader)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", c.agent)
	if body != "" && method == http.MethodPost {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	start := time.Now()
	response, err := c.inner.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	payload, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	elapsed := time.Since(start)
	return &Response{
		Status:   response.StatusCode,
		Body:     string(payload),
		Length:   len(payload),
		Duration: elapsed,
		Location: response.Header.Get("Location"),
		Headers:  response.Header,
	}, nil
}
