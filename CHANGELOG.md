# Changelog

## 0.2.0

- Added `--auto`: calibrate a failure baseline from a bogus login, then flag
  any response that deviates in status, length, or redirect, so no match rule
  needs to be written by hand.
- Added the `http-digest` mode with full challenge-response handling, including
  qop=auth, MD5-sess, and opaque.
- Added `--retry` with backoff on 429 and 503 responses.
- Added `-v` to print each attempt with its status and response length.
- Added `-X` to override the HTTP method and `--content-type` to set the body
  content type for JSON or other login endpoints.

## 0.1.0

Initial release.

- Online credential testing over HTTP and HTTPS: http-post, http-get, http-basic.
- Brute, spray, and credential-stuffing strategies.
- Response matching by status, body, length, time, header, and location.
- CSRF token handling with per-session cookies.
- Rate control: concurrency, delay, jitter, stop-on-success, attempt cap.
- Wordlist generation from rules and masks.
- Human-readable and JSON output.
