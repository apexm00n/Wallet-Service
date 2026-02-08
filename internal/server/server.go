package server

import (
	"wallet-service/internal/handler"
	"wallet-service/internal/infra/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
)

type Server struct {
	app *fiber.App
	log zerolog.Logger
}

func New(h *handler.WalletHandler, log zerolog.Logger) *Server {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})
	app.Use(middleware.RequestMetrics(log))

	api := app.Group("/api/v1")
	
	api.Post("/wallet", h.PostWallet)
	api.Get("/wallets/:id", h.GetWallet)
	api.Post("/wallets", h.CreateWallet)

	return &Server{
		app: app,
		log: log,
	}
}

func (s *Server) Start(addr string) error {
	s.log.Info().Str("addr", addr).Msg("starting http server")
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}