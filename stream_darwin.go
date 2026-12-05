//go:build darwin

package main

import "os"

func openGameLog(path string) (*os.File, error) {
	return os.Open(path)
}
