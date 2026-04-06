.PHONY: build dev run clean frontend backend

# Default target
build: frontend backend

# Build React frontend
frontend:
	cd web && npm run build

# Build Go backend
backend:
	cd server && go build -o ../ccexec_view .

# Run in production mode (serves embedded frontend)
run: build
	./ccexec_view

# Run in development mode (Go + Vite dev server)
dev:
	@echo "Starting Claude Execution View in dev mode..."
	@echo "Make sure Vite dev server is running: cd web && npm run dev"
	CCEXEC_DEV=true ./ccexec_view

# Build Go only (no frontend)
go-build:
	cd server && go build -o ../ccexec_view .

# Clean build artifacts
clean:
	rm -f ccexec_view
	rm -rf web/dist
