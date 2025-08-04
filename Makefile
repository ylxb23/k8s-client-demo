# 定义变量
MODULE_NAME := demo
GO := go
BUILD_DIR := ./.build
BIN_NAME := $(BUILD_DIR)/$(MODULE_NAME)

# 默认目标
all: build

# 构建目标
build: 
	@mkdir -p $(BUILD_DIR)
	@$(GO) build -o $(BIN_NAME) .
	@echo "Build completed: $(BIN_NAME)"

# 清理目标
clean:
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)

# 运行目标
run: 
	@echo "Running application..."
	@$(BIN_NAME)

# 测试目标
test:
	@echo "Running tests..."
	@$(GO) test ./...	

.PHONY: all build clean run test