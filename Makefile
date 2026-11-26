.PHONY: up down reset logs test generate psql

up:
	mkdir -p exchange/inbound
	docker compose up -d --build

down:
	docker compose down

# Also drops the database and everything in exchange/
reset:
	docker compose down -v
	docker run --rm -v $(CURDIR)/exchange:/exchange alpine:3.21 sh -c 'rm -rf /exchange/*'

logs:
	docker compose logs -f bot

test:
	go test ./... -count=1

# Writes the sample task files into exchange/inbound
generate:
	go run ./cmd/generator

psql:
	docker compose exec postgres psql -U bakery bakery
