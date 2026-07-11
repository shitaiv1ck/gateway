package main

import (
	"context"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpserver "github.com/shitaiv1ck/gateway/internal/core/transport/http/server"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	log, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		panic(err)
	}

	log.Debug("init http server...")

	router1 := http.NewServeMux()
	router1.Handle("GET /hi", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hi"))
	}))
	route2 := http.NewServeMux()
	route2.Handle("GET /hello", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	}))

	httpServer := httpserver.NewHTTPServer(httpserver.NewConfigMust(), log)
	if err := httpServer.Run(ctx); err != nil {
		panic(err)
	}
}
