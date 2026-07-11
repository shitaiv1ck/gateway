include .env
export

export PROJECT_ROOT=${shell pwd}

gateway-run:
	@go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/gateway/main.go