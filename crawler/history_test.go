package crawler

import (
	"path/filepath"
	"testing"
	"time"
)

func TestHistoryPersistsOneCompletedObservationAfterParisEight(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	h := NewHistory(path)
	first := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	h.Record(first.Add(-2*time.Hour), 120)
	h.Record(first, 135)
	h.Record(first.Add(time.Hour), 12)
	h.Record(first.Add(24*time.Hour), 0)
	h.Record(first.Add(24*time.Hour), 140)
	reloaded := NewHistory(path).Snapshots()
	if len(reloaded) != 2 || reloaded[0].Count != 135 || reloaded[1].Count != 140 {
		t.Fatalf("daily history = %+v", reloaded)
	}
}

func TestNextParisEightAcrossDaylightSaving(t *testing.T) {
	before := time.Date(2027, 3, 28, 5, 0, 0, 0, time.UTC)
	got := nextParisEight(before)
	want := time.Date(2027, 3, 28, 6, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("next 08:00 Paris = %v, want %v", got, want)
	}
}
