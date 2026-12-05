//go:build !race

// NOVARIS: Production/non-instrumented build flag inside phase2audit.
package main

const raceDetectorActive = false
