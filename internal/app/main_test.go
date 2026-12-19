package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"void_cascador/gui"
	"void_cascador/internal/parsers/scope"
	"void_cascador/internal/stream"
)

func testTracker(t *testing.T) tracker {
	t.Helper()
	p, err := scope.New()
	if err != nil {
		t.Fatal(err)
	}
	return tracker{parser: p}
}

func TestRuns(t *testing.T) {
	var out bytes.Buffer
	tr := testTracker(t)
	tr.out = &out
	for _, end := range []string{completed, ended} {
		out.Reset()
		var frames []gui.View
		tr.publish = func(frame gui.View) { frames = append(frames, frame) }
		tr.line("1 " + cascade + "map.lp")
		for _, pair := range [][2]int{{8, 142}, {2, 402}, {6, 164}} {
			tr.line(fmt.Sprintf("HighLevelGraph setup %d implicit bridges for zone %d in 1s", pair[1], pair[0]))
		}
		for _, s := range []string{"CompleteHighLevelGrapInit", "CmdShowPauseMenu", "AbortMissionConfirm", "Ready to extract", "TopMenu.lua: Abort: host/no session"} {
			tr.line(s)
		}
		if tr.start == "" || strings.Count(out.String(), "5 → 3 → 3") != 1 {
			t.Fatal(out.String())
		}
		tr.line("2 " + end)
		tr.line("3 " + ended)
		want := gui.Layout{{Name: "Shuttle Bay", Count: 5}, {Name: "Amphitheatre", Count: 3}, {Name: "Living Quarters", Count: 3}}
		if len(frames) != 2 || frames[0].State != gui.RoomsShown || frames[0].Cards != want || frames[1].State != gui.Dismissing {
			t.Fatalf("overlay: %v", frames)
		}
		if tr.start != "" || strings.Count(out.String(), "Run ended") != 1 {
			t.Fatal(out.String())
		}
	}
}

func TestConcurrentAppendAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "EE.log")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	var s stream.Stream
	var out bytes.Buffer
	tr := testTracker(t)
	tr.out = &out
	buf := make([]byte, 128)
	poll := func() bool {
		n, r, e := s.Read(path, buf)
		if e != nil {
			t.Fatal(e)
		}
		s.Feed(buf[:n], tr.line)
		return r
	}
	done := make(chan error, 1)
	go func() {
		for _, b := range []byte("1 " + cascade + "map.lp\r\n2 " + completed + "\n") {
			if _, e := f.Write([]byte{b}); e != nil {
				f.Close()
				done <- e
				return
			}
		}
		done <- f.Close()
	}()
loop:
	for {
		poll()
		select {
		case e := <-done:
			if e != nil {
				t.Fatal(e)
			}
			break loop
		default:
		}
	}
	poll()
	poll()
	if strings.Count(out.String(), "Run ended") != 1 {
		t.Fatal(out.String())
	}
	if e := os.WriteFile(path, bytes.Repeat([]byte("x"), 300), 0600); e != nil {
		t.Fatal(e)
	}
	if !poll() {
		t.Fatal("missed rewrite")
	}
	if e := os.Rename(path, path+".old"); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(path, nil, 0600); e != nil {
		t.Fatal(e)
	}
	if !poll() || !s.AtEnd() {
		t.Fatal("missed replacement")
	}
}

func TestHideAfterDistinctCleanses(t *testing.T) {
	var out bytes.Buffer
	var frames []gui.View
	publish := func(f gui.View) { frames = append(frames, f) }
	tr := testTracker(t)
	tr.out, tr.publish = &out, publish
	first := "195.182 Script [Info]: ZarimanSurvivalWraithSpawner.lua: Cleansed aura set for pillar at Vector(-94.25, -3, -32)"
	second := "267.702 Script [Info]: ZarimanSurvivalWraithSpawner.lua: Cleansed aura set for pillar at Vector(-147, 5.25, -26)"
	tr.line("1 " + cascade + "map.lp")
	tr.line("CompleteHighLevelGrapInit")
	tr.line(first)
	tr.line(cleanse + "-94.250,-3,-32)")
	tr.line(cleanse + "1,2)")
	if len(frames) != 2 || frames[0].State != gui.RoomsShown || frames[1].State != gui.FirstExolizerCleansed {
		t.Fatal(frames)
	}
	tr.line(second)
	tr.line(second)
	tr.line("300 " + cleanse + "1,2,3)")
	for _, msg := range []string{"Overlay shown — room layout ready", "Overlay hidden — two distinct Exolizers cleansed", "#1 cleansed again", "[300] Exolizer #3 cleansed"} {
		if strings.Count(out.String(), msg) != 1 {
			t.Fatal(out.String())
		}
	}
	if len(frames) != 3 || frames[2].State != gui.Dismissing || tr.start == "" {
		t.Fatal(frames)
	}
	tr.line(ended)
	if len(frames) != 3 || !strings.Contains(out.String(), "Run ended") {
		t.Fatal(out.String())
	}
	tr.line("3 " + cascade + "map.lp")
	tr.line("CompleteHighLevelGrapInit")
	if len(frames) != 4 || frames[3].State != gui.RoomsShown {
		t.Fatal(frames)
	}
	tr = testTracker(t)
	tr.out = &out
	tr.line("3 " + cascade + "map.lp")
	tr.line("CompleteHighLevelGrapInit")
	tr.line(first)
	tr.line(second)
	tr.publish = publish
	tr.show("active run detected")
	if len(frames) != 4 {
		t.Fatal(frames)
	}
}

func TestRestoreFirstCleanseView(t *testing.T) {
	var out bytes.Buffer
	tr := testTracker(t)
	tr.out = &out
	tr.line("1 " + cascade + "map.lp")
	tr.line("CompleteHighLevelGrapInit")
	tr.line("2 " + cleanse + "1,2,3)")
	var views []gui.View
	tr.publish = func(v gui.View) { views = append(views, v) }
	tr.show("active run detected")
	if len(views) != 1 || views[0].State != gui.FirstExolizerCleansed {
		t.Fatal(views)
	}
	tr.line("3 " + cascade + "another.lp")
	tr.line("CompleteHighLevelGrapInit")
	if len(views) != 3 || views[1].State != gui.Dismissing || views[2].State != gui.RoomsShown {
		t.Fatal(views)
	}
}
