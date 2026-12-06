BINARY_NAME=bento
DIST_DIR=bin
EMBED_DIR=backend/internal/server/ui_dist

.PHONY: all clean build-ui build-bin build

all: build

# 1. Compila a interface React + Vite para produção
build-ui:
	cd frontend && npm install && npm run build
	rm -rf $(EMBED_DIR)
	mkdir -p $(EMBED_DIR)
	cp -r frontend/dist/* $(EMBED_DIR)/

# 2. Compila o executável Go com a Web UI embarcada (-ldflags="-s -w" reduz o tamanho do binário)
build-bin:
	mkdir -p $(DIST_DIR)
	cd backend && go mod tidy && go build -ldflags="-s -w" -o ../$(DIST_DIR)/$(BINARY_NAME) ./cmd/bentopacker

# Build completo do MVP v1 (Single Binary)
build: build-ui build-bin
	@echo "Build concluído! Execute: ./$(DIST_DIR)/$(BINARY_NAME)"

# Builds multiplataforma opcionais
build-all: build-ui
	mkdir -p $(DIST_DIR)
	cd backend && GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ../$(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/bento
	cd backend && GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o ../$(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/bento
	cd backend && GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ../$(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/bento

clean:
	rm -rf $(DIST_DIR) $(EMBED_DIR)/*
	touch $(EMBED_DIR)/.gitkeep