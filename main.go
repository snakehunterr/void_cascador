package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"void_cascador/gui"
)

func main() {
	home, _ := os.UserHomeDir()
	path := flag.String("log", filepath.Join(home, warzagUsers, filepath.Base(home), logSuffix), "Path to EE.log")
	corner := flag.String("corner", string(gui.TopCenter), "Overlay position (top-left, top-center or top-right)")
	console := flag.Bool("console", false, "Console output only, without the overlay")
	preview := flag.Bool("preview", false, "Preview the overlay without reading the log")
	display := flag.Int("display", 1, "Display number (1 is the primary display)")
	debug := flag.Bool("overlay-debug", false, "Print window levels and positions for the overlay and the active app")
	flag.Parse()

	if *display < 1 || !gui.Corner(*corner).Valid() || (*preview && *console) {
		flag.Usage()
		os.Exit(2)
	}
	rooms, err := catalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	tr := &tracker{rooms: rooms, out: os.Stdout}
	if *preview {
		fmt.Println("Overlay preview. Press Ctrl+C to quit.")
	} else {
		fmt.Println("Watching for Void Cascade runs. Press Ctrl+C to quit.")
	}
	if *console {
		watch(ctx, *path, tr)
		return
	}
	gui.Run(gui.Corner(*corner), *display, *debug, func(publish func(gui.Layout)) {
		tr.publish = publish
		defer tr.hide("shutting down")
		if *preview {
			tr.keys = map[string]string{"2": "402", "6": "226", "8": "274"}
			tr.show("preview mode")
			<-ctx.Done()
			return
		}
		watch(ctx, *path, tr)
	})
}
