package main

import (
	"testing"
	"time"

	"github.com/ikawaha/flapper/internal/service"
)

func TestNextMorning(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	tests := []struct{ now, want time.Time }{
		{time.Date(2026, 12, 8, 18, 0, 0, 0, jst), time.Date(2026, 12, 9, 9, 0, 0, 0, jst)},
		{time.Date(2026, 12, 8, 7, 30, 0, 0, jst), time.Date(2026, 12, 8, 9, 0, 0, 0, jst)},
		{time.Date(2026, 12, 8, 9, 0, 0, 0, jst), time.Date(2026, 12, 9, 9, 0, 0, 0, jst)},
		{time.Date(2026, 12, 31, 23, 0, 0, 0, jst), time.Date(2027, 1, 1, 9, 0, 0, 0, jst)},
	}
	for _, tt := range tests {
		if got := nextMorning(tt.now); !got.Equal(tt.want) {
			t.Errorf("%v: %v, want %v", tt.now, got, tt.want)
		}
	}
}

// The banner of a notice shows all of it that the service returns, its url
// too.
func TestWireOf(t *testing.T) {
	n := service.Notice{ID: 3, Title: "t", Message: "m", Level: service.Attention, Source: "s", App: "a", Todo: "do", Branch: "b", Terminal: "herdr:t1", URL: "https://github.com/ikawaha/flapper/pull/1"}
	w := wireOf(n)
	if w.ID != 3 || deref(w.Source) != "s" || deref(w.App) != "a" || deref(w.Todo) != "do" || deref(w.Branch) != "b" || deref(w.Terminal) != "herdr:t1" || deref(w.URL) != n.URL {
		t.Errorf("wire: %+v", w)
	}
	if w := wireOf(service.Notice{ID: 4}); w.URL != nil {
		t.Errorf("url of none: %q", *w.URL)
	}
}
