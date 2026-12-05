package netwatcher

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPolling(t *testing.T) {
	now := time.Now().Truncate(time.Millisecond)
	end := now.Add(time.Hour)
	mission := fmt.Sprintf(`{"_id":{"$oid":"first"},"Node":"SolNode232","MissionType":"MT_VOID_CASCADE","Hard":true,"Activation":{"$date":{"$numberLong":"%d"}},"Expiry":{"$date":{"$numberLong":"%d"}}}`, now.Add(-time.Hour).UnixMilli(), end.UnixMilli())
	rejected := []string{
		strings.Replace(mission, "true", "false", 1),
		strings.Replace(mission, "SolNode232", "SolNode230", 1),
		strings.Replace(mission, "MT_VOID_CASCADE", "MT_CORRUPTION", 1),
		strings.Replace(mission, fmt.Sprint(end.UnixMilli()), fmt.Sprint(now.UnixMilli()), 1),
		strings.Replace(mission, fmt.Sprint(now.Add(-time.Hour).UnixMilli()), fmt.Sprint(end.UnixMilli()), 1),
	}
	for i := range rejected {
		rejected[i] = strings.Replace(rejected[i], "first", "reject", 1)
	}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n == 1 || n == 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		faction := "FC_GRINEER"
		if n == 5 {
			faction = "FC_CORPUS"
		}
		active := mission
		if n >= 7 {
			active = strings.Replace(active, "first", "second", 1)
		}
		fmt.Fprintf(w, `{"nextRefresh":%d,"bountyCycle":{"expiry":%d,"zarimanFaction":%q},"worldState":{"ActiveMissions":[%s,%s]}}`, end.UnixMilli(), end.UnixMilli(), faction, strings.Join(rejected, ","), active)
	}))
	defer server.Close()
	w := &NetWatcher{client: server.Client(), url: server.URL, interval: time.Millisecond}
	var changes []string
	w.OnChange = func(m Mission, from string) { changes = append(changes, m.ID+":"+from+">"+m.Faction) }
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	out := w.Run(ctx)
	for _, want := range []struct{ id, faction string }{{"first", "Grineer"}, {"first", "Corpus"}, {"first", "Grineer"}, {"second", "Grineer"}} {
		m, ok := <-out
		if !ok || m.ID != want.id || m.Type != VoidCascade || m.Faction != want.faction || !m.ExpiresAt.Equal(end) {
			t.Fatalf("got %+v, want %+v", m, want)
		}
	}
	cancel()
	if _, ok := <-out; ok {
		t.Fatal("channel still delivering after cancellation")
	}
	if got := strings.Join(changes, ","); got != "first:Grineer>Corpus,first:Corpus>Grineer,second:>Grineer" {
		t.Fatalf("unexpected notifications: %s", got)
	}
}

func TestCancelWithUnreadEvent(t *testing.T) {
	now := time.Now()
	served := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"worldState":{"ActiveMissions":[{"_id":{"$oid":"id"},"Hard":true,"Node":"SolNode232","MissionType":"MT_VOID_CASCADE","Activation":{"$date":{"$numberLong":"1"}},"Expiry":{"$date":{"$numberLong":"%d"}}}]}}`, now.Add(time.Hour).UnixMilli())
		close(served)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	w := &NetWatcher{client: server.Client(), url: server.URL, interval: time.Minute}
	ch := w.Run(ctx)
	select {
	case <-served:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	cancel()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("watcher did not stop")
	}
}
