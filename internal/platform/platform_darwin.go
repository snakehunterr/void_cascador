//go:build darwin

package platform

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

const (
	warzagUsers = "Library/Application Support/Warzag/Prefixes/warframe-arm64/drive_c/users"
	logSuffix   = "AppData/Local/Warframe/EE.log"
)

func DefaultLogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, warzagUsers, filepath.Base(home), logSuffix), nil
}

func ShutdownContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func AttachParentConsole() {}

func EnsureConsoleOutput() {}
