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
	"void_cascador/internal/logging"
	"void_cascador/internal/stream"
)

type run struct {
	start    string
	keys     map[string]string
	ready    bool
	cleansed map[[3]float64]int
	visible  bool
}

type tracker struct {
	run
	rooms   map[string]room
	out     io.Writer
	publish func(gui.View)
	cards   gui.Layout
}

func (t *tracker) show(reason string) {
	total := 0
	var counts []string
	var cards gui.Layout
	for i, z := range zones {
		k := t.keys[z]
		r, ok := t.rooms[k]
		switch {
		case k == "":
			cards[i].Name = "No data"
			logging.Warn.Printf(t.out, "Zone %s — no data", z)
		case !ok:
			cards[i].Name = "Unknown room"
			logging.Warn.Printf(t.out, "Zone %s — unknown room (bridges=%s)", z, k)
		default:
			cards[i] = gui.Card{Name: r.Name, Count: r.Count}
			logging.Info.Printf(t.out, "Zone %s — %s · %d Exolizers (bridges=%s)", z, r.Name, r.Count, k)
			total += r.Count
			counts = append(counts, fmt.Sprint(r.Count))
		}
	}
	if len(counts) == len(zones) {
		logging.Info.Printf(t.out, "%s · %d Exolizers total", strings.Join(counts, " → "), total)
	}
	if t.publish == nil || t.visible {
		return
	}
	if len(t.cleansed) >= hideAfter {
		logging.Info.Printf(t.out, "Overlay not shown — %d distinct Exolizers already cleansed.", len(t.cleansed))
		return
	}
	state := gui.RoomsShown
	if len(t.cleansed) == 1 {
		state = gui.FirstExolizerCleansed
	}
	t.cards = cards
	t.publish(gui.View{State: state, Cards: cards})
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

func (t *tracker) clear(reason string) {
	t.hide(reason)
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
		if strings.Contains(s, cascade) {
			t.run = run{start: s, keys: make(map[string]string)}
			logging.Info.Printf(t.out, "[%s] Void Cascade — run started.", strings.Fields(s)[0])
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
	t.recordCleanse(s)
	if t.ready {
		return
	}
	if m := bridge.FindStringSubmatch(s); m != nil {
		t.keys[m[2]] = m[1]
	}
	if len(t.keys) == len(zones) || strings.Contains(s, graphInit) || strings.Contains(s, graphInitAlt) {
		t.ready = true
		t.show("room layout ready")
	}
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
						if t.ready {
							t.show("active run detected")
						}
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
