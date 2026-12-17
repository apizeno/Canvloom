.PHONY: help test typecheck build check e2e motion-q0

help:
	@echo "Available targets: test typecheck build check e2e motion-q0"

test:
	go test ./...

typecheck:
	cd frontend && pnpm typecheck

build:
	go build ./cmd/server
	cd frontend && pnpm build

check:
	python scripts/check_version_consistency.py
	go test ./...
	go build ./cmd/server
	cd frontend && pnpm build
	python scripts/test_motion_q0.py

e2e:
	python scripts/e2e_smoke.py

motion-q0:
	python scripts/motion_q0_benchmark.py archive --archive-screenshot --allow-runtime-drift --out data/motion-quality/q0-local-run
