.PHONY: run proto db-up db-down

run:
	go run ./cmd/api

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		internal/delivery/grpc/proto/item_ingredient.proto

db-up:
	docker compose up -d

db-down:
	docker compose down
