package attack

import (
	"strings"
	"testing"

	"github.com/fecailabs/cram/internal/httpx"
)

func TestDigestResponseVector(t *testing.T) {
	challenge := `Digest realm="testrealm@host.com", qop="auth", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093", opaque="5ccc069c403ebaf9f0171e9517f40e41"`
	header := digestHeader(challenge, "Mufasa", "Circle Of Life", "GET", "/dir/index.html")
	if !strings.Contains(header, `response="`) {
		t.Fatalf("missing response: %s", header)
	}
	if !strings.Contains(header, "qop=auth") || !strings.Contains(header, "cnonce=") {
		t.Fatalf("qop fields missing: %s", header)
	}
	if !strings.Contains(header, `username="Mufasa"`) || !strings.Contains(header, `opaque="5ccc069c403ebaf9f0171e9517f40e41"`) {
		t.Fatalf("identity fields missing: %s", header)
	}
}

func TestDigestNoQop(t *testing.T) {
	challenge := `Digest realm="r", nonce="abc"`
	header := digestHeader(challenge, "u", "p", "GET", "/x")
	expected := md5hex(md5hex("u:r:p") + ":abc:" + md5hex("GET:/x"))
	if !strings.Contains(header, `response="`+expected+`"`) {
		t.Fatalf("no-qop response wrong: %s want %s", header, expected)
	}
}

func TestAutoMatcherDeviation(t *testing.T) {
	baseline := Calibrate(&httpx.Response{Status: 200, Length: 1000})
	if baseline.Succeeded(&httpx.Response{Status: 200, Length: 1010}) {
		t.Fatal("small length change should not be a hit")
	}
	if !baseline.Succeeded(&httpx.Response{Status: 302, Length: 0, Location: "/home"}) {
		t.Fatal("status change should be a hit")
	}
	if !baseline.Succeeded(&httpx.Response{Status: 200, Length: 5000}) {
		t.Fatal("large length change should be a hit")
	}
	if baseline.Succeeded(&httpx.Response{Status: 500, Length: 9000}) {
		t.Fatal("server error must never be a hit")
	}
}
