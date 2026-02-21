run:
	@go run ./cmd/main.go

migrate-up:
	@migrate -path ./schema -database ${DB_CONN_STR} up

migrate-version:
	@migrate -path ./schema -database ${DB_CONN_STR} version

migrate-down:
	@migrate -path ./schema -database ${DB_CONN_STR} down
