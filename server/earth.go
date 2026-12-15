package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func earthPreview(c *gin.Context) {
	c.HTML(http.StatusOK, "earth.html", gin.H{"AppName": appName})
}
