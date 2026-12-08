# Semua target dijalankan dari root repo. Mode dev native butuh .env (cp .env.example .env).
.PHONY: up down logs dev-infra dev-be dev-ml-api dev-ml-worker dev-fe lint test

# Full stack (7 container, image production-like)
up:
	docker compose up -d --build --wait

down:
	docker compose down

# Ikuti log container. Semua layanan: make logs; satu/lebih: make logs S="backend ml-worker"
logs:
	docker compose logs -f --tail=100 $(S)

# Dev harian: infra di Docker, aplikasi native dengan hot reload
dev-infra:
	docker compose up -d --wait postgres redis seaweedfs

dev-be:
	cd backend && set -a && . ../.env && set +a && go tool air

dev-ml-api:
	cd ml && set -a && . ../.env && set +a && uv run uvicorn ml.api:app --reload --port 8000

dev-ml-worker:
	cd ml && set -a && . ../.env && set +a && uv run python -m ml.worker

dev-fe:
	cd frontend && bun run dev

lint:
	cd backend && test -z "$$(gofmt -l .)" && go vet ./...
	cd ml && uv run ruff check . && uv run ruff format --check .
	cd frontend && bun run check

test:
	cd backend && go test ./...
	cd ml && uv run pytest -q
	cd frontend && bun run test
