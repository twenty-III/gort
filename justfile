run:
	@go run cmd/main.go

test:
    @go test ./...

bench:
    @go test -bench=. -benchmem -run='^$' ./...

sample name:
	@mkdir -p samples
	@cp out/image.png "samples/{{name}}.png"
