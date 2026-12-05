//go:build darwin

package stream

import "os"

func openGameLog(path string) (*os.File, error) {
	return os.Open(path)
}
