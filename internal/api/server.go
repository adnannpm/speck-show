package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Server struct {
	Router *gin.Engine
	Server *http.Server
}

type ServerConfig struct {
	Bind 		string
	Port 		string
	ConfigPath 	string
}

func NewServer(cfg ServerConfig) *Server {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	server := &Server{
		Router: router,
		Server: &http.Server{
			Addr: fmt.Sprintf("%s:%s", cfg.Bind, cfg.Port),
			Handler: router.Handler(),
			ReadTimeout: 30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout: 30 * time.Second,
		},
	}

	server.setupRoutes()
	return server
}

func (s *Server) Start () error {
	fmt.Printf("Starting server on %s\n", s.Server.Addr)

	if err := s.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %v", err)
	}

	return nil
}

func (s *Server) setupRoutes(){
	api := s.Router.Group("/api/speck-checker")
	api.GET("/scan", s.GetDataChecker)
}