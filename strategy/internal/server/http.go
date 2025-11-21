package server

import (
	"fmt"
	"net/http"
	"strategy/internal/config"
	"strategy/internal/handler"
	"strategy/internal/utils"

	"github.com/go-chi/chi/v5"
)

type HTTPServer struct {
	cfg     *config.Config
	handler *handler.StrategyHandler
	log     *utils.Logger
}

func NewHTTPServer(cfg *config.Config, h *handler.StrategyHandler, log *utils.Logger) *HTTPServer {
	return &HTTPServer{
		cfg:     cfg,
		handler: h,
		log:     log,
	}
}

func (s *HTTPServer) Start() error {
	r := chi.NewRouter()

	// middleware
	r.Use(utils.RequestLogger(s.log))
	r.Use(utils.Recoverer)

	// routes
	s.log.Info("Registering routes...")
	r.Post("/strategy/calculate", s.handler.Calculate)
	s.log.Info("Routes registered")

	addr := fmt.Sprintf(":%s", s.cfg.Port)
	s.log.Info("starting HTTP server on " + addr)

	return http.ListenAndServe(addr, r)
}
