DATE := $(shell date +%Y)
FUZZTIME ?= 5s
FUZZPROCS ?= 4
BENCHTIME ?= 1s

##@ Helpers
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34mocpp16types\033[0m\tCopyright (c) ${DATE} Alexis Sanchez\n \n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Testing
test: ## Run all tests starting with "Test" and collect coverage.
	@echo "\n--- \033[1;32mExecute Unit Test\033[0m ---"
	@rm -rf reports && mkdir -p reports
	@go clean -cache -testcache -modcache
	@go test -mod=readonly \
		-coverpkg=$$(go list ./... | grep -v -e /tests -e tests_ | tr '\n' ',' | sed 's/,$$//') \
		-coverprofile=reports/coverage.out \
		-v ./... >reports/test.txt
	@echo "\n--- \033[32mCoverage Percentage\033[0m:"
	@go tool cover -func=reports/coverage.out | tail -1 | awk -F" " '{print $$NF}'

test-coverage: test ## Generate and open a detailed HTML coverage report in the default browser.
	@go tool cover -html=reports/coverage.out -o reports/coverage.html
	@open -a "Google Chrome" reports/coverage.html

test-example: ## Run documentation-based example tests to verify correctness of usage examples.
	@echo "\n--- \033[1;32mTest Examples\033[0m ---"
	@go test -mod=readonly -v -run '^Example' ./...

test-all: lint test test-example test-fuzz test-race

test-fuzz: ## Run fuzzers (requires Go 1.20+); uses fuzz build tag.
	@echo "\n--- \033[1;32mRun fuzzers\033[0m ---"
	@go vet -tags=fuzz ./tests_fuzz
	@FUZZES=$$(go test -tags=fuzz -list Fuzz ./tests_fuzz | grep '^Fuzz'); \
	if [ -z "$$FUZZES" ]; then \
		echo "No fuzz tests found"; \
	else \
		for fuzz in $$FUZZES; do \
			echo "\n>>> Fuzzing $$fuzz"; \
			GOMAXPROCS=$(FUZZPROCS) go test -tags=fuzz -run=^$$ -fuzz=^$$fuzz$$ -fuzztime=$(FUZZTIME) ./tests_fuzz || exit $$?; \
		done; \
	fi

test-race: ## Run full test suite with the race detector enabled (race tag optional).
	@echo "\n--- \033[1;32mRun race detector\033[0m ---"
	@go test -race -tags=race ./...

test-bench: ## Run benchmarks (./tests_benchmark, bench build tag) and save results to reports/bench.txt.
	@echo "\n--- \033[1;32mRun benchmarks\033[0m ---"
	@mkdir -p reports
	@go test -tags=bench -run=^$$ -bench=. -benchmem -benchtime=$(BENCHTIME) ./tests_benchmark >reports/bench.txt; \
	status=$$?; cat reports/bench.txt; exit $$status

##@ API changes
MODULE := github.com/aasanchez/ocpp16types
API_BASE ?= origin/master
APIDIFF ?= go run golang.org/x/exp/cmd/apidiff@latest
GORELEASE ?= go run golang.org/x/exp/cmd/gorelease@latest

api-diff: ## List exported API changes compared with API_BASE (a git ref, default origin/master). Reports only.
	@mkdir -p reports
	@git worktree remove --force reports/api-base >/dev/null 2>&1 || true
	@git worktree add --quiet --detach reports/api-base $(API_BASE)
	@(cd reports/api-base && $(APIDIFF) -m -w ../api-base.export $(MODULE)); \
	status=$$?; \
	if [ $$status -eq 0 ]; then $(APIDIFF) -m reports/api-base.export $(MODULE); status=$$?; fi; \
	git worktree remove --force reports/api-base; \
	exit $$status

release-check: ## List exported API changes since the latest release and suggest the next version. Reports only.
	@$(GORELEASE)

##@ Code Style and Static Analysis
lint: ## Run static analysis, vetting, and linting using golangci-lint and other tools.
	@mkdir -p reports
	@golangci-lint cache clean || true
	@golangci-lint --config golangci.yml run ./... 2>&1 | tee reports/golangci-lint.txt
	@go vet ./... > reports/govet.json 2>&1
	@staticcheck ./... > reports/staticcheck 2>&1

format: ## Format Go code to maintain consistent styling across the codebase.
	@rg --files -g '*.go' | xargs gci write
	@rg --files -g '*.go' | xargs gofumpt -l -w
	@rg --files -g '*.go' | xargs golines -w
	@gofmt -w .

##@ Documentation
pkgsite: ## Start a local pkgsite server to browse Go documentation interactively.
	@echo "Stopping any running pkgsite processes..."
	@pkill pkgsite || true
	@echo "Tidying up Go modules..."
	@go mod tidy
	@echo "Launching pkgsite in the background..."
	@nohup pkgsite -http=:8080 . > /dev/null 2>&1 &
	@echo "pkgsite server started. You can view the documentation at http://localhost:8080/github.com/aasanchez/ocpp16types"
	@open -a "Google Chrome" http://localhost:8080/github.com/aasanchez/ocpp16types
