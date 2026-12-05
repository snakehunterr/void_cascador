package logging

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAppendLog(t *testing.T) {
	home := t.TempDir()
	t.Setenv("LocalAppData", home)
	path := filepath.Join(home, "void_cascador", "logs", "void_cascador.log")
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		if err := OpenFile("EE.log"); err != nil {
			t.Fatal(err)
		}
		Info.Printf(io.Discard, "history")
		Debug.Printf(&out, "run %d", i)
		CloseFile()
	}
	b, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(b, out.Bytes()) {
		t.Fatalf("%s %v", b, err)
	}
	if err := OpenFile(path); err == nil {
		CloseFile()
		t.Fatal("accepted input log")
	}
}

func TestRotation(t *testing.T) {
	t.Setenv("LocalAppData", t.TempDir())
	if err := OpenFile("EE.log"); err != nil {
		t.Fatal(err)
	}
	defer CloseFile()
	var before, after bytes.Buffer
	Info.Printf(&before, "before")
	path, due := file.Name(), deadline
	CloseFile()
	if err := OpenFile("EE.log"); err != nil {
		t.Fatal(err)
	}
	if !deadline.Equal(due) {
		t.Fatal("restart changed rotation deadline")
	}
	original := file
	if err := rotate(due.Add(-1)); err != nil || file != original {
		t.Fatal("early rotation", err)
	}
	if err := rotate(due); err != nil || file == original {
		t.Fatal("rotation failed", err)
	}
	Info.Printf(&after, "after")
	archives, err := filepath.Glob(filepath.Join(filepath.Dir(path), "void_cascador_*.log"))
	if err != nil || len(archives) != 1 {
		t.Fatal(archives, err)
	}
	for name, want := range map[string]string{archives[0]: before.String(), path: after.String()} {
		b, err := os.ReadFile(name)
		if err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", name, b, err)
		}
	}
}
