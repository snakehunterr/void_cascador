package app

import (
	"flag"
	"os"
	"sync"
	"time"

	"void_cascador/gui"
	"void_cascador/internal/geometry"
	"void_cascador/internal/logging"
	"void_cascador/internal/parsers/base64"
	"void_cascador/internal/platform"
)

func Run() {
	defaultPath, pathErr := platform.DefaultLogPath()
	path := flag.String("log", defaultPath, "Path to EE.log")
	corner := flag.String("corner", string(gui.TopCenter), "Overlay position (top-left, top-center or top-right)")
	console := flag.Bool("console", false, "Console output only, without the overlay")
	preview := flag.Bool("preview", false, "Preview the overlay without reading the log")
	display := flag.Int("display", 1, "Display number (1 is the primary display)")
	debug := flag.Bool("overlay-debug", false, "Print window levels and positions for the overlay and the active app")
	demo := flag.Bool("preview-animation", false, "Preview both cleanses and exit without reading the log")
	mapDemo := flag.Bool("preview-map", false, "Preview the route map without reading the log")
	trayDemo := flag.Bool("preview-tray-icon", false, "Preview tray notifications for a new Steel Path fissure and a faction change")
	platform.AttachParentConsole()
	flag.Parse()
	if *console {
		platform.EnsureConsoleOutput()
	}
	if *demo || *trayDemo || *mapDemo {
		*preview = true
	}

	if (*mapDemo && (*demo || *trayDemo)) || *display < 1 || !gui.Corner(*corner).Valid() || (*preview && *console) {
		flag.Usage()
		os.Exit(2)
	}
	if err := logging.OpenFile(*path); err != nil {
		logging.Warn.Printf(os.Stderr, "File logging disabled: %v", err)
	}
	defer logging.CloseFile()
	if !*preview && *path == "" {
		logging.Error.Printf(os.Stderr, "Cannot determine the game log path: %v; specify -log", pathErr)
		logging.CloseFile()
		os.Exit(1)
	}
	parser, err := base64.New()
	if err != nil {
		logging.Error.Printf(os.Stderr, "%v", err)
		logging.CloseFile()
		os.Exit(1)
	}
	ctx, stop := platform.ShutdownContext()
	var workers sync.WaitGroup
	defer func() { stop(); workers.Wait() }()
	tr := &tracker{parse: parser.Parse, out: os.Stdout}
	if *mapDemo {
		logging.Info.Printf(os.Stdout, "Route map preview. Press Ctrl+C to quit.")
	} else if *trayDemo {
		logging.Info.Printf(os.Stdout, "Tray preview: no fissures → Grineer → Corpus. Press Ctrl+C to quit.")
	} else if *preview {
		logging.Info.Printf(os.Stdout, "Overlay preview. Press Ctrl+C to quit.")
	} else {
		logging.Info.Printf(os.Stdout, "Watching for Void Cascade runs. Press Ctrl+C to quit.")
	}
	if *console {
		workers.Go(func() { watchFissures(ctx, nil, nil) })
		watch(ctx, *path, tr)
		return
	}
	gui.Run(gui.Corner(*corner), *display, *debug, stop, func(publish func(gui.View), tray func(gui.Tray), notify gui.Notify, showMap gui.ShowMap) {
		if *mapDemo {
			layout, err := parser.Parse("LHQkEAgVfCE0PmQiBiyc0AWcTcCIBBAAAQBCAA.lp")
			if err != nil {
				logging.Error.Printf(os.Stderr, "Map preview: %v", err)
				stop()
				return
			}
			showMap(geometry.Route(layout))
			<-ctx.Done()
			return
		}
		if *trayDemo {
			previewFissure(ctx, tray, notify)
			return
		}
		if !*preview {
			var background sync.WaitGroup
			background.Go(func() { watchFissures(ctx, tray, notify) })
			defer func() { stop(); background.Wait() }()
		}
		tr.publish = publish
		tr.showMap = showMap
		defer tr.hide("shutting down")
		if *preview {
			tr.cards = gui.Layout{
				{Name: "Shuttle Bay", Count: 5},
				{Name: "Park", Count: 4},
				{Name: "Cargo Bay", Count: 3},
			}
			tr.show("preview mode")
			if *demo {
				select {
				case <-ctx.Done():
					return
				case <-time.After(2 * time.Second):
				}
				tr.recordCleanse("2.000 " + cleanse + "0, 0, 0)")
				select {
				case <-ctx.Done():
					return
				case <-time.After(6 * time.Second):
				}
				tr.recordCleanse("8.000 " + cleanse + "1, 0, 0)")
				return
			}
			<-ctx.Done()
			return
		}
		watch(ctx, *path, tr)
	})
}
