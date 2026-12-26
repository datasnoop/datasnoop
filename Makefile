.PHONY: build test unit-test contract-test integration-test race-test fuzz-seed-test frontend-test system-smoke architecture-check format-check go-format-check openspec-validate migration-verify index-verify persistence-verify database-verify e2e-test demo-verify workload-verify workload-report-verify failure-injection-verify token-check token-drift-check figma-check quality-go quality-lounge quality-design quality collection-check

build:
	go build ./apps/api/... ./sdk/go/... && cd apps/lounge && npm run build

test: unit-test contract-test frontend-test

unit-test:
	go test ./apps/api/... ./sdk/go/...

contract-test:
	cd apps/api && go test . -run '^TestOTLPFixtures|^TestRetransmissionFixture'

database-verify: migration-verify index-verify persistence-verify e2e-test

integration-test: database-verify

race-test:
	bash scripts/verify-race.sh

fuzz-seed-test:
	go test -run '^Fuzz' ./apps/api/... ./sdk/go/...

frontend-test:
	cd apps/lounge && npm test

go-format-check:
	@files="$$(gofmt -l apps/api sdk/go)" || exit 1; \
	if [ -n "$$files" ]; then echo "run gofmt on: $$files" >&2; exit 1; fi

format-check: go-format-check
	cd apps/lounge && npm run format:check

openspec-validate:
	openspec validate --all --strict

migration-verify:
	bash scripts/verify-migrations.sh

index-verify:
	bash scripts/verify-indexes.sh

persistence-verify:
	bash scripts/verify-persistence.sh

# The end-to-end tests run the demonstration application against the server.
demo-verify: e2e-test

workload-verify:
	go test ./apps/api/internal/workload

workload-report-verify:
	go test ./apps/api/internal/workload -run TestReportsMakeOverloadAndRecoveryExplicit

failure-injection-verify:
	bash scripts/verify-failure-injection.sh

system-smoke:
	bash scripts/verify-system-smoke.sh

e2e-test:
	bash scripts/verify-e2e.sh

architecture-check:
	bash scripts/verify-architecture.sh

token-check:
	python3 design/tokens/check_tokens.py

token-drift-check:
	python3 design/tokens/build_tokens.py --check

figma-check:
	cd tools/figma-plugin && npm test && npm run typecheck

quality-go: go-format-check architecture-check collection-check
	go vet ./apps/api/... ./sdk/go/...
	bash scripts/verify-race.sh

# The collection is outside the Go module, so the test cache cannot see changes to it.
collection-check:
	go test -count=1 ./apps/api/cmd/datasnoop -run '^TestCollection|^TestProtoFiles'

quality-lounge:
	cd apps/lounge && npm run format:check && npm test && npm run build

quality-design: token-check token-drift-check figma-check

quality: quality-go quality-lounge quality-design database-verify openspec-validate
