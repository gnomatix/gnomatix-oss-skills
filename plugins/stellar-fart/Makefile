PLUGIN_NAME := stellar-fart
GO := $(shell command -v go >/dev/null 2>&1 && command -v go || echo "mise exec go@1.27.4 -- go")
GOOS_HOST := $(shell $(GO) env GOOS)
GOARCH_HOST := $(shell $(GO) env GOARCH)
EXE_HOST := $(if $(filter windows,$(GOOS_HOST)),.exe,)
BIN_DIR := ./hooks/bin
BIN := $(BIN_DIR)/$(PLUGIN_NAME)-$(GOOS_HOST)-$(GOARCH_HOST)$(EXE_HOST)
DATA_DIR ?= $(HOME)/.gnox/$(PLUGIN_NAME)
MIRROR_DIR ?= $(HOME)/.cache/gemini-self-indictment
ADDR ?= 127.0.0.1:18477

.PHONY: build build-all fmt test verify doctor daemon-start install-agy install-claude whisper-static clean

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/stellar-fart

build-all:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-darwin-amd64 ./cmd/stellar-fart
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-darwin-arm64 ./cmd/stellar-fart
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-linux-amd64 ./cmd/stellar-fart
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-linux-arm64 ./cmd/stellar-fart
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-windows-amd64.exe ./cmd/stellar-fart
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(PLUGIN_NAME)-windows-arm64.exe ./cmd/stellar-fart

fmt:
	$(GO) fmt ./...

test:
	$(GO) test -v -race ./...

doctor: build
	$(BIN) doctor --data-dir "$(DATA_DIR)"

verify: build
	$(BIN) self-verify --data-dir "$(DATA_DIR)/verify-run"

daemon-start: build
	$(BIN) daemon --addr "$(ADDR)" --data-dir "$(DATA_DIR)" --mirror-audio-dir "$(MIRROR_DIR)"

install-agy: build
	@mkdir -p "$(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)/hooks/bin"
	rsync -a --exclude '.git' --exclude 'verify-run' ./ "$(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)/"
	cp -f "$(BIN)" "$(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)/hooks/bin/$(PLUGIN_NAME)$(EXE_HOST)"
	cp -f platforms/antigravity/plugin.json "$(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)/plugin.json"
	cp -f platforms/antigravity/hooks.json "$(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)/hooks.json"
	@echo "Installed Antigravity plugin at $(HOME)/.gemini/config/plugins/$(PLUGIN_NAME)"

install-claude: build
	@mkdir -p "$(HOME)/.claude/plugins/$(PLUGIN_NAME)"
	rsync -a --exclude '.git' --exclude 'verify-run' ./ "$(HOME)/.claude/plugins/$(PLUGIN_NAME)/"
	@echo "Installed Claude plugin at $(HOME)/.claude/plugins/$(PLUGIN_NAME)"

whisper-static:
	@echo "Build statically linked whisper-cli + precompiled default.metallib into $(HOME)/.local/bin:"
	@echo "  cmake -B build -DCMAKE_BUILD_TYPE=Release -DCMAKE_C_COMPILER=/usr/bin/clang -DCMAKE_CXX_COMPILER=/usr/bin/clang++ -DBUILD_SHARED_LIBS=OFF -DGGML_METAL=ON -DGGML_METAL_EMBED_LIBRARY=OFF -DWHISPER_BUILD_TESTS=OFF -DWHISPER_BUILD_EXAMPLES=ON"
	@echo "  cmake --build build --target ggml-metal-lib whisper-cli -j 6"
	@echo "  cp build/bin/whisper-cli build/bin/default.metallib $(HOME)/.local/bin/"

clean:
	rm -f $(BIN_DIR)/$(PLUGIN_NAME)-*
