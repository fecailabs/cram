package attack

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"
)

func md5hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func parseChallenge(header string) map[string]string {
	fields := map[string]string{}
	header = strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(header), "digest") {
		return fields
	}
	header = strings.TrimSpace(header[len("digest"):])
	for _, part := range splitChallenge(header) {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.ToLower(key))
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"")
		fields[key] = value
	}
	return fields
}

func splitChallenge(header string) []string {
	var parts []string
	var current strings.Builder
	quoted := false
	for _, char := range header {
		switch char {
		case '"':
			quoted = !quoted
			current.WriteRune(char)
		case ',':
			if quoted {
				current.WriteRune(char)
			} else {
				parts = append(parts, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(char)
		}
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

func digestHeader(challenge, user, pass, method, uri string) string {
	fields := parseChallenge(challenge)
	realm := fields["realm"]
	nonce := fields["nonce"]
	opaque := fields["opaque"]
	qop := fields["qop"]
	algorithm := fields["algorithm"]

	ha1 := md5hex(user + ":" + realm + ":" + pass)
	cnonce := randomHex()
	nc := "00000001"
	if strings.EqualFold(algorithm, "MD5-sess") {
		ha1 = md5hex(ha1 + ":" + nonce + ":" + cnonce)
	}
	ha2 := md5hex(method + ":" + uri)

	var response string
	useQop := qop != "" && strings.Contains(qop, "auth")
	if useQop {
		response = md5hex(strings.Join([]string{ha1, nonce, nc, cnonce, "auth", ha2}, ":"))
	} else {
		response = md5hex(ha1 + ":" + nonce + ":" + ha2)
	}

	header := fmt.Sprintf(
		"Digest username=\"%s\", realm=\"%s\", nonce=\"%s\", uri=\"%s\", response=\"%s\"",
		user, realm, nonce, uri, response,
	)
	if useQop {
		header += fmt.Sprintf(", qop=auth, nc=%s, cnonce=\"%s\"", nc, cnonce)
	}
	if opaque != "" {
		header += fmt.Sprintf(", opaque=\"%s\"", opaque)
	}
	if algorithm != "" {
		header += fmt.Sprintf(", algorithm=%s", algorithm)
	}
	return header
}
