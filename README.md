# cram

An online credential-testing tool and wordlist generator. cram drives HTTP and
HTTPS login endpoints to test credentials, and generates candidate wordlists
from rules or masks. It is a single static binary that depends only on the Go
standard library.

## Attack modes

- `http-post` — form login; the request body is a template with `^USER^` and
  `^PASS^` markers.
- `http-get` — credentials carried in the query string.
- `http-basic` — HTTP Basic authentication.
- `http-digest` — HTTP Digest authentication (challenge-response, qop=auth).

Success or failure is decided by match rules against the response: status code,
body content, response length, elapsed time, headers, or redirect location.
With `--auto`, cram instead sends one bogus login to learn the failure
response, then flags any attempt whose status, length, or redirect deviates
from it, so no match rule has to be written by hand.

### Strategies

- `brute` — every user against every password (default).
- `spray` — one password across all users at a time, with delay, to respect
  lockout policy.
- `stuff` — credential stuffing from a `user:pass` combo list.

### CSRF

For endpoints protected by a per-session token, cram fetches a page first,
extracts the token with a regular expression, carries the session cookie, and
submits the token with the credentials.

## Wordlist generation

`cram gen` builds candidate lists with no bundled data:

- rule-based mutation of base words: case variants, leet substitution, trailing
  years, digits, symbols, and reversal;
- mask expansion (`?l` lower, `?u` upper, `?d` digit, `?s` symbol, `?a` all,
  plus literals), with length bounds;
- a hashcat-style rule engine (`--rulefile`) that transforms base words by case,
  toggle, reverse, duplicate, rotate, append, prepend, insert, overwrite,
  substitute, purge, and length or content rejection;
- keyboard walks (`--keyboard`) from row, column, and diagonal runs;
- a combinator (`--combine`) that joins each base word with each word of a
  second list, with optional separators.

The `crawl` mode builds a wordlist from a live site, following same-host links
to a given depth and skipping script and style content. The `profile` mode
builds targeted candidates from a person's details (name, partner, pet, company,
birth dates, and so on), the way CUPP does.

Generation streams with constant memory, so a mask can emit tens of millions of
candidates to a file or a pipe; `--limit 0` removes the cap (the default is five
million). No wordlist ships with cram — it builds its own from your input.

## Usage

```
cram http-post https://host/login -U users.txt -P pass.txt \
  --data "user=^USER^&pass=^PASS^" -m status:302

cram http-basic https://host/area -u admin -P pass.txt -m status:200

cram http-post https://host/login -C combos.txt \
  --data "u=^USER^&p=^PASS^" -f body:invalid

cram http-post https://host/login -u bob -p letmein \
  --data "user=^USER^&pass=^PASS^" \
  --csrf-url https://host/login --csrf-regex 'name="token" value="([^"]+)"' \
  --csrf-field token -m status:302

cram -r request.txt -U users.txt -P pass.txt --auto --resume run.state

cram gen -w admin --rules case,leet,years,digits
cram gen --mask "?l?l?l?d?d" --min 5
cram gen --base words.txt --rulefile rules/common.rule
```

A raw request file looks like a captured HTTP request, with markers inserted:

```
POST /login HTTP/1.1
Host: target.example
Content-Type: application/x-www-form-urlencoded

user=^USER^&pass=^PASS^
```

### Match rules

`-m` adds a success condition (all must hold); `-f` adds a failure condition
(any one vetoes). Examples: `status:302`, `status:200-399`, `body:Welcome`,
`!body:invalid`, `len:>1000`, `time:>5`, `header:Location`, `loc:/home`.

### Flags

| Flag | Meaning |
| --- | --- |
| `-u` / `-U` | single user / user list file |
| `-p` / `-P` | single password / password list file |
| `-C` | `user:pass` combo list (sets the stuff strategy) |
| `--data` | request template with `^USER^`, `^PASS^`, `^CSRF^` |
| `-m` / `-f` | success / failure match rule (repeatable) |
| `--auto` | learn a failure baseline and flag deviations instead of rules |
| `-X` / `--content-type` | override HTTP method / set body content type |
| `--retry` | retries with backoff on 429 and 503 |
| `-v` | print each attempt with status and length |
| `-r` / `--ssl` | drive a raw HTTP request from a file / use HTTPS for it |
| `--resume` | checkpoint progress to a file and continue an interrupted run |
| `--csrf-url` / `--csrf-regex` / `--csrf-field` | token source, pattern, field name |
| `-H` | extra header `Name: value` (repeatable) |
| `--strategy` | brute, spray, or stuff |
| `-c` | concurrent workers (default 10) |
| `-d` / `--jitter` | per-request delay / added jitter, milliseconds |
| `--no-stop` | keep testing a user after a hit |
| `--stop-all` | stop after the first hit |
| `--max` | cap the number of attempts |
| `-t` / `-k` / `--proxy` / `-a` | timeout, insecure TLS, proxy, User-Agent |
| `--follow` | follow redirects |
| `-o` / `--json` / `-nc` / `-q` | output file, JSON, no colour, quiet |

Generation flags: `-w` (base word, repeatable), `--base` (base word file),
`--mask`, `--rules`, `--min`, `--maxlen`, `--years`, `--limit`.

## Build

```
go build -o cram .
```

## Authorised use only

cram is for testing systems you own or are explicitly authorised to assess.

## License

MIT.
