# Changelog

## 0.7.0

- Added the `profile` mode: generate targeted candidates from a person's details
  (`--name`, `--surname`, `--nick`, `--partner`, `--child`, `--pet`,
  `--company`, `--birth`, `--pbirth`, and extra `-w` words), combining names,
  dates, numbers, symbols, case, leet, and pairings.

## 0.6.0

- Added `gen --keyboard`: keyboard-walk candidates from row, column, and
  diagonal runs, with reversed, upper-case, and shifted variants.
- Added `gen --combine <file>`: combine each base word with each word of a
  second list, with optional separators (`--sep`).
- Added the `crawl` mode: fetch a site and build a wordlist from its text,
  following same-host links to `--depth`, skipping script and style content,
  with `--min`, `--max-pages`, `--digits`, and `--lower`.

## 0.5.0

- Added `--rulefile`: transform base words with a hashcat-style rule engine
  (case, toggle, reverse, duplicate, rotate, append/prepend, insert, overwrite,
  substitute, purge, duplication, and length or content rejection), so a small
  base plus a rule set expands into millions of realistic candidates.

## 0.4.0

- `gen` now streams candidates with constant memory via an odometer over the
  mask positions, so a mask can emit tens of millions of lines without holding
  them in memory. `--limit 0` means no limit.
- Fixed `gen` blocking on standard input when a `--mask` or base words were
  already supplied.

## 0.3.0

- Added `-r` to drive a raw HTTP request read from a file, with `^USER^`,
  `^PASS^`, and `^CSRF^` markers anywhere in the path, headers, or body; `--ssl`
  selects HTTPS for the parsed request.
- Added `--resume`: progress is checkpointed to a file by a contiguous
  watermark, so an interrupted run continues where it stopped and already-found
  credentials are restored.
- Marker substitution now applies to the URL and header values, not only the
  request body.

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
