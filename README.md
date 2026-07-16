# API Gateway

API Gateway для пет-проекта (пока не знаю какого)

## Доступные API

- POST /auth/register - регистрация нового пользователя
- POST /auth/login - аутентификация с выдачей access и refresh токенов
- POST /auth/refresh - обновление access токена с помощью refresh токена
- POST /auth/logout - выход пользователя из системы (удаление текущей сессии + отправка валидного access токена в черный список)
- PATCH /account/change-email - смена почты + удаление всех действующих сессий
- PATCH /account/change-password - смена пароля + удаление всех действующих сессий

## gRPC-контракты 

Данный API Gateway является gRPC-клиентом для следующих .proto контрактов:

- [sso.proto](https://github.com/shitaiv1ck/protos/blob/master/proto/sso/sso.proto)

## Структура проекта

```
gateway
├─ Makefile
├─ README.md
├─ cmd
│  └─ gateway
│     └─ main.go
├─ docker-compose.yaml
├─ docs
│  ├─ docs.go
│  ├─ swagger.json
│  └─ swagger.yaml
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
      ├─ account
      │  └─ transport
      │     └─ http
      │        ├─ acc_http.go
      │        ├─ change_email.go
      │        └─ change_password.go
      └─ auth
         └─ transport
            └─ http
               ├─ auth_http.go
               ├─ login.go
               ├─ logout.go
               ├─ refresh.go
               └─ register.go

```
