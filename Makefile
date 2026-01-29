# local-sync-cli Makefile

BINARY_NAME := local-sync
CMD_PATH := ./cmd/local-sync

# バージョン情報（gitタグから取得、なければdev）
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u '+%Y-%m-%d_%H:%M:%S')

# ビルドフラグ
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

.PHONY: all build clean install test release tag help

# デフォルトターゲット
all: build

# ビルド（バージョン埋め込み）
build:
	@echo "Building $(BINARY_NAME) $(VERSION)..."
	go build $(LDFLAGS) -o $(BINARY_NAME) $(CMD_PATH)
	@echo "Done: ./$(BINARY_NAME)"

# クリーンビルド
clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	go clean

# ローカルインストール（$GOPATH/bin）
install:
	@echo "Installing $(BINARY_NAME) $(VERSION)..."
	go install $(LDFLAGS) $(CMD_PATH)
	@echo "Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

# テスト実行
test:
	go test -v ./...

# バージョン確認
version:
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Build Date: $(BUILD_DATE)"

# 新しいバージョンをタグ付け（使用例: make tag v=v1.0.0）
tag:
ifndef v
	@echo "Usage: make tag v=v1.0.0"
	@exit 1
endif
	@echo "Creating tag $(v)..."
	git tag -a $(v) -m "Release $(v)"
	@echo "Tag $(v) created. Push with: git push origin $(v)"

# リリースビルド（クリーン + ビルド）
release: clean build
	@echo "Release build complete: $(BINARY_NAME) $(VERSION)"

# ヘルプ
help:
	@echo "Available targets:"
	@echo "  build    - Build binary with version info"
	@echo "  clean    - Remove binary and clean cache"
	@echo "  install  - Install to GOPATH/bin"
	@echo "  test     - Run tests"
	@echo "  version  - Show version info"
	@echo "  tag      - Create git tag (usage: make tag v=v1.0.0)"
	@echo "  release  - Clean build for release"
	@echo "  help     - Show this help"
