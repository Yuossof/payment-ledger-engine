package server

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Yuossof/internal/api/http/router"
	"github.com/Yuossof/internal/config"
	"github.com/Yuossof/internal/pkg/token"
)

type Server struct {
	httpServer *http.Server
}

func New(cfg *config.Config, deps *Dependencies, tokenManager *token.Manager) *Server {
	handler := router.New(deps.Handlers, tokenManager)

	return &Server{
		httpServer: &http.Server{
			Addr:              ":" + cfg.Port,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	fmt.Println("server is running on:", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}
