package platform

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

func DefaultLogPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Warframe", "EE.log"), nil
}

func ShutdownContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}

var consoleAPI = syscall.NewLazyDLL("kernel32.dll")

func AttachParentConsole() {
	if ok, _, _ := consoleAPI.NewProc("AttachConsole").Call(0xffffffff); ok != 0 {
		connectConsoleOutput()
	}
}

func EnsureConsoleOutput() {
	if _, err := syscall.GetFileType(syscall.Handle(os.Stdout.Fd())); err == nil {
		return
	}
	if ok, _, _ := consoleAPI.NewProc("AllocConsole").Call(); ok != 0 {
		connectConsoleOutput()
	}
}

func connectConsoleOutput() {
	for _, stream := range []**os.File{&os.Stdout, &os.Stderr} {
		if _, err := syscall.GetFileType(syscall.Handle((*stream).Fd())); err == nil {
			continue
		}
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			*stream = f
		}
	}
}
