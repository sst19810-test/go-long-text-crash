# go-long-text-crash

Scan target for the Go analyzer's regex stack overflow.

Soufflé's `match()` is libstdc++ `std::regex_match`, which recurses once per input character on
`.*`, `+` and `*`. On long text it overflows the stack and the analyzer dies with SIGSEGV (exit 139),
so the whole Go scan returns no findings. The fix in `moole-sast-rules` bounds every `match()` to
`MATCH_MAX_LEN` (4000) characters.

Each file feeds the Go rules a 200,000-character value (libstdc++ already crashes at 50,000):

| File | Value | Checks it reaches |
|---|---|---|
| `long_regex.go` | regex literal | `go/regex/missing-regexp-anchor`, `go/incomplete-hostname-regexp` |
| `long_key.go` | private-key-shaped constant | `go/hardcoded-credentials`, `go/hardcoded-credentials-in-use` |
| `long_string.go` | string constant and format string passed to calls | flag, cookie-name and sensitive-name checks, `go/log-injection` |
| `long_command.go` | command string | `go/command-injection` |
| `long_ident.go` | identifier | sensitive-name, flag-name and cookie-name checks |
| `controls.go` | short unanchored URL regex | `go/regex/missing-regexp-anchor` |

## Expected result

| Go analyzer | Result |
|---|---|
| without the `MATCH_MAX_LEN` guard | crashes with exit 139 on Linux; no Go findings |
| with the guard | completes; exactly one finding: `go/regex/missing-regexp-anchor` at `controls.go:8` |

The crash needs the Linux analyzer (libstdc++). On macOS the regex engine is libc++ and the
unguarded bundle does not crash; it reports the long values instead (`long_regex.go:8` twice,
`long_key.go:7` and `:10`), which shows they reach `match()`.

## Run it locally against a rules bundle

```sh
cd moole-sast-rules/go-dl-rules-bundle
GO_FACTS_EXTRACTOR=<path>/go-facts-extractor OUT=/tmp/ltc test/run.sh <path>/go-long-text-crash
cut -f1,6,7 /tmp/ltc/results/finding_detail_raw.csv
```
