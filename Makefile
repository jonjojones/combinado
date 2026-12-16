.DEFAULT_GOAL := help
ifneq (,$(wildcard .env))
include .env
export
endif

DATABASE_URL ?= postgres://agreements:local-dev-only@127.0.0.1:55432/agreements?sslmode=disable
export DATABASE_URL

.PHONY: help db db-stop migrate migrate-status api api-generate api-check score-check web web-check ios-generate ios-project ios-check ios-live-test android-check android-live-test

JAVA_HOME ?= /opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home
ANDROID_HOME ?= $(HOME)/Library/Android/sdk
ANDROID_GRADLE = cd apps/android && JAVA_HOME='$(JAVA_HOME)' ANDROID_HOME='$(ANDROID_HOME)' ./gradlew --console=plain

IOS_DESTINATION ?= platform=iOS Simulator,name=iPhone 16 Pro
IOS_XCODEBUILD = cd apps/ios && xcodebuild -project Agreements.xcodeproj -destination '$(IOS_DESTINATION)' -derivedDataPath build

help: ## List commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST)

db: ## Start local PostgreSQL
	docker compose up -d --wait postgres

db-stop: ## Stop local PostgreSQL, keeping its data
	docker compose stop postgres

migrate: ## Apply migrations
	cd services/api && go run ./cmd/migrate up

migrate-status: ## Show migration status
	cd services/api && go run ./cmd/migrate status

api: ## Run the API on 127.0.0.1:18080
	cd services/api && go run ./cmd/api

api-generate: ## Regenerate Go code from api/openapi.yaml
	cd services/api && go generate ./internal/apigen

api-check: ## Format, generated-code drift, vet, test and build for the API
	@cd services/api && test -z "$$(gofmt -l .)" || { echo "Go files need gofmt"; exit 1; }
	@cd services/api && before=$$(cksum < internal/apigen/api.gen.go) && go generate ./internal/apigen && \
		test "$$before" = "$$(cksum < internal/apigen/api.gen.go)" || { echo "generated code was stale"; exit 1; }
	cd services/api && go vet ./...
	cd services/api && go test -race ./...
	cd services/api && go build ./...

web: ## Build and run the web/PWA client on 127.0.0.1:3000
	pnpm --filter @agreements/web build
	pnpm --filter @agreements/web start

web-check: ## Generated-client drift, types, lint, tests and build for web
	@before=$$(cksum < packages/api-client/src/api.gen.ts) && pnpm generate && \
		test "$$before" = "$$(cksum < packages/api-client/src/api.gen.ts)" || { echo "generated client was stale"; exit 1; }
	pnpm run check

ios-generate: ## Regenerate the Swift client from api/openapi.yaml
	swift run --package-path tools/openapi-swift swift-openapi-generator generate api/openapi.yaml \
		--config tools/openapi-swift/config.yaml --output-directory apps/ios/Sources/Generated

ios-project: ## Generate the Xcode project
	cd apps/ios && xcodegen generate

ios-check: ios-generate ios-project ## Generated-client drift, build and unit tests for iOS
	git diff --exit-code -- apps/ios/Sources/Generated
	$(IOS_XCODEBUILD) -scheme Agreements test

ios-live-test: ios-project ## iOS end-to-end test (needs: make db migrate api)
	$(IOS_XCODEBUILD) -scheme AgreementsLive test

android-check: ## Build, unit tests, lint and minified release build for Android
	$(ANDROID_GRADLE) :app:assembleDebug :app:testDebugUnitTest :app:lintDebug :app:assembleRelease

android-live-test: ## Android end-to-end test on an emulator (needs: make db migrate api)
	$(ANDROID_GRADLE) :app:connectedDebugAndroidTest

score-check: ## Score design B invariant: disputes never move a score
	python3 -I tools/scoring-simulation/test_invariant.py
