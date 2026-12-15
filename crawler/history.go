package crawler

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var parisLocation = func() *time.Location {
	location, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		log.Printf("Cannot load Europe/Paris time zone: %v", err)
		return time.UTC
	}
	return location
}()

func nextParisEight(now time.Time) time.Time {
	local := now.In(parisLocation)
	next := time.Date(local.Year(), local.Month(), local.Day(), 8, 0, 0, 0, parisLocation)
	if !now.Before(next) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// DailyCount is the first completed crawl after 08:00 Europe/Paris on a local day.
type DailyCount struct {
	Time       time.Time `json:"time"`
	Count      int       `json:"count"`
	IPs        []string  `json:"ips,omitempty"`
	NewIPs     []string  `json:"new_ips,omitempty"`
	LostIPs    []string  `json:"lost_ips,omitempty"`
	Comparable bool      `json:"comparable"`
}

type History struct {
	mu   sync.RWMutex
	path string
	data []DailyCount
}

func NewHistory(path string) *History {
	h := &History{path: path}
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return h
	}
	if err != nil {
		log.Printf("Cannot read node history: %v", err)
		return h
	}
	if err := json.Unmarshal(content, &h.data); err != nil {
		log.Printf("Cannot parse node history: %v", err)
		h.data = nil
	}
	return h
}

func (h *History) Snapshots() []DailyCount {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := append([]DailyCount(nil), h.data...)
	for i := range out {
		out[i].IPs = append([]string(nil), h.data[i].IPs...)
	}
	return out
}

func (h *History) Record(at time.Time, count int, ips []string) {
	if count <= 0 {
		return
	} // A failed crawl must not look like a network collapse.
	local := at.In(parisLocation)
	if local.Hour() < 8 {
		return
	}
	at = at.UTC()
	ips = append([]string(nil), ips...)
	h.mu.Lock()
	defer h.mu.Unlock()
	day := local.Format("2006-01-02")
	for i, entry := range h.data {
		if entry.Time.In(parisLocation).Format("2006-01-02") == day {
			if entry.Time.In(parisLocation).Hour() >= 8 {
				if len(entry.IPs) != 0 {
					return
				}
				// Upgrade a count-only entry from this day with the first IP baseline.
				next := append([]DailyCount(nil), h.data...)
				next[i] = DailyCount{Time: at, Count: count, IPs: ips}
				h.save(next)
				return
			}
			// Replace a legacy pre-08:00 reading for today at the first scheduled crawl.
			next := append([]DailyCount(nil), h.data...)
			next[i] = DailyCount{Time: at, Count: count, IPs: ips}
			h.save(next)
			return
		}
	}
	next := append(append([]DailyCount(nil), h.data...), DailyCount{Time: at, Count: count, IPs: ips})
	if len(next) > 400 {
		next = next[len(next)-400:]
	}
	h.save(next)
}

func (h *History) save(next []DailyCount) {
	content, err := json.Marshal(next)
	if err != nil {
		log.Printf("Cannot encode node history: %v", err)
		return
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0700); err != nil {
		log.Printf("Cannot create history directory: %v", err)
		return
	}
	tmp := h.path + ".new"
	if err := os.WriteFile(tmp, content, 0600); err != nil {
		log.Printf("Cannot write node history: %v", err)
		return
	}
	if err := os.Rename(tmp, h.path); err != nil {
		log.Printf("Cannot save node history: %v", err)
		return
	}
	h.data = next
}
