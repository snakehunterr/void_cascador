package netwatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"void_cascador/internal/logging"
)

type MissionType string

const VoidCascade MissionType = "Void Cascade"

type Mission struct {
	ID        string
	Type      MissionType
	Faction   string
	ExpiresAt time.Time
}

type NetWatcher struct {
	OnChange func(Mission, string)
	OnPoll   func([]Mission, error)
	client   *http.Client
	url      string
	interval time.Duration
}

func New() *NetWatcher {
	return &NetWatcher{
		client:   &http.Client{Timeout: 15 * time.Second},
		url:      "https://api.tennotracker.com/api/worldstate/dynamic",
		interval: time.Minute,
	}
}

type timestamp struct {
	Date struct {
		Millis int64 `json:"$numberLong,string"`
	} `json:"$date"`
}

type snapshot struct {
	BountyCycle struct {
		Expiry         int64
		ZarimanFaction string
	}
	WorldState struct {
		ActiveMissions []struct {
			ID struct {
				OID string `json:"$oid"`
			} `json:"_id"`
			Hard               bool
			Node, MissionType  string
			Activation, Expiry timestamp
		}
	}
}

func (w *NetWatcher) fetch(ctx context.Context) (snapshot, error) {
	var state snapshot
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.url, nil)
	if err != nil {
		return state, err
	}
	logging.Info.Printf(os.Stdout, "[NetWatcher] %s %s", req.Method, req.URL)
	start := time.Now()
	resp, err := w.client.Do(req)
	defer func() {
		status := "no response"
		if resp != nil {
			status = resp.Status
		}
		logging.Info.Printf(os.Stdout, "[NetWatcher] %s %s — %s (%s)", req.Method, req.URL, status, time.Since(start).Round(time.Microsecond))
	}()
	if err != nil {
		return state, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return state, fmt.Errorf("Tenno Tracker: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return state, err
	}
	if state.WorldState.ActiveMissions == nil {
		return state, fmt.Errorf("Tenno Tracker: missing worldState.ActiveMissions")
	}
	return state, nil
}

func (s snapshot) active(now time.Time) []Mission {
	faction := ""
	if now.UnixMilli() < s.BountyCycle.Expiry {
		switch s.BountyCycle.ZarimanFaction {
		case "FC_GRINEER":
			faction = "Grineer"
		case "FC_CORPUS":
			faction = "Corpus"
		}
	}
	var missions []Mission
	for _, m := range s.WorldState.ActiveMissions {
		if !m.Hard || m.Node != "SolNode232" || m.MissionType != "MT_VOID_CASCADE" {
			continue
		}
		start, end := m.Activation.Date.Millis, m.Expiry.Date.Millis
		if m.ID.OID == "" || start == 0 || now.UnixMilli() < start || now.UnixMilli() >= end {
			continue
		}
		missions = append(missions, Mission{ID: m.ID.OID, Type: VoidCascade, Faction: faction, ExpiresAt: time.UnixMilli(end).UTC()})
	}
	return missions
}

func (w *NetWatcher) Run(ctx context.Context) <-chan Mission {
	out := make(chan Mission)
	go func() {
		defer close(out)
		seen := make(map[string]Mission)
		initialized := false
		hadActive := false
		for ctx.Err() == nil {
			state, err := w.fetch(ctx)
			if ctx.Err() != nil {
				return
			}
			now := time.Now()
			missions := state.active(now)
			if w.OnPoll != nil {
				w.OnPoll(missions, err)
			}
			if err != nil {
				logging.Warn.Printf(os.Stderr, "[NetWatcher] World state: %v", err)
			} else {
				if len(missions) == 0 && (!initialized || hadActive) {
					logging.Info.Printf(os.Stdout, "[NetWatcher] No active Steel Path Void Cascade fissure at Tuvul Commons.")
				}
				hadActive = len(missions) > 0
				for id, m := range seen {
					if !now.Before(m.ExpiresAt) {
						delete(seen, id)
					}
				}
				for _, m := range missions {
					last, exists := seen[m.ID]
					if m.Faction == "" {
						m.Faction = last.Faction
					}
					if exists && last == m {
						continue
					}
					select {
					case out <- m:
						seen[m.ID] = m
						faction := m.Faction
						if faction == "" {
							faction = "unknown faction"
						}
						logging.Info.Printf(os.Stdout, "[NetWatcher] Steel Path fissure — Tuvul Commons · %s · %s · expires %s", m.Type, faction, m.ExpiresAt.Local().Format(time.RFC3339))
						if initialized && w.OnChange != nil && (!exists || last.Faction != "" && last.Faction != m.Faction) {
							w.OnChange(m, last.Faction)
						}
					case <-ctx.Done():
						return
					}
				}
				initialized = true
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(w.interval):
			}
		}
	}()
	return out
}
