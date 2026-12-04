package main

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
	publish func(gui.Layout)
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
			fmt.Fprintf(t.out, "  Zone %s — no data\n", z)
		case !ok:
			cards[i].Name = "Unknown room"
			fmt.Fprintf(t.out, "  Zone %s — unknown room (bridges=%s)\n", z, k)
		default:
			cards[i] = gui.Card{Name: r.Name, Count: r.Count}
			fmt.Fprintf(t.out, "  Zone %s — %s · %d Exolizers (bridges=%s)\n", z, r.Name, r.Count, k)
			total += r.Count
			counts = append(counts, fmt.Sprint(r.Count))
		}
	}
	if len(counts) == len(zones) {
		fmt.Fprintf(t.out, "  %s · %d Exolizers total\n", strings.Join(counts, " → "), total)
	}
	if t.publish == nil || t.visible {
		return
	}
	if len(t.cleansed) >= hideAfter {
		fmt.Fprintf(t.out, "Overlay not shown — %d distinct Exolizers already cleansed.\n", len(t.cleansed))
		return
	}
	t.publish(cards)
	t.visible = true
	fmt.Fprintf(t.out, "Overlay shown — %s.\n", reason)
}

func (t *tracker) hide(reason string) {
	if !t.visible || t.publish == nil {
		return
	}
	t.publish(gui.Layout{})
	t.visible = false
	fmt.Fprintf(t.out, "Overlay hidden — %s.\n", reason)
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
	fmt.Fprintf(t.out, "[%s] Exolizer #%d cleansed%s (%g, %g, %g).\n", strings.Fields(s)[0], id, qualifier, pos[0], pos[1], pos[2])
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
			fmt.Fprintln(t.out, "Loading a new map. Tracking stopped for the previous run.")
		}
		t.clear("loading a new map")
		if strings.Contains(s, cascade) {
			t.run = run{start: s, keys: make(map[string]string)}
			fmt.Fprintf(t.out, "[%s] Void Cascade — run started.\n", strings.Fields(s)[0])
		}
		return
	}
	if t.start == "" {
		return
	}
	if strings.Contains(s, completed) || strings.Contains(s, ended) {
		fmt.Fprintf(t.out, "[%s] Run ended.\n", strings.Fields(s)[0])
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
	var s stream
	buf := make([]byte, chunkSize)
	out, publish := t.out, t.publish
	history := historySize(path)
	if history > 0 {
		t.out, t.publish = io.Discard, nil
	}
	lastErr := ""
	tick := time.NewTicker(pollInterval)
	defer tick.Stop()
	for ctx.Err() == nil {
		n, reset, err := s.read(path, buf)
		if err != nil {
			if err.Error() != lastErr {
				fmt.Fprintln(os.Stderr, "Waiting for access to the log:", err)
				lastErr = err.Error()
			}
		} else {
			lastErr = ""
			if reset {
				t.clear("log replaced or rewritten")
				history = 0
				t.out, t.publish = out, publish
				fmt.Fprintln(out, "Log replaced or rewritten. Reading from the beginning.")
			}
			i := 0
			if history > 0 {
				i = int(min(int64(n), history))
				s.feed(buf[:i], t)
				history -= int64(i)
				if history == 0 || s.offset == s.info.Size() {
					history = 0
					t.out, t.publish = out, publish
					if t.start != "" {
						fmt.Fprintf(out, "[%s] Void Cascade — active run detected.\n", strings.Fields(t.start)[0])
						if t.ready {
							t.show("active run detected")
						}
					}
				}
			}
			s.feed(buf[i:n], t)
			if s.offset < s.info.Size() {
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
