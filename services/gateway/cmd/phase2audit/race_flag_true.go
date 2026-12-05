//go:build race

// NOVARIS: Detects `go test -race` ThreadSanitizer instrumentation inside phase2audit.
package main

const raceDetectorActive = true
