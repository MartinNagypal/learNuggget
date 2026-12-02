package main

import (
	"backend/functions"
	"backend/routes"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	initDbErr := functions.InitDb()
	if initDbErr != nil {
		functions.LogError(functions.GetFile(), initDbErr)
		return
	}

	initTablesErr := functions.InitTables()
	if initTablesErr != nil {
		functions.LogError(functions.GetFile(), initTablesErr)
		return
	}

	functions.StartSessionCleanup()
	functions.StartBackups()

	var router *gin.Engine
	if functions.IsProduction {
		// Release mode and no access log: Gin's logger writes every IP address
		// to stdout, and the privacy policy promises not to keep them.
		gin.SetMode(gin.ReleaseMode)
		router = gin.New()
		router.Use(gin.Recovery())
	} else {
		router = gin.Default()
	}

	// Only trust X-Forwarded-For from our own reverse proxy (Caddy),
	// otherwise anyone could fake their IP with that header.
	proxyErr := router.SetTrustedProxies(functions.TrustedProxies())
	if proxyErr != nil {
		functions.LogError(functions.GetFile(), proxyErr)
		return
	}

	// CORS is only needed when the frontend runs on another origin. Behind
	// Caddy or in Docker both share one origin, so the list may be empty
	// (cors.New panics on an empty list).
	allowedOrigins := functions.AllowedOrigins()
	if len(allowedOrigins) > 0 {
		router.Use(cors.New(cors.Config{
			AllowOrigins: allowedOrigins,
			AllowMethods: []string{
				"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
			},
			AllowHeaders: []string{
				"Origin", "Content-Type", "Authorization",
			},
		}))
	}

	routes.FlashcardRoutes(router)
	routes.CollectionRoutes(router)
	routes.AuthRoutes(router)
	routes.GroupRoutes(router)
	routes.SocialRoutes(router)
	routes.AdminRoutes(router)

	var routerErr error
	staticDir := functions.StaticDir()
	if staticDir == "" {
		// Development / Caddy setup: only the API, without /api prefix
		routerErr = router.Run(functions.ListenAddr())
	} else {
		// Docker image: API under /api plus the built frontend
		routerErr = http.ListenAndServe(functions.ListenAddr(), functions.NewAppHandler(router, staticDir))
	}
	if routerErr != nil {
		log.Fatal(routerErr)
		return
	}
}
