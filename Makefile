VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GOBUILD = CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)"
DIST = server/internal/web/dist

.PHONY: all web build lambda test e2e clean

all: build

web: ## build the web app into the server
	rm -rf $(DIST)/assets $(DIST)/index.html $(DIST)/icon.svg
	cd web && npm ci && npm run build

build: web ## the standard server and command line tool
	cd server && $(GOBUILD) -o ../build/trixie ./cmd/trixie

lambda: web ## the same program, packaged for AWS Lambda
	cd server && GOOS=linux GOARCH=arm64 $(GOBUILD) -tags lambda.norpc -o ../build/lambda/bootstrap ./cmd/trixie
	cd build/lambda && rm -f ../lambda.zip && zip -q -X ../lambda.zip bootstrap

test: ## set TRIXIE_TEST_DYNAMODB=http://localhost:8000 to include DynamoDB Local
	cd server && go vet ./... && go test ./...
	cd web && npm run check && npm test

e2e: build ## needs: npx playwright install chromium
	cd e2e && npm ci && npm test

clean:
	rm -rf build $(DIST)/assets $(DIST)/index.html $(DIST)/icon.svg
