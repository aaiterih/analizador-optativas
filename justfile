install:
	go mod download
	go install gotest.tools/gotestsum@v1.13.0

check:
	gofmt -e . > /dev/null

test:
	`go env GOPATH`/bin/gotestsum -- ./...
