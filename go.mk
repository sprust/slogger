# Ignore PHP Composer's root vendor/ directory while PHP and Go coexist in root.
export GOFLAGS := -mod=readonly
GO_PACKAGES := ./cmd/... ./internal/... ./pkg/...

go-run:
	go run ./cmd/receiver/main.go ${c}

go-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/receiver ./cmd/receiver/main.go \
		&& chmod +x ./bin/receiver

go-bin-start:
	./bin/receiver ${c}

go-stats-run:
	go run ./cmd/stats/main.go

go-stats-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/stats ./cmd/stats/main.go \
		&& chmod +x ./bin/stats

go-stats-bin-start:
	./bin/stats ${c}

go-http-run:
	go run ./cmd/http/main.go ${c}

go-http-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/http ./cmd/http/main.go \
		&& chmod +x ./bin/http

go-http-bin-start:
	./bin/http ${c}

go-console-run:
	go run ./cmd/console/main.go ${c}

go-console-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/console ./cmd/console/main.go \
		&& chmod +x ./bin/console

go-console-bin-start:
	./bin/console ${c}

go-cron-run:
	go run ./cmd/cron/main.go ${c}

go-cron-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/cron ./cmd/cron/main.go \
		&& chmod +x ./bin/cron

go-cron-bin-start:
	./bin/cron ${c}

go-worker-run:
	go run ./cmd/worker/main.go ${c}

go-worker-build:
	CGO_ENABLED=0 GOOS=linux go build -v -a -o ./bin/worker ./cmd/worker/main.go \
		&& chmod +x ./bin/worker

go-worker-bin-start:
	./bin/worker ${c}

go-jet-gen:
	go run ./cmd/jetgen/main.go

go-test:
	go test $(GO_PACKAGES) ${c}

go-test-integration:
	go test -p 1 -tags=integration $(GO_PACKAGES) ${c}

go-vet:
	go vet $(GO_PACKAGES)

go-fmt:
	gofmt -w cmd internal pkg

go-check:
	make -f go.mk go-vet
	make -f go.mk go-test
