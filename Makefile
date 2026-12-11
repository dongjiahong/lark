APP_NAME   := Lark
BUILD_DIR  := build
APP_BUNDLE := $(BUILD_DIR)/$(APP_NAME).app
INSTALL_DIR := /Applications
ICON_PATH  := resources/icon.png

.PHONY: help dev run build open install test test-v vet fmt tidy check icon clean

.DEFAULT_GOAL := help

help: ## 显示可用命令说明
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev: ## 开发模式直接运行
	go run .

run: dev ## dev 的别名

build: ## 使用 MyGo 打包 macOS .app
	go tool mygo build

open: build ## 打包并直接打开 build/Lark.app
	open "$(APP_BUNDLE)"

install: build ## 打包并安装到 /Applications/Lark.app
	@rm -rf "$(INSTALL_DIR)/$(APP_NAME).app"
	@cp -R "$(APP_BUNDLE)" "$(INSTALL_DIR)/"
	@echo "Installed to $(INSTALL_DIR)/$(APP_NAME).app"

test: ## 运行全部单元测试
	go test ./...

test-v: ## 运行单元测试（详细输出）
	go test -v ./...

vet: ## 静态检查
	go vet ./...

fmt: ## 格式化所有 Go 代码
	gofmt -w .

tidy: ## 整理 go.mod 与 go.sum
	go mod tidy

check: vet test ## 提交前快速检查（vet + test）

icon: ## 将指定图片转为 1024x1024 PNG 并替换应用图标（用法: make icon SRC=/path/to/img.jpg）
	@test -n "$(SRC)" || (echo "Usage: make icon SRC=/path/to/image.jpg" && exit 1)
	sips -s format png -z 1024 1024 "$(SRC)" --out "$(ICON_PATH)"

clean: ## 清理 build 构建产物
	rm -rf "$(BUILD_DIR)"
