package main

import (
	"context"
	"os/signal"
	"syscall"

	ssogrpc "github.com/shitaiv1ck/gateway/internal/core/client/grpc/sso"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	"github.com/shitaiv1ck/gateway/internal/core/repository/redis"
	httpserver "github.com/shitaiv1ck/gateway/internal/core/transport/http/server"
	acchttp "github.com/shitaiv1ck/gateway/internal/features/account/transport/http"
	authhttp "github.com/shitaiv1ck/gateway/internal/features/auth/transport/http"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	log, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		panic(err)
	}

	log.Debug("init redis connection...")
	redis, err := redis.NewRedis(ctx, redis.NewConfigMust())
	if err != nil {
		panic(err)
	}
	defer redis.Close()

	log.Debug("init gRPC client...")
	ssoClient, err := ssogrpc.NewSsoClient(ssogrpc.NewConfigMust())
	if err != nil {
		panic(err)
	}
	defer ssoClient.Close()

	log.Debug("init feature auth...")
	authHTTP := authhttp.NewAuthHTTP(ssoClient)

	log.Debug("init feature account...")
	accountHTTP := acchttp.NewAccountHTTP(ssoClient)

	router := httpserver.NewAPIRouter(httpserver.ApiVersion1)
	router.RegisterRoutes(redis, authHTTP.GetRoutes()...)
	router.RegisterRoutes(redis, accountHTTP.GetRoutes()...)

	log.Debug("init http server...")
	httpServer := httpserver.NewHTTPServer(httpserver.NewConfigMust(), log)
	httpServer.RegisterAPIRouters(router)

	if err := httpServer.Run(ctx); err != nil {
		panic(err)
	}
}
