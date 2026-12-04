package logging

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestPrefix(t *testing.T) {
	for _, level := range []Level{Info, Warn, Error, Debug} {
		var out bytes.Buffer
		level.Printf(&out, "[%s] first\r\nsecond\n", "195.182")
		lines := strings.Split(out.String(), "\n")
		if len(lines) != 3 || lines[2] != "" {
			t.Fatal(out.String())
		}
		for i, msg := range []string{"[195.182] first", "second"} {
			rest, ok := strings.CutPrefix(lines[i], fmt.Sprintf("[%s] [", level))
			stamp, body, found := strings.Cut(rest, "] ")
			_, err := time.Parse("2006-01-02_15:04:05", stamp)
			if !ok || !found || err != nil || body != msg {
				t.Fatal(lines[i])
			}
		}
	}
}
