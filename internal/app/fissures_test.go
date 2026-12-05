package app

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"void_cascador/gui"

	"void_cascador/internal/netwatcher"
)

func TestFissureTray(t *testing.T) {
	now := time.Date(2026, 12, 5, 15, 20, 0, 0, time.UTC)
	end := now.Add(61 * time.Second)
	missions := []netwatcher.Mission{{Faction: "Grineer", ExpiresAt: end}}
	for _, fresh := range []bool{true, false} {
		view, delay := trayFor(missions, fresh, now)
		if !view.Active || view.Remaining != "Осталось 2 мин" || delay != time.Second ||
			!strings.Contains(view.Tip, "Grineer") || !strings.Contains(view.Tip, end.Local().Format("15:04")) {
			t.Fatalf("active: %+v, next %s", view, delay)
		}
	}
	missions[0].Faction = "Corpus"
	view, delay := trayFor(missions, true, now.Add(time.Second))
	if !strings.Contains(view.Tip, "Corpus") || view.Remaining != "Осталось 1 мин" || delay != time.Minute {
		t.Fatalf("rotation: %+v, next %s", view, delay)
	}
	view, delay = trayFor(missions, false, end)
	if view.Active || view.Remaining != "" || delay != 0 {
		t.Fatalf("expired: %+v", view)
	}
	empty, _ := trayFor(nil, true, end)
	if empty.Active || empty.Tip == view.Tip {
		t.Fatalf("empty: %+v", empty)
	}
}

func TestPreviewFissure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var views []gui.Tray
		var times []time.Duration
		var banners []string
		var bannerTimes []time.Duration
		previewFissure(t.Context(), func(v gui.Tray) {
			views = append(views, v)
			times = append(times, time.Since(start))
		}, func(title, body string) {
			banners = append(banners, title+" "+body)
			bannerTimes = append(bannerTimes, time.Since(start))
		})
		if !slices.Equal(bannerTimes, []time.Duration{5 * time.Second, 20 * time.Second}) ||
			!strings.HasPrefix(banners[0], "Открылся разлом Void Cascade ") || !strings.Contains(banners[0], "Grineer") ||
			!strings.HasPrefix(banners[1], "Void Cascade · смена фракции ") || !strings.Contains(banners[1], "Grineer → Corpus") {
			t.Fatalf("notifications at %v: %v", bannerTimes, banners)
		}
		if elapsed := time.Since(start); elapsed != 85*time.Second {
			t.Fatalf("preview duration: %v", elapsed)
		}
		if !slices.Equal(times, []time.Duration{0, 5 * time.Second, 20 * time.Second, 80 * time.Second}) {
			t.Fatalf("tray updates at %v", times)
		}
		if views[0].Active || views[0].Tip == "" || views[3] != views[0] ||
			!views[1].Active || views[1].Remaining != "Осталось 2 мин" || !strings.Contains(views[1].Tip, "Grineer") ||
			!views[2].Active || views[2].Remaining != "Осталось 1 мин" || !strings.Contains(views[2].Tip, "Corpus") {
			t.Fatalf("tray sequence: %+v", views)
		}
	})
}
