SERVICE_VERSION := v1.0.0
SERVICE_NAME := golang-test

run:
	go run cmd/app/main.go

deploy:
	@echo "Build golang as binary..."
	docker build -f build/Dockerfile -t ${SERVICE_NAME}:${SERVICE_VERSION} .
	@echo "Successfully build as binary..."