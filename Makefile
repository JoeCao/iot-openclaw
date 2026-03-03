.PHONY: build clean release build-all help

APP_NAME=iot-openclaw
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
DIST_DIR=dist

# 默认目标
all: build

# 编译当前平台
build:
	@echo "Building $(APP_NAME) for current platform..."
	go build -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)" -o $(APP_NAME) main.go
	@echo "✅ Build complete: $(APP_NAME)"

# 清理构建产物
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(DIST_DIR) $(APP_NAME)
	@echo "✅ Clean complete"

# 使用 build.sh 脚本打包所有平台（推荐）
build-all:
	@echo "Running build.sh script..."
	@bash build.sh

# 打包所有平台的发布版本（Makefile 原生方式）
release: clean
	@echo "Building release packages for all platforms..."
	@mkdir -p $(DIST_DIR)

	# macOS ARM64
	@echo "📦 Building macOS ARM64..."
	@mkdir -p $(DIST_DIR)/$(APP_NAME)-macos-arm64
	GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)" \
		-o $(DIST_DIR)/$(APP_NAME)-macos-arm64/$(APP_NAME) main.go
	cp config.yaml.example $(DIST_DIR)/$(APP_NAME)-macos-arm64/config.yaml
	cp .env.example $(DIST_DIR)/$(APP_NAME)-macos-arm64/.env.example
	cp README.md $(DIST_DIR)/$(APP_NAME)-macos-arm64/
	cd $(DIST_DIR) && tar -czf $(APP_NAME)-macos-arm64.tar.gz $(APP_NAME)-macos-arm64
	rm -rf $(DIST_DIR)/$(APP_NAME)-macos-arm64

	# Windows AMD64
	@echo "📦 Building Windows AMD64..."
	@mkdir -p $(DIST_DIR)/$(APP_NAME)-windows-amd64
	GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)" \
		-o $(DIST_DIR)/$(APP_NAME)-windows-amd64/$(APP_NAME).exe main.go
	cp config.yaml.example $(DIST_DIR)/$(APP_NAME)-windows-amd64/config.yaml
	cp .env.example $(DIST_DIR)/$(APP_NAME)-windows-amd64/.env.example
	cp README.md $(DIST_DIR)/$(APP_NAME)-windows-amd64/
	cd $(DIST_DIR) && zip -r $(APP_NAME)-windows-amd64.zip $(APP_NAME)-windows-amd64
	rm -rf $(DIST_DIR)/$(APP_NAME)-windows-amd64

	# Linux AMD64
	@echo "📦 Building Linux AMD64..."
	@mkdir -p $(DIST_DIR)/$(APP_NAME)-linux-amd64
	GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)" \
		-o $(DIST_DIR)/$(APP_NAME)-linux-amd64/$(APP_NAME) main.go
	cp config.yaml.example $(DIST_DIR)/$(APP_NAME)-linux-amd64/config.yaml
	cp .env.example $(DIST_DIR)/$(APP_NAME)-linux-amd64/.env.example
	cp README.md $(DIST_DIR)/$(APP_NAME)-linux-amd64/
	cd $(DIST_DIR) && tar -czf $(APP_NAME)-linux-amd64.tar.gz $(APP_NAME)-linux-amd64
	rm -rf $(DIST_DIR)/$(APP_NAME)-linux-amd64

	@echo "✅ Release packages created in $(DIST_DIR)/"
	@ls -lh $(DIST_DIR)/

# 运行应用
run:
	@echo "Running $(APP_NAME)..."
	go run main.go

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download
	@echo "✅ Dependencies installed"

# 帮助信息
help:
	@echo "Available targets:"
	@echo "  make build      - Build for current platform"
	@echo "  make build-all  - Build release packages using build.sh (recommended)"
	@echo "  make release    - Build release packages using Makefile"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make run        - Run the application"
	@echo "  make deps       - Install dependencies"
	@echo "  make help       - Show this help message"
