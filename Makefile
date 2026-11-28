.PHONY: test vet fuzz check

FUZZTIME ?= 30s

# Unit tests.
test:
	go test -count=1 ./...

vet:
	go vet ./...

# Every fuzz target for FUZZTIME, one at a time.
fuzz:
	for dir in $$(grep -rl --include='*_test.go' '^func Fuzz' . | xargs -n1 dirname | sort -u); do \
		for f in $$(grep -ho '^func Fuzz[A-Za-z0-9_]*' $$dir/*_test.go | cut -c6-); do \
			go test -run '^$$' -fuzz "^$$f\$$" -fuzztime $(FUZZTIME) $$dir || exit 1; \
		done; \
	done

# Everything AGENTS.md asks before finishing.
check:
	test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	$(MAKE) vet test
	go -C .agents/skills/check-test-rules run . "$(CURDIR)"
