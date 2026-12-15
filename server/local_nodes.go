package server

import (
	"math"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jholdstock/dcrmapper/crawler"
)

type localNodeAddress struct {
	IP      string `json:"ip"`
	Agent   string `json:"agent"`
	Version string `json:"version"`
	Network string `json:"network"`
	ISP     string `json:"isp"`
	Org     string `json:"org"`
	AS      string `json:"as"`
	Region  string `json:"region"`
}

func addressesAtPlace(nodes []crawler.Node, country, city string, lat, lon float64) []localNodeAddress {
	addresses := make([]localNodeAddress, 0)
	for _, node := range nodes {
		if node.IP == nil || !hasLocation(node.GeoData) {
			continue
		}
		place := censusFrom([]crawler.Node{node}).Places[0]
		if place.Country == country && place.City == city &&
			math.Abs(float64(place.Lat)-lat) < 0.051 &&
			math.Abs(float64(place.Lon)-lon) < 0.051 {
			addresses = append(addresses, localNodeAddress{
				IP: node.IP.String(), Agent: place.Agent, Version: place.Version,
				Network: place.Network, ISP: place.ISP, Org: place.Org,
				AS: place.AS, Region: place.Region,
			})
		}
	}
	sort.Slice(addresses, func(i, j int) bool { return addresses[i].IP < addresses[j].IP })
	return addresses
}

// localPlaceIPs serves clicked-marker details only to the loopback interface.
// IPs never enter the public census response.
func localPlaceIPs(c *gin.Context) {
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
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512)
	var request struct {
		Country string  `json:"country"`
		City    string  `json:"city"`
		Lat     float64 `json:"lat"`
		Lon     float64 `json:"lon"`
	}
	if err := c.ShouldBindJSON(&request); err != nil || request.Country == "" ||
		request.Lat < -90 || request.Lat > 90 || request.Lon < -180 || request.Lon > 180 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid location"})
		return
	}
	addresses := addressesAtPlace(amgr.LocalGoodSnapshots(), request.Country, request.City, request.Lat, request.Lon)
	c.JSON(http.StatusOK, gin.H{"nodes": addresses})
}
