export GOEXPERIMENT=greenteagc
export CGO_ENABLED=0
export BUILD_DATE=$(shell date +"%Y-%m-%d")
all: lint build

build:
	@echo "Compiling source files..."
	go build -o bin/dac -tags netgo,osusergo -ldflags="-s -w -X main.version=$(RPM_PACKAGE_VERSION) -X main.date=$(BUILD_DATE)" cmd/dac/main.go

production-build:
	@echo "Compiling source files for production..."
	go build -o bin/dac -mod=vendor -pgo ./default.pgo -tags netgo,osusergo -ldflags="-s -w -X main.version=$(RPM_PACKAGE_VERSION) -X main.date=$(BUILD_DATE)" cmd/dac/main.go

lint:
	@echo "Running linter..."
	golangci-lint run ./...

clean:
	@echo "Cleaning up..."
	rm bin/dac

start-dev-db:
	@echo "Starting development database..."
	podman run --rm -d --name clickhouse  --ulimit nofile=262144:262144 -p 9000:9000 -p 8123:8123 -e CLICKHOUSE_PASSWORD=1234 docker.io/clickhouse/clickhouse-server

stop-dev-db:
	@echo "Stopping development database..."
	podman stop clickhouse

test: test-interactive vulnerability-check

test-non-interactive:
	@echo "Running tests..."
	go test ./... -cover

test-interactive:
	@echo "Running tests..."
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	xdg-open coverage.html

generate-mocks:
	@echo "Generating mocks..."
	go generate ./internal/mocks

vulnerability-check:
	@echo "Running vulnerability check..."
	govulncheck ./...
