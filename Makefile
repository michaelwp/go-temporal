.PHONY: worker-run worker-build worker-build-run temporal-start client-build client-run client-build-run run-all

worker-build:
	@echo "Building worker..."
	@go build -o bin/worker cmd/worker/main.go

worker-run:
	@echo "Running worker..."
	@./bin/worker

worker-build-run: worker-build worker-run

temporal-start:
	@echo "Starting Temporal server..."
	@temporal server start-dev

client-build:
	@echo "Building client..."
	@go build -o bin/client cmd/client/main.go

client-run:
	@echo "Running client..."
	@./bin/client

client-build-run: client-build client-run

run-all:
	@echo "Starting all services concurrently..."
	@$(MAKE) temporal-start & \
	$(MAKE) worker-build-run & \
	$(MAKE) client-build-run & \
	wait