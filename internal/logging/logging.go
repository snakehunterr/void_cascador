package logging

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex
var file *os.File

func CloseFile() {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		if err := file.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "[WARN] [%s] Closing application log: %v\n", time.Now().Format(timestamp), err)
		}
		file = nil
	}
}

type Level string

const (
	Info      Level = "INFO"
	Warn      Level = "WARN"
	Error     Level = "ERROR"
	Debug     Level = "DEBUG"
	timestamp       = "2006-01-02_15:04:05"
)

func (level Level) Printf(w io.Writer, format string, args ...any) {
	if w == io.Discard {
		return
	}

	message := strings.TrimRight(fmt.Sprintf(format, args...), "\r\n")
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	stamp := now.Format(timestamp)
	if err := rotate(now); err != nil {
		deadline = now.Add(time.Minute)
		fmt.Fprintf(os.Stderr, "[WARN] [%s] Log rotation failed: %v\n", stamp, err)
	}
	for line := range strings.SplitSeq(message, "\n") {
		entry := fmt.Sprintf("[%s] [%s] %s\n", level, stamp, strings.TrimSuffix(line, "\r"))
		io.WriteString(w, entry)
		if file != nil {
			if _, err := file.WriteString(entry); err != nil {
				file.Close()
				file = nil
				fmt.Fprintf(os.Stderr, "[WARN] [%s] File logging disabled: %v\n", stamp, err)
			}
		}
	}
}
