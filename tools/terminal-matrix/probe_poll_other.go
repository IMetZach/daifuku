//go:build !unix

package main

import "time"

// readBudget is a stub. The live matrix runs against Unix ptys. Windows
// and other targets only need this package to build under go build ./...
func readBudget(int, time.Duration) []byte {
	return nil
}
