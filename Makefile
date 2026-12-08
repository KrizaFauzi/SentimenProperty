.PHONY: dev-infra down dev-be

dev-infra:
	docker compose up -d --wait postgres redis seaweedfs

down:
	docker compose down

dev-be:
	cd backend && set -a && . ../.env && set +a && go tool air
