.PHONY: up down reset logs test generate psql db run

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

# PostgreSQL only, published on localhost:5433, for running the bot on the host
db:
	docker compose up -d postgres
	@until docker compose exec -T postgres pg_isready -U bakery -q; do sleep 1; done

# The bot on the host with config/dev.yaml; stops the bot container so port 8090 is free
run: db
	-docker compose stop bot
	mkdir -p exchange/inbound
	CONFIG_PATH=config/dev.yaml go run ./cmd/bot
