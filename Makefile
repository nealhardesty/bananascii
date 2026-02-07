.PHONY: help build test test-func run clean lint fmt tidy version increment install

# Default target
help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build both binaries
	@echo "Building bananascii..."
	@go build -o bin/bananascii ./cmd/bananascii
	@echo "Building png2ascii..."
	@go build -o bin/png2ascii ./cmd/png2ascii
	@echo "Build complete! Binaries in ./bin/"

test: ## Run unit tests with race detection
	@echo "Running tests..."
	@go test -race -v ./...

test-func: ## Run functional tests
	@echo "Running functional tests..."
	@if [ ! -f test/test.png ]; then \
		echo "Creating test image..."; \
		mkdir -p test; \
		go run test/create_test_image.go; \
	fi
	@echo "Testing png2ascii..."
	@./bin/png2ascii test/test.png > /dev/null && echo "✓ png2ascii basic test passed"
	@./bin/png2ascii --width 40 --height 20 test/test.png > /dev/null && echo "✓ png2ascii with dimensions test passed"
	@./bin/png2ascii --invert test/test.png > /dev/null && echo "✓ png2ascii inverted test passed"
	@./bin/png2ascii --no-frame test/test.png > /dev/null && echo "✓ png2ascii no-frame test passed"
	@echo "Functional tests complete!"

run: build ## Build and run bananascii (requires PROMPT var)
	@if [ -z "$(PROMPT)" ]; then \
		echo "Error: PROMPT variable is required"; \
		echo "Usage: make run PROMPT='your prompt here'"; \
		exit 1; \
	fi
	@./bin/bananascii "$(PROMPT)"

rundemo: build
	./bin/bananascii "A black maine-coon cat typing on a macbook"

clean: ## Remove build artifacts
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f test/test.png
	@echo "Clean complete!"

lint: ## Run linters (go vet)
	@echo "Running go vet..."
	@go vet ./...
	@echo "Lint complete!"

fmt: ## Format code with gofmt
	@echo "Formatting code..."
	@gofmt -w .
	@echo "Format complete!"

tidy: ## Run go mod tidy
	@echo "Running go mod tidy..."
	@go mod tidy
	@echo "Tidy complete!"

version: ## Display current version
	@grep -E 'const Version = ' version.go | sed 's/.*"\(.*\)".*/\1/'

increment: ## Increment patch version in version.go
	@echo "Incrementing version..."
	@current=$$(grep -E 'const Version = ' version.go | sed 's/.*"\(.*\)".*/\1/'); \
	major=$$(echo $$current | cut -d. -f1); \
	minor=$$(echo $$current | cut -d. -f2); \
	patch=$$(echo $$current | cut -d. -f3); \
	new_patch=$$((patch + 1)); \
	new_version="$$major.$$minor.$$new_patch"; \
	sed -i "s/const Version = \".*\"/const Version = \"$$new_version\"/" version.go; \
	sed -i "s/const Version = \".*\"/const Version = \"$$new_version\"/" cmd/bananascii/main.go; \
	sed -i "s/const Version = \".*\"/const Version = \"$$new_version\"/" cmd/png2ascii/main.go; \
	echo "Version updated: $$current -> $$new_version"

install: build ## Install binaries to $GOPATH/bin
	@echo "Installing binaries..."
	@cp bin/bananascii $(GOPATH)/bin/
	@cp bin/png2ascii $(GOPATH)/bin/
	@echo "Installation complete! Binaries installed to $(GOPATH)/bin/"
