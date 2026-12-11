APP_NAME    := Lark
CONFIG_FILE := mygo.config.ts
BUILD_DIR   := build
APP_BUNDLE  := $(BUILD_DIR)/$(APP_NAME).app
INSTALL_DIR := /Applications
ICON_PATH   := resources/icon.png

CURRENT_VERSION := $(shell sed -nE 's/^[[:space:]]*version:[[:space:]]*"([^"]+)".*/\1/p' $(CONFIG_FILE) | head -n 1)
VER             := $(patsubst v%,%,$(v))

.PHONY: help version dev run build open install uninstall release test test-v vet fmt tidy check icon clean

.DEFAULT_GOAL := help

help: ## 显示可用命令说明
	@echo "$(APP_NAME) (v$(CURRENT_VERSION))"
	@echo ""
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

version: ## 查看当前版本，或更新版本（用法: make version 或 make version v=0.1.1）
	@if [ -z "$(VER)" ]; then \
		echo "$(CURRENT_VERSION)"; \
	else \
		sed -i '' -E 's/^([[:space:]]*version:[[:space:]]*")[^"]+(")/\1$(VER)\2/' "$(CONFIG_FILE)"; \
		echo "Version updated: $(CURRENT_VERSION) -> $(VER)"; \
	fi

dev: ## 开发模式直接运行
	go run .

run: dev ## dev 的别名

build: ## 使用 MyGo 打包 macOS .app
	go tool mygo build

open: build ## 打包并直接打开 build/Lark.app
	open "$(APP_BUNDLE)"

install: build ## 打包并安装到 /Applications/Lark.app
	@pkill -x "$(APP_NAME)" 2>/dev/null || true
	@rm -rf "$(INSTALL_DIR)/$(APP_NAME).app"
	@cp -R "$(APP_BUNDLE)" "$(INSTALL_DIR)/"
	@echo "Installed $(APP_NAME) v$(CURRENT_VERSION) to $(INSTALL_DIR)/$(APP_NAME).app"

uninstall: ## 从 /Applications 卸载 Lark.app
	@pkill -x "$(APP_NAME)" 2>/dev/null || true
	@rm -rf "$(INSTALL_DIR)/$(APP_NAME).app"
	@echo "Uninstalled $(INSTALL_DIR)/$(APP_NAME).app"

release: ## 发布新版本：更新版本号、检查、打包 zip、提交并打 tag（用法: make release v=0.0.1 [PUSH=1]）
	@test -n "$(VER)" || (echo "Usage: make release v=0.0.1 [PUSH=1]" && exit 1)
	@if git rev-parse "v$(VER)" >/dev/null 2>&1; then \
		echo "Error: git tag v$(VER) already exists"; \
		exit 1; \
	fi
	@$(MAKE) version v="$(VER)"
	@$(MAKE) check
	@$(MAKE) build
	@mkdir -p "$(BUILD_DIR)"
	@ditto -c -k --sequesterRsrc --keepParent "$(APP_BUNDLE)" "$(BUILD_DIR)/$(APP_NAME)-v$(VER)-macos.zip"
	@git add "$(CONFIG_FILE)"
	@if ! git diff --cached --quiet; then \
		git commit -m "chore: release v$(VER)"; \
	fi
	@git tag -a "v$(VER)" -m "Release v$(VER)"
	@echo "Released v$(VER): $(BUILD_DIR)/$(APP_NAME)-v$(VER)-macos.zip"
	@if [ "$(PUSH)" = "1" ]; then \
		git push && git push origin "v$(VER)"; \
	fi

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

icon: ## 将指定图片转为 PNG 并生成 macOS .icns 图标（用法: make icon SRC=icon.jpeg）
	@test -n "$(SRC)" || (echo "Usage: make icon SRC=/path/to/image.jpg" && exit 1)
	sips -s format png -z 1024 1024 "$(SRC)" --out "$(ICON_PATH)"
	bash scripts/make-icns.sh "$(ICON_PATH)" "resources/icon.icns"

clean: ## 清理 build 构建产物
	rm -rf "$(BUILD_DIR)"
