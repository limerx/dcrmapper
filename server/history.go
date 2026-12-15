package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func historyAPI(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	snapshots := amgr.History()
	if len(snapshots) > 0 {
		latest := &snapshots[len(snapshots)-1]
		latest.NewIPs = []string{}
		latest.LostIPs = []string{}
		previousIPs := make(map[string]struct{})
		comparable := len(snapshots) > 1 && len(snapshots[len(snapshots)-2].IPs) > 0 && len(latest.IPs) > 0
		if comparable {
			for _, ip := range snapshots[len(snapshots)-2].IPs {
				previousIPs[ip] = struct{}{}
			}
		}
		latestIPs := make(map[string]struct{}, len(latest.IPs))
		for _, ip := range latest.IPs {
			latestIPs[ip] = struct{}{}
		}
		if comparable {
			for _, ip := range latest.IPs {
				if _, ok := previousIPs[ip]; !ok {
					latest.NewIPs = append(latest.NewIPs, ip)
				}
			}
			for _, ip := range snapshots[len(snapshots)-2].IPs {
				if _, ok := latestIPs[ip]; !ok {
					latest.LostIPs = append(latest.LostIPs, ip)
				}
			}
		}
		latest.Comparable = comparable
	}
	c.JSON(http.StatusOK, gin.H{
		"method":    "Reachable IP addresses at the daily completed crawl after 08:00 Europe/Paris. Changes are shown only when both daily snapshots contain IP baselines.",
		"snapshots": snapshots,
	})
}
