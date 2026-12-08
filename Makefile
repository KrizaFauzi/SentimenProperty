.PHONY: dev-infra down dev-be dev-ml-api dev-ml-worker dev-fe

dev-infra:
	docker compose up -d --wait postgres redis seaweedfs

down:
	docker compose down

dev-be:
	cd backend && set -a && . ../.env && set +a && go tool air

dev-ml-api:
	cd ml && set -a && . ../.env && set +a && uv run uvicorn ml.api:app --reload --port 8000

dev-ml-worker:
	cd ml && set -a && . ../.env && set +a && uv run python -m ml.worker

dev-fe:
	cd frontend && bun run dev
