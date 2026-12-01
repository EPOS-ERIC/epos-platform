.PHONY: test vet run build

test:
	go test ./...

vet:
	go vet ./...

run:
	go run .

build: test
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o plugin .
