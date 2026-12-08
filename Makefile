.PHONY: dev-infra down

dev-infra:
	docker compose up -d --wait postgres redis seaweedfs

down:
	docker compose down
