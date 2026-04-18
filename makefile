APP_NAME=RAGpilot

run:
	@echo "running ${APP_NAME}......"
	@go run main.go 

test:
	@echo "running all test file......"
	@go test -v ./test/..