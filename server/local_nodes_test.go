package server

import (
	"net"
	"testing"

	"github.com/jholdstock/dcrmapper/crawler"
)

func TestAddressesAtPlaceKeepsProfileAssociation(t *testing.T) {
	nodes := []crawler.Node{
		{IP: net.ParseIP("203.0.113.1"), UserAgent: "/dcrwire:1.0.0/dcrd:2.1.7/", GeoData: &crawler.GeoData{City: "Paris", Country: "France", ISP: "Provider A", Org: "Org A", AS: "AS1", ASName: "Network A", Lat: 48.86, Lon: 2.35}},
		{IP: net.ParseIP("203.0.113.2"), UserAgent: "/dcrwire:1.0.0/dcrd:2.1.6/", GeoData: &crawler.GeoData{City: "Paris", Country: "France", ISP: "Provider B", Org: "Org B", AS: "AS2", ASName: "Network B", Lat: 48.86, Lon: 2.35}},
	}
	addresses := addressesAtPlace(nodes, "France", "Paris", 48.9, 2.3)
	if len(addresses) != 2 {
		t.Fatalf("addresses = %+v", addresses)
	}
	if addresses[0].IP != "203.0.113.1" || addresses[0].Agent != "/dcrwire:1.0.0/dcrd:2.1.7/" || addresses[0].ISP != "Provider A" || addresses[0].AS != "AS1" {
		t.Fatalf("first profile = %+v", addresses[0])
	}
	if addresses[1].IP != "203.0.113.2" || addresses[1].Agent != "/dcrwire:1.0.0/dcrd:2.1.6/" || addresses[1].ISP != "Provider B" || addresses[1].AS != "AS2" {
		t.Fatalf("second profile = %+v", addresses[1])
	}
}
