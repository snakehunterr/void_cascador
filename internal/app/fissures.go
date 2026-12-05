package app

import (
	"context"
	"fmt"
	"os"
	"time"

	"void_cascador/gui"
	"void_cascador/internal/logging"
	"void_cascador/internal/netwatcher"
)

type fissurePoll struct {
	missions []netwatcher.Mission
	err      error
}

func trayFor(missions []netwatcher.Mission, fresh bool, now time.Time) (gui.Tray, time.Duration) {
	var current *netwatcher.Mission
	for i := range missions {
		m := &missions[i]
		if now.Before(m.ExpiresAt) && (current == nil || m.ExpiresAt.Before(current.ExpiresAt)) {
			current = m
		}
	}
	if current == nil {
		tip := "Нет свежих данных о разломах"
		if fresh && len(missions) == 0 {
			tip = "На Стальном пути нет разлома Void Cascade"
		}
		return gui.Tray{Tip: tip}, 0
	}
	faction := current.Faction
	if faction == "" {
		faction = "Фракция неизвестна"
	}
	left := current.ExpiresAt.Sub(now)
	minutes := 1 + (left-1)/time.Minute
	tip := fmt.Sprintf("Tuvul Commons · Стальной путь · %s · до %s", faction, current.ExpiresAt.Local().Format("15:04"))
	return gui.Tray{Active: true, Tip: tip, Remaining: fmt.Sprintf("Осталось %d мин", minutes)}, left - (minutes-1)*time.Minute
}

func watchFissures(ctx context.Context, publish func(gui.Tray), notify gui.Notify) {
	watcher := netwatcher.New()
	if notify != nil {
		watcher.OnChange = func(m netwatcher.Mission, from string) {
			title, body := fissureNotification(m, from)
			notify(title, body)
		}
	}
	polls := make(chan fissurePoll)
	if publish != nil {
		publish(gui.Tray{Tip: "Проверяем разломы…"})
		watcher.OnPoll = func(ms []netwatcher.Mission, err error) {
			select {
			case polls <- fissurePoll{ms, err}:
			case <-ctx.Done():
			}
		}
	}
	events := watcher.Run(ctx)
	var missions []netwatcher.Mission
	var fresh bool
	var previous gui.Tray
	var timer *time.Timer
	var tick <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		select {
		case m, ok := <-events:
			if !ok {
				return
			}
			faction := m.Faction
			if faction == "" {
				faction = "unknown faction"
			}
			logging.Info.Printf(os.Stdout, "Steel Path fissure — Tuvul Commons · %s · %s · expires %s", m.Type, faction, m.ExpiresAt.Local().Format(time.RFC3339))
			continue
		case poll := <-polls:
			fresh = poll.err == nil
			if fresh {
				missions = poll.missions
			}
		case <-tick:
		}
		view, delay := trayFor(missions, fresh, time.Now())
		if view != previous {
			publish(view)
			previous = view
		}
		if timer != nil {
			timer.Stop()
		}
		tick = nil
		if delay > 0 {
			timer = time.NewTimer(delay)
			tick = timer.C
		}
	}
}

func previewFissure(ctx context.Context, publish func(gui.Tray), notify gui.Notify) {
	empty, _ := trayFor(nil, true, time.Now())
	publish(empty)
	select {
	case <-ctx.Done():
		return
	case <-time.After(5 * time.Second):
	}

	start := time.Now()
	mission := netwatcher.Mission{Faction: "Grineer", ExpiresAt: start.Add(75 * time.Second)}
	show := func(from string) {
		view, _ := trayFor([]netwatcher.Mission{mission}, true, time.Now())
		publish(view)
		title, body := fissureNotification(mission, from)
		notify("Демонстрация · "+title, body)
	}
	show("")
	select {
	case <-ctx.Done():
		return
	case <-time.After(time.Until(start.Add(15 * time.Second))):
	}
	if time.Now().Before(mission.ExpiresAt) {
		mission.Faction = "Corpus"
		show("Grineer")
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(mission.ExpiresAt)):
		}
	}
	publish(empty)
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
	}
}

func fissureNotification(m netwatcher.Mission, from string) (string, string) {
	title := "Открылся разлом Void Cascade"
	faction := m.Faction
	if faction == "" {
		faction = "Фракция неизвестна"
	}
	if from != "" {
		title = "Void Cascade · смена фракции"
		faction = from + " → " + m.Faction
	}
	return title, fmt.Sprintf("Tuvul Commons · Стальной путь · %s · до %s", faction, m.ExpiresAt.Local().Format("15:04"))
}
