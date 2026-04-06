run:
	air

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v -cover

test-unit:
	go test ./internal/... -v

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down 1

migrate-drop:
	migrate -path migrations -database "$$DATABASE_URL" drop

wire:
	cd internal/config && wire

lint:
	golangci-lint run ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f backend

tidy:
	go mod tidy
