package gui

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"

	"void_cascador/internal/logging"
)

type preference struct {
	defaultOn bool
	path      string
	enabled   atomic.Bool
}

func loadNotificationPreference() *preference {
	return loadPreference("fissure-notifications.enabled", false)
}

func loadMapPreference() *preference {
	return loadPreference("route-map.disabled", true)
}

func loadPreference(name string, defaultOn bool) *preference {
	p := &preference{defaultOn: defaultOn}
	p.enabled.Store(defaultOn)
	dir, err := os.UserConfigDir()
	if err == nil {
		p.path = filepath.Join(dir, "void_cascador", name)
		var info os.FileInfo
		info, err = os.Stat(p.path)
		if err == nil && info.Mode().IsRegular() {
			p.enabled.Store(!defaultOn)
		}
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		logging.Warn.Printf(os.Stderr, "Cannot read preference: %v", err)
	}
	return p
}

func (p *preference) toggle() bool {
	on := !p.enabled.Load()
	p.enabled.Store(on)
	var err error
	if p.path == "" {
		return on
	}
	if on != p.defaultOn {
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
		logging.Warn.Printf(os.Stderr, "Cannot save preference: %v", err)
	}
	return on
}

func (p *preference) filter(send Notify) Notify {
	return func(title, body string) {
		if p.enabled.Load() {
			send(title, body)
		}
	}
}
