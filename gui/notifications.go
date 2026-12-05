package gui

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"

	"void_cascador/internal/logging"
)

type notificationPreference struct {
	path    string
	enabled atomic.Bool
}

func loadNotificationPreference() *notificationPreference {
	p := &notificationPreference{}
	dir, err := os.UserConfigDir()
	if err == nil {
		p.path = filepath.Join(dir, "void_cascador", "fissure-notifications.enabled")
		var info os.FileInfo
		info, err = os.Stat(p.path)
		p.enabled.Store(err == nil && info.Mode().IsRegular())
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		logging.Warn.Printf(os.Stderr, "Cannot read notification preference: %v", err)
	}
	return p
}

func (p *notificationPreference) toggle() bool {
	on := !p.enabled.Load()
	p.enabled.Store(on)
	var err error
	if p.path == "" {
		return on
	}
	if on {
		if err = os.MkdirAll(filepath.Dir(p.path), 0700); err == nil {
			var file *os.File
			file, err = os.OpenFile(p.path, os.O_CREATE|os.O_WRONLY, 0600)
			if err == nil {
				err = file.Close()
			}
		}
	} else {
		err = os.Remove(p.path)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		logging.Warn.Printf(os.Stderr, "Cannot save notification preference: %v", err)
	}
	return on
}

func (p *notificationPreference) filter(send Notify) Notify {
	return func(title, body string) {
		if p.enabled.Load() {
			send(title, body)
		}
	}
}
