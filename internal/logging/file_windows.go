package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func OpenFile(input string) error {
	home, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, "void_cascador", "logs")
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
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	handle, err := syscall.CreateFile(name, syscall.FILE_APPEND_DATA|0x80|0x100,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_ALWAYS,
		syscall.FILE_ATTRIBUTE_NORMAL|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(handle), path)
	var metadata syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &metadata); err != nil {
		f.Close()
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	if !info.Mode().IsRegular() || metadata.NumberOfLinks != 1 || metadata.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		f.Close()
		return fmt.Errorf("unsafe log file: %s", path)
	}
	if source, err := os.Stat(input); err == nil && os.SameFile(source, info) {
		f.Close()
		return fmt.Errorf("input and output logs must be different")
	}
	deadline = time.Unix(0, metadata.CreationTime.Nanoseconds()).Add(rotationPeriod)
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
	defer func() {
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
	if err := openCurrent(path, inputLog); err != nil {
		return err
	}
	created := syscall.NsecToFiletime(now.UnixNano())
	if err := syscall.SetFileTime(syscall.Handle(file.Fd()), &created, nil, nil); err != nil {
		return err
	}
	deadline = now.Add(rotationPeriod)
	return nil
}
