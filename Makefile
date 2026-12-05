.PHONY: dev-backend dev-frontend build

dev-backend:
	cd backend && go run ./cmd/bentopacker -serve -port 8080

dev-frontend:
	cd frontend && npm install && npm run dev

build:
	cd frontend && npm install && npm run build
	cd backend && go build -o ../bin/bento ./cmd/bento