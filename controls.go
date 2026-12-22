package main

import "regexp"

// Short control: must still be reported (go/regex/missing-regexp-anchor) once the
// long values are skipped, so a scan that "passes" by analysing nothing shows up.
func controls() {
	regexp.MustCompile(`https?://example\.com/x`)
}
