package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseRaw(t *testing.T) {
	raw := "POST /login HTTP/1.1\r\nHost: target.test\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: a=b\r\nContent-Length: 99\r\n\r\nuser=^USER^&pass=^PASS^"
	path := filepath.Join(t.TempDir(), "req.txt")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}

	parsed, ok := ParseRaw(path, true)
	if !ok {
		t.Fatal("parse failed")
	}
	if parsed.Method != "POST" {
		t.Fatalf("method: %s", parsed.Method)
	}
	if parsed.URL != "https://target.test/login" {
		t.Fatalf("url: %s", parsed.URL)
	}
	if parsed.Body != "user=^USER^&pass=^PASS^" {
		t.Fatalf("body: %q", parsed.Body)
	}
	if parsed.Headers["Content-Type"] != "application/x-www-form-urlencoded" {
		t.Fatalf("content-type lost: %v", parsed.Headers)
	}
	if parsed.Headers["Cookie"] != "a=b" {
		t.Fatalf("cookie lost: %v", parsed.Headers)
	}
	if _, present := parsed.Headers["Host"]; present {
		t.Fatal("host should be stripped from headers")
	}
	if _, present := parsed.Headers["Content-Length"]; present {
		t.Fatal("content-length should be stripped")
	}
}
