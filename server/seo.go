package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const canonicalSiteURL = "https://decredmap.tech"

func robotsTxt(c *gin.Context) {
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, "User-agent: *\nAllow: /\nSitemap: "+canonicalSiteURL+"/sitemap.xml\n")
}

func sitemapXML(c *gin.Context) {
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>`+canonicalSiteURL+`/</loc></url>
  <url><loc>`+canonicalSiteURL+`/en</loc></url>
</urlset>
`)
}
