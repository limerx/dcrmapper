package server

import (
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jholdstock/dcrmapper/crawler"
)

type countItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type place struct {
	Lat     float32 `json:"lat"`
	Lon     float32 `json:"lon"`
	Country string  `json:"country"`
	City    string  `json:"city"`
	Network string  `json:"network"`
	Version string  `json:"version"`
	Agent   string  `json:"agent,omitempty"`
	ISP     string  `json:"isp,omitempty"`
	Org     string  `json:"org,omitempty"`
	AS      string  `json:"as,omitempty"`
	Region  string  `json:"region,omitempty"`
	Updated string  `json:"updated,omitempty"`
	Count   int     `json:"count"`
}

// census est le recensement courant. Le crawler ne conserve pas de série
// historique, donc aucune comparaison entre périodes n’est produite.
type census struct {
	Updated   string      `json:"updated"`
	Reachable int         `json:"reachable"`
	Located   int         `json:"located"`
	Countries []countItem `json:"countries"`
	Networks  []countItem `json:"networks"`
	Versions  []countItem `json:"versions"`
	Places    []place     `json:"places"`
}

func censusAPI(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, censusFrom(amgr.GoodSnapshots()))
}

func censusFrom(nodes []crawler.Node) census {
	var latest time.Time
	countries := map[string]int{}
	networks := map[string]int{}
	versions := map[string]int{}
	grouped := map[string]*place{}

	for _, node := range nodes {
		if node.LastSuccess.After(latest) {
			latest = node.LastSuccess
		}
		version := versionLabel(node.UserAgent)
		versions[version]++
		if !hasLocation(node.GeoData) {
			continue
		}
		country := node.GeoData.Country
		city := node.GeoData.City
		network := networkLabel(node.GeoData)
		countries[country]++
		networks[network]++
		key := strings.Join([]string{country, city, network, version, agentLabel(node.UserAgent), node.GeoData.ISP, node.GeoData.Org, node.GeoData.AS, node.GeoData.Region}, "|")
		item := grouped[key]
		if item == nil {
			lat := math.Round(float64(node.GeoData.Lat)*10) / 10
			lon := math.Round(float64(node.GeoData.Lon)*10) / 10
			if city == "" {
				lat = math.Round(lat)
				lon = math.Round(lon)
			}
			item = &place{
				Lat:     float32(lat),
				Lon:     float32(lon),
				Country: country,
				City:    city,
				Network: network,
				Version: version,
				Agent:   agentLabel(node.UserAgent),
				ISP:     node.GeoData.ISP,
				Org:     node.GeoData.Org,
				AS:      node.GeoData.AS,
				Region:  node.GeoData.Region,
			}
			grouped[key] = item
		}
		item.Count++
		if !node.LastSuccess.IsZero() {
			lastSuccess := node.LastSuccess.UTC().Format(time.RFC3339)
			if lastSuccess > item.Updated {
				item.Updated = lastSuccess
			}
		}
	}

	places := make([]place, 0, len(grouped))
	located := 0
	for _, item := range grouped {
		places = append(places, *item)
		located += item.Count
	}
	sort.Slice(places, func(i, j int) bool {
		if places[i].Count == places[j].Count {
			return places[i].Country < places[j].Country
		}
		return places[i].Count > places[j].Count
	})

	result := census{
		Reachable: len(nodes),
		Located:   located,
		Countries: ranked(countries),
		Networks:  ranked(networks),
		Versions:  ranked(versions),
		Places:    places,
	}
	if !latest.IsZero() {
		result.Updated = latest.UTC().Format(time.RFC3339)
	}
	return result
}

func hasLocation(geo *crawler.GeoData) bool {
	if geo == nil || geo.Country == "" {
		return false
	}
	return geo.Lat != 0 || geo.Lon != 0
}

func networkLabel(geo *crawler.GeoData) string {
	if geo.ASName != "" {
		return geo.ASName
	}
	if geo.ISP != "" {
		return geo.ISP
	}
	return "inconnu"
}

func versionLabel(userAgent string) string {
	const marker = "dcrd:"
	index := strings.Index(userAgent, marker)
	if index < 0 {
		if strings.TrimSpace(userAgent) == "" {
			return "inconnue"
		}
		return userAgent
	}
	version := userAgent[index+len(marker):]
	if cut := strings.IndexByte(version, '/'); cut >= 0 {
		version = version[:cut]
	}
	if version == "" {
		return "inconnue"
	}
	return "dcrd " + version
}

var decredAgentPattern = regexp.MustCompile(`^/dcrwire:[0-9A-Za-z.+-]+/dcrd:[0-9A-Za-z.+-]+/$`)

func agentLabel(userAgent string) string {
	if decredAgentPattern.MatchString(userAgent) {
		return userAgent
	}
	return versionLabel(userAgent)
}

func ranked(counts map[string]int) []countItem {
	items := make([]countItem, 0, len(counts))
	for name, count := range counts {
		items = append(items, countItem{Name: name, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count == items[j].Count {
			return items[i].Name < items[j].Name
		}
		return items[i].Count > items[j].Count
	})
	return items
}
