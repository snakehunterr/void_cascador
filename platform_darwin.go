//go:build darwin

package main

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

func defaultLogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, warzagUsers, filepath.Base(home), logSuffix), nil
}

func shutdownContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
