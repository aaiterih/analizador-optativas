install:
	go mod download
	go install gotest.tools/gotestsum@latest

check:
	gofmt -e . > /dev/null

test:
	`go env GOPATH`/bin/gotestsum -- ./...
