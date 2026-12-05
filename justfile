run:
	@go run cmd/main.go

test:
    @go test ./...

bench:
    @go test -bench=. -benchmem -run='^$' ./...

sample name:
	@mkdir -p gallery
	@cp out/image.png "gallery/{{name}}.png"
