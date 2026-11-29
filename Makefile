.PHONY: dev generate

generate:
	go tool templ generate

dev: generate
	go run ./cmd/api