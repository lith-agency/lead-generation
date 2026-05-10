.PHONY: dev-ui dev-api install start

install:
	@echo "Installing Frontend Dependencies..."
	cd frontend && npm install
	@echo "Installing Backend Dependencies..."
	cd backend && go mod tidy
	@echo "Installing Python Dependencies..."
	cd workers/linkedin && python3 -m venv venv && ./venv/bin/pip install -r requirements.txt

dev-ui:
	cd frontend && npm run dev

dev-api:
	cd backend && go run main.go

# Menjalankan keduanya secara paralel
start:
	make -j 2 dev-ui dev-api