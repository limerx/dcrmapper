package server

import (
	"context"
	"errors"
	"html/template"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jholdstock/dcrmapper/crawler"
)

var amgr *crawler.Manager
var domain string
var mainnetMetricsEnabled bool
var publicModeEnabled bool

const timeFormat = "02 Jan 2006 15:04 MST"

func NewRouter() *gin.Engine {
	return newRouter(publicModeEnabled)
}

func newRouter(publicMode bool) *gin.Engine {
	// With release mode enabled, gin will only read template files once and cache them.
	// With release mode disabled, templates will be reloaded on the fly.
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Recovery middleware handles any go panics generated while processing web
	// requests. Ensures a 500 response is sent to the client rather than
	// sending no response at all.
	router.Use(gin.Recovery())

	router.SetFuncMap(template.FuncMap{
		"incr": func(i int) int { return i + 1 },
		"date": func(t time.Time) string { return t.In(time.UTC).Format(timeFormat) },
	})

	router.Static("/public", "./public/")
	router.LoadHTMLGlob("templates/*")
	router.GET("/robots.txt", robotsTxt)
	router.GET("/sitemap.xml", sitemapXML)
	router.GET("/globe-preview", earthPreview)

	// The Earth-only preview deliberately does not initialize or query crawler data.
	if amgr == nil {
		router.GET("/", earthPreview)
		return router
	}

	// Page routes. Les anciennes adresses ouvrent la même interface.
	page := func(c *gin.Context) { homepage(c, publicMode) }
	router.GET("/", page)
	router.GET("/en", func(c *gin.Context) { homepageLanguage(c, publicMode, "en") })
	router.GET("/all_nodes", page)
	router.GET("/user_agents", page)

	// Recensement agrégé, sans adresse IP.
	router.GET("/api/census", censusAPI)
	router.GET("/api/history", historyAPI)
	if mainnetMetricsEnabled {
		router.GET("/api/network-metrics", networkMetricsAPI)
	}
	if !publicMode {
		router.POST("/api/search-ip", searchIP)
		router.POST("/api/local-place-ips", localPlaceIPs)
	}
	router.GET("/api/user_agents", api)

	return router
}

func Start(ctx context.Context, listen, privateListen, cookieDomain string, mgr *crawler.Manager, metricsEnabled bool, publicMode bool, requestShutdownChan chan struct{}, shutdownWg *sync.WaitGroup) error {
	amgr = mgr
	domain = cookieDomain
	mainnetMetricsEnabled = metricsEnabled
	publicModeEnabled = publicMode
	if err := startListener(ctx, listen, publicMode, requestShutdownChan, shutdownWg); err != nil {
		return err
	}
	if privateListen != "" {
		return startListener(ctx, privateListen, false, requestShutdownChan, shutdownWg)
	}
	return nil
}

func startListener(ctx context.Context, listen string, publicMode bool, requestShutdownChan chan struct{}, shutdownWg *sync.WaitGroup) error {
	// Create TCP listener.
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", listen)
	if err != nil {
		return err
	}
	log.Printf("Listening on %s", listen)

	srv := http.Server{
		Handler:      newRouter(publicMode),
		ReadTimeout:  5 * time.Second,  // slow requests should not hold connections opened
		WriteTimeout: 60 * time.Second, // hung responses must die
	}

	// Add the graceful shutdown to the waitgroup.
	shutdownWg.Add(1)
	go func() {
		// Wait until shutdown is signaled before shutting down.
		<-ctx.Done()

		// Give the webserver 10 seconds to finish what it is doing.
		timeoutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(timeoutCtx); err != nil {
			log.Printf("Failed to stop webserver cleanly: %v", err)
		} else {
			log.Printf("Webserver stopped")
		}
		shutdownWg.Done()
	}()

	// Start webserver.
	go func() {
		err = srv.Serve(listener)
		// If the server dies for any reason other than ErrServerClosed (from
		// graceful server.Shutdown), log the error and request shutdown.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Unexpected webserver error: %v", err)
			requestShutdownChan <- struct{}{}
		}
	}()

	return nil
}
