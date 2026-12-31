# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
# All Rights Reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License"); you may
# not use this file except in compliance with the License. You may obtain
# a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

include $(CURDIR)/versions.mk

DIST ?= dist
PACK_DIR := packaging
STAGE := .package-stage
RUN_NAME := ix-container-toolkit-$(VERSION)_$(ARCH).run

.PHONY: all
all: binaries

.PHONY: binaries
binaries:
	mkdir -p $(BUILD_DIR)
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-container-runtime ./cmd/ix-container-runtime
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-container-runtime.cdi ./cmd/ix-container-runtime.cdi
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-container-runtime.legacy ./cmd/ix-container-runtime.legacy
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-ctk ./cmd/ix-ctk
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-cdi-hook ./cmd/ix-cdi-hook
	GOTOOLCHAIN=go$(GOLANG_VERSION) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o $(BUILD_DIR)/ix-ctk-installer ./cmd/ix-ctk-installer

.PHONY: install
install:
	mkdir -p /var/log/iluvatarcorex/ix-container-toolkit/
	install -Dm755 $(BUILD_DIR)/ix-container-runtime /usr/local/bin/ix-container-runtime
	install -Dm755 $(BUILD_DIR)/ix-container-runtime.cdi /usr/local/bin/ix-container-runtime.cdi
	install -Dm755 $(BUILD_DIR)/ix-container-runtime.legacy /usr/local/bin/ix-container-runtime.legacy
	install -Dm755 $(BUILD_DIR)/ix-ctk /usr/local/bin/ix-ctk
	install -Dm755 $(BUILD_DIR)/ix-cdi-hook /usr/local/bin/ix-cdi-hook
	install -Dm644 etc/config.toml /etc/ix-container-runtime/config.toml

.PHONY: uninstall
uninstall:
	rm -rf /var/log/iluvatarcorex/ix-container-toolkit/
	rm -f /usr/local/bin/ix-container-runtime
	rm -f /usr/local/bin/ix-container-runtime.cdi
	rm -f /usr/local/bin/ix-container-runtime.legacy
	rm -f /usr/local/bin/ix-ctk
	rm -f /usr/local/bin/ix-cdi-hook
	rm -f /etc/ix-container-runtime/config.toml
	rmdir /etc/ix-container-runtime 2>/dev/null || true

.PHONY: image
image: binaries
	$(DOCKER) build \
		-t $(IMG) \
		--build-arg VERSION=$(VERSION) \
		-f deployments/container/Dockerfile \
		.

.PHONY: test
test:
	go test ./...

.PHONY: clean
clean:
	rm -rf $(BUILD_DIR) $(DIST) $(STAGE)

# Package existing binaries from `make all`. Does not rebuild (CI compiles in
# create_env, then packages on the host where makeself is available).
.PHONY: package
package:
	@test -n "$(VERSION)" || { echo "error: VERSION is empty; set VERSION= or define it in versions.mk" >&2; exit 1; }
	@test -x $(BUILD_DIR)/ix-ctk -a -x $(BUILD_DIR)/ix-container-runtime -a -x $(BUILD_DIR)/ix-container-runtime.cdi -a -x $(BUILD_DIR)/ix-container-runtime.legacy -a -x $(BUILD_DIR)/ix-cdi-hook || { \
		echo "error: missing toolkit binaries in $(BUILD_DIR); run make all first" >&2; \
		exit 1; }
	@test -f etc/config.toml || { echo "error: missing etc/config.toml" >&2; exit 1; }
	@command -v makeself >/dev/null 2>&1 || { echo "error: makeself not found" >&2; exit 1; }
	rm -rf "$(STAGE)"
	mkdir -p "$(STAGE)/bin" "$(STAGE)/etc" "$(DIST)"
	cp -f $(BUILD_DIR)/ix-ctk $(BUILD_DIR)/ix-container-runtime $(BUILD_DIR)/ix-container-runtime.cdi $(BUILD_DIR)/ix-container-runtime.legacy $(BUILD_DIR)/ix-cdi-hook "$(STAGE)/bin/"
	cp -f etc/config.toml "$(STAGE)/etc/"
	cp -f "$(PACK_DIR)/pkg_installer.sh" "$(STAGE)/"
	sed 's/^PROJ_VERSION=.*/PROJ_VERSION="$(VERSION)"/' "$(PACK_DIR)/container_toolkit.sh" > "$(STAGE)/container_toolkit.sh"
	chmod +x "$(STAGE)/pkg_installer.sh" "$(STAGE)/container_toolkit.sh" "$(STAGE)/bin/"*
	rm -f "$(DIST)/$(RUN_NAME)"
	makeself \
		--help-header "$(PACK_DIR)/container_toolkit.txt" \
		"$(STAGE)" \
		"$(DIST)/$(RUN_NAME)" \
		"IX Container Toolkit" \
		./pkg_installer.sh
	@chmod +x "$(PACK_DIR)/patch_run_forward_args.sh"
	@"$(PACK_DIR)/patch_run_forward_args.sh" "$(DIST)/$(RUN_NAME)"
	@test -f "$(DIST)/$(RUN_NAME)"
	@echo "packaged $(DIST)/$(RUN_NAME)"
