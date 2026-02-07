package server

import (
	"wallet-service/internal/handler"

	"github.com/rs/zerolog"
)

type Server struct {
	handler *handler.WalletHandler
	addr    string
	log     zerolog.Logger
}

func New(h *handler.WalletHandler, addr string, log zerolog.Logger) *Server {
	return &Server{handler: h, addr: addr, log: log}
}
