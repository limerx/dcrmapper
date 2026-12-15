package server

import (
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jholdstock/dcrmapper/crawler"
)

type searchLocation struct {
	Lat     float32 `json:"lat"`
	Lon     float32 `json:"lon"`
	Country string  `json:"country"`
	City    string  `json:"city"`
}

type searchResult struct {
	Found    bool            `json:"found"`
	Located  bool            `json:"located"`
	Location *searchLocation `json:"location,omitempty"`
}

func loopbackRequest(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	return err == nil && net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
}

func sameSiteOrigin(origin, host string) bool {
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") &&
		parsed.Host == host && parsed.User == nil && parsed.Path == "" &&
		parsed.RawQuery == "" && parsed.Fragment == ""
}

// searchIP only answers local requests and never includes the queried IP in its response.
func searchIP(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if !loopbackRequest(c.Request.RemoteAddr) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
		c.AbortWithStatus(http.StatusUnsupportedMediaType)
		return
	}
	if !sameSiteOrigin(c.GetHeader("Origin"), c.Request.Host) {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256)
	var request struct {
		IP string `json:"ip"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	ip := net.ParseIP(strings.TrimSpace(request.IP))
	if ip == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid IP address"})
		return
	}
	node, found := amgr.LookupGoodSnapshot(ip.String())
	if !found {
		c.JSON(http.StatusOK, searchResult{})
		return
	}
	result := searchResult{Found: true}
	if hasLocation(node.GeoData) {
		places := censusFrom([]crawler.Node{node}).Places
		if len(places) > 0 {
			result.Located = true
			result.Location = &searchLocation{
				Lat: places[0].Lat, Lon: places[0].Lon,
				Country: places[0].Country, City: places[0].City,
			}
		}
	}
	c.JSON(http.StatusOK, result)
}
