package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// TODO cache info used by gui.

const (
	appName = "Decred Mapper"
)

func getTheme(c *gin.Context) string {
	theme := c.Query("theme")
	if theme != "" {
		c.SetCookie("theme", theme, 3600, "/", domain, false, false)
		return theme
	}

	theme, _ = c.Cookie("theme")
	return theme
}

func homepage(c *gin.Context, publicMode bool) {
	homepageLanguage(c, publicMode, "fr")
}

func homepageLanguage(c *gin.Context, publicMode bool, language string) {
	c.Header("Cache-Control", "no-store")
	title := "Decred Mapper — carte 3D des nœuds publics Decred"
	description := "Explorez la carte 3D du réseau Decred : nœuds publics joignables, répartition par pays et réseau, versions détectées et historique quotidien."
	canonical := canonicalSiteURL + "/"
	locale, alternateLocale := "fr_FR", "en_US"
	if language == "en" {
		title = "Decred Mapper — 3D map of public Decred nodes"
		description = "Explore the Decred network on a 3D map: reachable public nodes, country and hosting network distribution, detected versions, and daily history."
		canonical = canonicalSiteURL + "/en"
		locale, alternateLocale = "en_US", "fr_FR"
	}
	c.HTML(http.StatusOK, "home.html", gin.H{
		"AppName":         appName,
		"PublicMode":      publicMode,
		"Language":        language,
		"Title":           title,
		"Description":     description,
		"Canonical":       canonical,
		"Locale":          locale,
		"AlternateLocale": alternateLocale,
	})
}

func worldNodes(c *gin.Context) {
	// TODO Dont marshal and send all node data, just lat/lon.
	allGoodNodes := amgr.AllGoodNodes()
	c.JSON(http.StatusOK, allGoodNodes)
}

func userAgents(c *gin.Context) {
	c.HTML(http.StatusOK, "user_agents.html", gin.H{
		"ActivePage": "UserAgents",
		"Summary":    amgr.GetSummary(),
		"AppName":    appName,
		"Theme":      getTheme(c),
	})
}

func list(c *gin.Context) {
	count, nodes := amgr.PageOfNodes(0, 10)
	c.HTML(http.StatusOK, "list.html", gin.H{
		"ActivePage": "AllNodes",
		"Node":       nodes,
		"GoodCount":  count,
		"Summary":    amgr.GetSummary(),
		"AppName":    appName,
		"Theme":      getTheme(c),
	})
}

func node(c *gin.Context) {
	ip := c.Query("ip")
	node, good, ok := amgr.GetNode(ip)
	c.HTML(http.StatusOK, "node.html", gin.H{
		"ActivePage": "",
		"Good":       good,
		"Node":       node,
		"OK":         ok,
		"Summary":    amgr.GetSummary(),
		"AppName":    appName,
		"Theme":      getTheme(c),
		"SearchIP":   ip,
	})
}
