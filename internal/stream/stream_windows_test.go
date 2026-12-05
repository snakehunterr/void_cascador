package stream

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestSharedGameLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	name, _ := syscall.UTF16PtrFromString(path)
	h, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	writer := os.NewFile(uintptr(h), path)
	defer writer.Close()
	reader, err := openGameLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if _, err := writer.WriteString("first\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.WriteString("must fail"); err == nil {
		t.Fatal("reader has write access")
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteString("second\n"); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 13)
	if _, err := reader.ReadAt(b, 0); err != nil {
		t.Fatal(err)
	}
	if string(b) != "first\nsecond\n" {
		t.Fatal(string(b))
	}
}
