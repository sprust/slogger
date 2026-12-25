run:
	go run ./cmd/receiver/main.go ${c}

build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/receiver ./cmd/receiver/main.go \
		&& chmod +x ./bin/receiver

bin-start:
	./bin/receiver ${c}

stats-run:
	go run ./cmd/stats/main.go

stats-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/stats ./cmd/stats/main.go \
		&& chmod +x ./bin/stats

stats-bin-start:
	./bin/stats ${c}

http-run:
	go run ./cmd/http/main.go ${c}

http-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/http ./cmd/http/main.go \
		&& chmod +x ./bin/http

http-bin-start:
	./bin/http ${c}

console-run:
	go run ./cmd/console/main.go ${c}

console-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/console ./cmd/console/main.go \
		&& chmod +x ./bin/console

console-bin-start:
	./bin/console ${c}

jet-gen:
	go run ./cmd/jetgen/main.go

test:
	go test ./... ${c}

test-integration:
	go test -tags=integration ./... ${c}

vet:
	go vet ./...

fmt:
	gofmt -w .

check:
	make vet
	make test
