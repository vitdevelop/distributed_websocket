package server

import (
	"context"
	"distributedwebsocket/app/server/handler"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
)

type Server struct {
	*http.Server
}

func NewServer(ctx context.Context) *Server {
	http.HandleFunc("/", handler.HandleDefaultPage)
	http.HandleFunc("/healthz", handler.HandleHealthz)
	http.Handle("/{filename}", http.FileServer(http.Dir("./www")))
	http.Handle("/heroes/{filename}", http.FileServer(http.Dir("./www")))
	http.HandleFunc("/ws", handler.HandleWs)

	return &Server{
		Server: &http.Server{
			Addr: ":8080",
			BaseContext: func(_ net.Listener) context.Context {
				return ctx
			},
		},
	}
}

func (s *Server) Run() {
	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()

	slog.Info(fmt.Sprintf("Server started at %s", s.Addr))
}
