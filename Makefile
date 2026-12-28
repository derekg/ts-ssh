.PHONY: test test-integration check release

test:
	go mod verify
	go vet ./...
	go test -race ./...

test-integration:
	sh integration/run.sh

check: test test-integration
	govulncheck ./...

release: check
	./build-release.sh
