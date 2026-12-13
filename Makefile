.PHONY: build proto test run
build:
	go build -o bin/goyoutube ./cmd/goyoutube
	go build -o bin/goyoutube-get ./cmd/goyoutube-get
proto:
	PATH="$$PATH:$$(go env GOPATH)/bin" buf generate
test:
	go vet ./... && go test ./...
run: build
	./bin/goyoutube
