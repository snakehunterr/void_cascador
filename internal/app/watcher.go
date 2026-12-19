package app

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"void_cascador/gui"
	"void_cascador/internal/geometry"
	"void_cascador/internal/logging"
	"void_cascador/internal/parsers/base64"
	"void_cascador/internal/stream"
)

type run struct {
	start        string
	layout       base64.Layout
	cards        gui.Layout
	cleansed     map[[3]float64]int
	visible      bool
	mapDismissed bool
}

type tracker struct {
	run
	parse   func(string) (base64.Layout, error)
	out     io.Writer
	publish func(gui.View)
	showMap gui.ShowMap
}

func (t *tracker) show(reason string) {
	total := 0
	var counts []string
	for i, card := range t.cards {
		route := ""
		if t.start != "" {
			r := t.layout[i]
			route = fmt.Sprintf(" · entry=%s", r.Doors[r.Entry])
			if p := r.Next; p != nil {
				route += fmt.Sprintf(" · next=%s (%s)", r.Doors[p.Door], p.Model)
			}
			if p := r.DeadEnd; p != nil {
				route += fmt.Sprintf(" · dead-end=%s (%s)", r.Doors[p.Door], p.Model)
			}
		}
		logging.Info.Printf(t.out, "Room %d — %s · %d Exolizers%s", i+1, card.Name, card.Count, route)
		total += card.Count
		counts = append(counts, strconv.Itoa(card.Count))
	}
	logging.Info.Printf(t.out, "%s · %d Exolizers total", strings.Join(counts, " → "), total)
	if t.publish == nil || t.visible {
		return
	}
	if t.showMap != nil && t.start != "" && !t.mapDismissed {
		t.showMap(geometry.Route(t.layout))
	}
	if len(t.cleansed) >= hideAfter {
		logging.Info.Printf(t.out, "Overlay not shown — %d distinct Exolizers already cleansed.", len(t.cleansed))
		return
	}
	state := gui.RoomsShown
	if len(t.cleansed) == 1 {
		state = gui.FirstExolizerCleansed
	}
	t.publish(gui.View{State: state, Cards: t.cards})
	t.visible = true
	logging.Info.Printf(t.out, "Overlay shown — %s.", reason)
}

func (t *tracker) hide(reason string) {
	if !t.visible || t.publish == nil {
		return
	}
	t.publish(gui.View{State: gui.Dismissing, Cards: t.cards})
	t.visible = false
	logging.Info.Printf(t.out, "Overlay hidden — %s.", reason)
}

func (t *tracker) dismissMap() {
	if t.start == "" || t.mapDismissed {
		return
	}
	t.mapDismissed = true
	if t.publish != nil && t.showMap != nil {
		t.showMap(nil)
	}
}

func (t *tracker) clear(reason string) {
	t.hide(reason)
	t.dismissMap()
	t.run = run{}
}

func (t *tracker) recordCleanse(s string) {
	_, tail, ok := strings.Cut(s, cleanse)
	if !ok {
		return
	}
	coords, _, ok := strings.Cut(tail, ")")
	if !ok {
		return
	}
	parts := strings.SplitN(coords, ",", 4)
	var pos [3]float64
	if len(parts) != len(pos) {
		return
	}
	for i, part := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		pos[i] = v
	}
	if t.cleansed == nil {
		t.cleansed = make(map[[3]float64]int)
	}
	id, seen := t.cleansed[pos]
	qualifier := ""
	if seen {
		qualifier = " again"
	} else {
		id = len(t.cleansed) + 1
		t.cleansed[pos] = id
	}
	logging.Info.Printf(t.out, "[%s] Exolizer #%d cleansed%s (%g, %g, %g).", strings.Fields(s)[0], id, qualifier, pos[0], pos[1], pos[2])
	if !seen && id == 1 && t.visible && t.publish != nil {
		t.publish(gui.View{State: gui.FirstExolizerCleansed, Cards: t.cards})
	}
	if !seen && id == hideAfter {
		t.hide("two distinct Exolizers cleansed")
	}
}

func (t *tracker) line(s string) {
	if strings.Contains(s, batch) {
		if s == t.start {
			return
		}
		if t.start != "" {
			logging.Info.Printf(t.out, "Loading a new map. Tracking stopped for the previous run.")
		}
		t.clear("loading a new map")
		if _, filename, ok := strings.Cut(s, cascade); ok {
			layout, err := t.parse(strings.TrimSpace(filename))
			if err != nil {
				logging.Warn.Printf(t.out, "Cannot decode Void Cascade layout: %v", err)
				return
			}
			t.start = s
			t.layout = layout
			for i, room := range layout {
				t.cards[i] = gui.Card{Name: room.Name, Count: room.Count}
			}
			logging.Info.Printf(t.out, "[%s] Void Cascade — run started.", strings.Fields(s)[0])
			t.show("room layout ready")
		}
		return
	}
	if t.start == "" {
		return
	}
	if strings.Contains(s, completed) || strings.Contains(s, ended) {
		logging.Info.Printf(t.out, "[%s] Run ended.", strings.Fields(s)[0])
		t.clear("run ended")
		return
	}
	if !t.mapDismissed && (strings.Contains(s, firstReward) || strings.Contains(s, portalTrigger)) {
		t.dismissMap()
		logging.Info.Printf(t.out, "[%s] First round complete — route map dismissed.", strings.Fields(s)[0])
		return
	}
	t.recordCleanse(s)
}

func watch(ctx context.Context, path string, t *tracker) {
	var s stream.Stream
	buf := make([]byte, chunkSize)
	out, publish := t.out, t.publish
	history := stream.HistorySize(path)
	if history > 0 {
		t.out, t.publish = io.Discard, nil
	}
	lastErr := ""
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()
	for ctx.Err() == nil {
		n, reset, err := s.Read(path, buf)
		if err != nil {
			if err.Error() != lastErr {
				logging.Warn.Printf(os.Stderr, "Waiting for access to the log: %v", err)
				lastErr = err.Error()
			}
		} else {
			lastErr = ""
			if reset {
				t.clear("log replaced or rewritten")
				history = 0
				t.out, t.publish = out, publish
				logging.Info.Printf(out, "Log replaced or rewritten. Reading from the beginning.")
			}
			i := 0
			if history > 0 {
				i = int(min(int64(n), history))
				s.Feed(buf[:i], t.line)
				history -= int64(i)
				if history == 0 || s.AtEnd() {
					history = 0
					t.out, t.publish = out, publish
					if t.start != "" {
						logging.Info.Printf(out, "[%s] Void Cascade — active run detected.", strings.Fields(t.start)[0])
						t.show("active run detected")
					}
				}
			}
			s.Feed(buf[i:n], t.line)
			if !s.AtEnd() {
				continue
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
