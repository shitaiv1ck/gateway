# API Gateway

API Gateway для пет-проекта (пока не знаю какого)

## Структура проекта

```
gateway
├─ Makefile
├─ README.md
├─ cmd
│  └─ gateway
│     └─ main.go
├─ go.mod
├─ go.sum
└─ internal
   ├─ core
   │  ├─ client
   │  │  └─ grpc
   │  │     └─ sso
   │  │        ├─ client.go
   │  │        └─ config.go
   │  ├─ domain
   │  │  └─ session.go
   │  ├─ errors
   │  │  └─ errors.go
   │  ├─ logger
   │  │  ├─ config.go
   │  │  └─ logger.go
   │  ├─ repository
   │  │  └─ redis
   │  │     ├─ config.go
   │  │     └─ redis.go
   │  ├─ transport
   │  │  └─ http
   │  │     ├─ middleware
   │  │     │  ├─ common.go
   │  │     │  ├─ middleware.go
   │  │     │  └─ private.go
   │  │     ├─ response
   │  │     │  └─ response.go
   │  │     └─ server
   │  │        ├─ config.go
   │  │        ├─ route.go
   │  │        ├─ router.go
   │  │        └─ server.go
   │  └─ utils
   │     └─ context.go
   └─ features
      └─ auth
         └─ transport
            └─ http
               ├─ auth_http.go
               ├─ login.go
               ├─ logout.go
               ├─ refresh.go
               └─ register.go

```