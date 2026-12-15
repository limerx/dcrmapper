package server

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/jholdstock/dcrmapper/crawler"
)

func TestCensusHidesAddressesAndGroupsPlaces(t *testing.T) {
	seen := time.Date(2026, 12, 13, 18, 0, 0, 0, time.UTC)
	nodes := []crawler.Node{
		{
			IP:          net.ParseIP("203.0.113.9"),
			LastSuccess: seen,
			UserAgent:   "/dcrwire:1.0.0/dcrd:2.1.7/",
			GeoData: &crawler.GeoData{
				City: "Paris", Country: "France", ASName: "OVH", ISP: "OVH", Org: "OVH SAS", AS: "AS16276",
				Lat: 48.86, Lon: 2.35,
			},
		},
		{
			IP:          net.ParseIP("203.0.113.10"),
			LastSuccess: seen.Add(time.Minute),
			UserAgent:   "/dcrwire:1.0.0/dcrd:2.1.7/",
			GeoData: &crawler.GeoData{
				City: "Paris", Country: "France", ASName: "OVH", ISP: "OVH", Org: "OVH SAS", AS: "AS16276",
				Lat: 48.87, Lon: 2.36,
			},
		},
		{
			IP:          net.ParseIP("2001:db8::1"),
			LastSuccess: seen,
			UserAgent:   "/dcrwire:1.0.0/dcrd:2.0.6/",
		},
	}

	got := censusFrom(nodes)
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "203.0.113") || strings.Contains(text, "2001:db8") {
		t.Fatalf("adresse publiée dans le recensement : %s", text)
	}
	if got.Reachable != 3 || got.Located != 2 {
		t.Fatalf("comptages = %d joignables, %d situés", got.Reachable, got.Located)
	}
	if len(got.Places) != 1 || got.Places[0].Count != 2 {
		t.Fatalf("regroupement = %+v", got.Places)
	}
	if got.Places[0].Version != "dcrd 2.1.7" || got.Places[0].Country != "France" {
		t.Fatalf("lieu = %+v", got.Places[0])
	}
	if got.Places[0].Lat != 48.9 || got.Places[0].Lon != 2.3 || got.Places[0].ISP != "OVH" || got.Places[0].Org != "OVH SAS" || got.Places[0].AS != "AS16276" {
		t.Fatalf("détails agrégés = %+v", got.Places[0])
	}
	if got.Places[0].Agent != "/dcrwire:1.0.0/dcrd:2.1.7/" {
		t.Fatalf("agent = %q", got.Places[0].Agent)
	}
	if got.Places[0].Updated != seen.Add(time.Minute).Format(time.RFC3339) {
		t.Fatalf("dernier contact du groupe = %s", got.Places[0].Updated)
	}
	if got.Updated != seen.Add(time.Minute).Format(time.RFC3339) {
		t.Fatalf("date = %s", got.Updated)
	}
	if got.Versions[0].Name != "dcrd 2.1.7" || got.Versions[1].Name != "dcrd 2.0.6" {
		t.Fatalf("versions = %+v", got.Versions)
	}
}
