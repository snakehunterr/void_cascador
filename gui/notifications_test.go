package gui

import (
	"slices"
	"testing"
)

func TestNotificationPreference(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)

	p := loadNotificationPreference()
	if p.enabled.Load() {
		t.Fatal("notifications enabled on first launch")
	}
	var received []string
	send := p.filter(func(title, body string) { received = append(received, title) })
	send("opening", "")
	p.toggle()
	send("rotation", "")
	reloaded := loadNotificationPreference()
	if !reloaded.enabled.Load() {
		t.Fatal("enabled preference lost after restart")
	}
	p.toggle()
	send("another opening", "")
	if loadNotificationPreference().enabled.Load() {
		t.Fatal("disabled preference lost after restart")
	}
	if !slices.Equal(received, []string{"rotation"}) {
		t.Fatalf("delivered notifications: %v", received)
	}
}

func TestMapPreference(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	p := loadMapPreference()
	if !p.enabled.Load() || p.toggle() || loadMapPreference().enabled.Load() {
		t.Fatal("expected saved map opt-out")
	}
	if !p.toggle() || !loadMapPreference().enabled.Load() || loadNotificationPreference().enabled.Load() {
		t.Fatal("map preference should be independent of notifications")
	}
}
