BIN_DIR := bin

SERVER_PKG := ./cmd/server
CLIENT_PKG := ./cmd/client

SERVER_MACOS_ARM64_OUT := $(BIN_DIR)/server-arm64-macos
SERVER_LINUX_X86_64_OUT := $(BIN_DIR)/server-x86_64-linux
SERVER_LINUX_ARM7_OUT := $(BIN_DIR)/server-arm7-linux

CLIENT_MACOS_ARM64_OUT := $(BIN_DIR)/client-arm64-macos
CLIENT_LINUX_X86_64_OUT := $(BIN_DIR)/client-x86_64-linux
CLIENT_LINUX_ARM5_OUT := $(BIN_DIR)/client-arm5-linux
CLIENT_LINUX_ARM7_OUT := $(BIN_DIR)/client-arm7-linux
CLIENT_LINUX_MIPSLE_OUT := $(BIN_DIR)/client-mipsle-linux
CLIENT_WINDOWS_X86_OUT := $(BIN_DIR)/client-x86-windows.exe
CLIENT_WINDOWS_X86_64_OUT := $(BIN_DIR)/client-x86_64-windows.exe

.PHONY: \
	build-all \
	build-server-macos-arm64 \
	build-server-linux-x86_64 \
	build-server-linux-arm \
	build-client-macos-arm64 \
	build-client-linux-x86_64 \
	build-client-linux-arm5 \
	build-client-linux-arm7 \
	build-client-linux-mipsle \
	build-client-windows-x86 \
	build-client-windows-x86_64

build-all: \
	build-server-macos-arm64 \
	build-server-linux-x86_64 \
	build-server-linux-arm7 \
	build-client-macos-arm64 \
	build-client-linux-x86_64 \
	build-client-linux-arm5 \
	build-client-linux-arm7 \
	build-client-linux-mipsle \
	build-client-windows-x86 \
	build-client-windows-x86_64

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

build-server-macos-arm64: | $(BIN_DIR)
	GOOS=darwin GOARCH=arm64 go build -o $(SERVER_MACOS_ARM64_OUT) $(SERVER_PKG)

build-server-linux-x86_64: | $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(SERVER_LINUX_X86_64_OUT) $(SERVER_PKG)

build-server-linux-arm7: | $(BIN_DIR)
	GOOS=linux GOARCH=arm GOARM=7 go build -o $(SERVER_LINUX_ARM7_OUT) $(SERVER_PKG)

build-client-macos-arm64: | $(BIN_DIR)
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(CLIENT_MACOS_ARM64_OUT) $(CLIENT_PKG)

build-client-linux-x86_64: | $(BIN_DIR)
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(CLIENT_LINUX_X86_64_OUT) $(CLIENT_PKG)

build-client-linux-arm5: | $(BIN_DIR)
	GOOS=linux GOARCH=arm GOARM=5 go build -ldflags="-s -w" -o $(CLIENT_LINUX_ARM5_OUT) $(CLIENT_PKG)

build-client-linux-arm7: | $(BIN_DIR)
	GOOS=linux GOARCH=arm GOARM=7 go build -ldflags="-s -w" -o $(CLIENT_LINUX_ARM7_OUT) $(CLIENT_PKG)

build-client-linux-mipsle: | $(BIN_DIR)
	GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -ldflags="-s -w" -o $(CLIENT_LINUX_MIPSLE_OUT) $(CLIENT_PKG)

build-client-windows-x86: | $(BIN_DIR)
	GOOS=windows GOARCH=386 go build -ldflags="-s -w" -o $(CLIENT_WINDOWS_X86_OUT) $(CLIENT_PKG)

build-client-windows-x86_64: | $(BIN_DIR)
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o $(CLIENT_WINDOWS_X86_64_OUT) $(CLIENT_PKG)
