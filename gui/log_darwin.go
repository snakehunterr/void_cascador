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
