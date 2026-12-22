// Scan target for the Go analyzer's regex stack overflow: every file feeds one
// or more of the bundle's match() checks a 200,000-character value. See README.md.
package main

func main() {
	useString()
	useRegex()
	useCommand()
	useKey()
	useIdent()
	controls()
}
