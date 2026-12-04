package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func OpenFile(input string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "Library", "Logs", "void_cascador")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "void_cascador.log")
	abs, err := filepath.Abs(input)
	if err != nil {
		return err
	}
	if abs == path {
		return fmt.Errorf("input and output logs must be different")
	}
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		return fmt.Errorf("file logging is already enabled")
	}
	return openCurrent(path, abs)
}

const rotationPeriod = 72 * time.Hour

var deadline time.Time
var inputLog string

func openCurrent(path, input string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		f.Close()
		return fmt.Errorf("unsafe log file: %s", path)
	}
	if source, err := os.Stat(input); err == nil && os.SameFile(source, info) {
		f.Close()
		return fmt.Errorf("input and output logs must be different")
	}
	birth := info.Sys().(*syscall.Stat_t).Birthtimespec
	deadline = time.Unix(birth.Sec, birth.Nsec).Add(rotationPeriod)
	inputLog = input
	file = f
	return nil
}

func rotate(now time.Time) error {
	if file == nil || now.Before(deadline) {
		return nil
	}
	path := file.Name()
	old := file
	if err := syscall.Flock(int(old.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer func() {
		syscall.Flock(int(old.Fd()), syscall.LOCK_UN)
		if file != old {
			old.Close()
		}
	}()
	info, err := old.Stat()
	if err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && os.SameFile(info, current) {
		archive, err := os.CreateTemp(filepath.Dir(path), "void_cascador_"+now.Format("2006-01-02_15-04-05")+"_*.log")
		if err != nil {
			return err
		}
		if err := archive.Close(); err != nil {
			os.Remove(archive.Name())
			return err
		}
		if err := os.Rename(path, archive.Name()); err != nil {
			os.Remove(archive.Name())
			return err
		}
	}
	return openCurrent(path, inputLog)
}
