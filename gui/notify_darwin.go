package gui

import (
	"context"
	"os"
	"os/exec"
	"time"

	"void_cascador/internal/logging"
)

func notify(title, body string) {
	const script = `on run argv
		display notification (item 2 of argv) with title (item 1 of argv) sound name "Glass"
	end run`
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, title, body).CombinedOutput(); err != nil {
		logging.Warn.Printf(os.Stderr, "Cannot display notification: %v %s", err, output)
	}
}
