# Define the main application file
MAIN_FILE=main.go

# Define the Go module name (replace with your actual module name)
MODULE_NAME=smi-case-management-api

# Define env variable (default value "development")
env ?=

# Default target
.PHONY: all
all: swag run

# Target to generate Swagger documentation
.PHONY: swag
swag:
	@echo "Generating Swagger documentation..."
	@swag init -g $(MAIN_FILE)

# Target to run the application
.PHONY: run
run:
	@echo "Running the application..."
	@go run $(MAIN_FILE)

# Target to generate Swagger documentation and run the application
.PHONY: dev
dev:
	@echo "Generating Swagger documentation..."
	@swag init -g $(MAIN_FILE)
	@echo "Running the application..."
	@go run $(MAIN_FILE)

# Target to tidy up the Go modules
.PHONY: tidy
tidy:
	@echo "Tidying up Go modules..."
	@go mod tidy

# Target to clean up the generated files (optional)
.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm -rf docs

# Target to install swag CLI (if it's not already installed)
.PHONY: install_swag
install_swag:
	@echo "Installing swag CLI..."
	@go install github.com/swaggo/swag/cmd/swag@latest

# Target to build the application
.PHONY: build
build:
	@echo "Building the application..."
	@go build -o app $(MAIN_FILE)

# Target to watch for changes and auto-restart the application using air
.PHONY: watch
watch:
	@echo "Starting air to watch for changes..."
	@air -c air.toml

# Target to deploy
.PHONY: deploy
deploy:
ifeq ($(strip $(env)),)
	@echo "Failed: Environment variable 'env' is not set. Please provide a valid environment (e.g., 'development', 'staging', 'production')."
	@exit 1
else
	@if [ "$(env)" = "development" ] || [ "$(env)" = "staging" ] || [ "$(env)" = "production" ]; then \
		echo "Deploying to $(env) environment..."; \
		echo "Copy .env.$(env) to .env"; \
		cp .env.$(env) .env; \
		echo "Building docker image..."; \
		docker compose build; \
		echo "Running docker compose..."; \
		docker compose up -d; \
		echo "Finished"; \
	else \
		echo "Failed: Environment variable 'env' is not valid. Please provide a valid environment (e.g., 'development', 'staging', 'production')."; \
		exit 1; \
	fi
endif

# Target to stops running containers without removing them
.PHONY: stop
stop:
	@echo "Starting stop running containers..."
	@docker compose stop

# Target to remove existing containers
.PHONY: remove
remove:
	@read -p "Are you sure you want to remove the container(s)? [y/N]: " confirmation; \
	if [ "$$confirmation" = "y" ] || [ "$$confirmation" = "Y" ]; then \
		echo "Removing containers..."; \
		docker compose down --volumes --remove-orphans; \
		echo "Containers completely removed."; \
	else \
		echo "Operation cancelled."; \
	fi