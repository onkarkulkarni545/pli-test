package api

import (
	"nbf-api/config"
	"nbf-api/internal/api/handlers"
	"nbf-api/internal/api/middleware"
	"nbf-api/internal/api/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	router *gin.Engine
	db     *gorm.DB
	config *config.Config
}

func NewServer(db *gorm.DB, cfg *config.Config) *Server {
	// Set Gin mode based on environment
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	
	// Global middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS(cfg.AllowedOrigins))
	router.Use(middleware.RequestID())

	server := &Server{
		router: router,
		db:     db,
		config: cfg,
	}

	// Initialize handlers
	h := handlers.NewHandlers(db, cfg)

	// Setup routes
	routes.SetupRoutes(router, h)

	return server
}

func (s *Server) Start(addr string) error {
	return s.router.Run(addr)
}