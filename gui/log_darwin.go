package gui

import "C"

import (
	"os"

	"void_cascador/internal/logging"
)

//export overlayLog
func overlayLog(warn C.int, message *C.char) {
	level := logging.Debug
	if warn != 0 {
		level = logging.Warn
	}
	level.Printf(os.Stderr, "%s", C.GoString(message))
}

var quitAction func()
var exitRequested bool

//export menuQuit
func menuQuit() {
	if exitRequested || quitAction == nil {
		return
	}
	exitRequested = true
	logging.Info.Printf(os.Stdout, "Exit requested from the menu bar.")
	quitAction()
}

var menuNotifications *preference

//export menuNotificationState
func menuNotificationState(toggle C.int) C.int {
	if toggle != 0 {
		menuNotifications.toggle()
	}
	if menuNotifications.enabled.Load() {
		return 1
	}
	return 0
}

var menuMap *preference

//export menuMapState
func menuMapState(toggle C.int) C.int {
	if toggle != 0 {
		menuMap.toggle()
	}
	if menuMap.enabled.Load() {
		return 1
	}
	return 0
}
