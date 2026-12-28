# yap-man Makefile.
#
# Every binary is static (CGO_ENABLED=0), so one file runs on any Linux distro
# with the same processor type. Do not add a dependency that needs cgo.

export CGO_ENABLED := 0

VERSION ?= dev
LDFLAGS := -s -w -X github.com/BenjaminBenetti/yap-man/internal/version.Version=$(VERSION)
DIST    ?= dist
ARCHES  := amd64 arm64
ECHO    := $(CURDIR)/$(DIST)/echo

.PHONY: build echo extension test lint check-static desktop desktop-stop

## build: one static binary per processor type, in dist/.
build:
	@for arch in $(ARCHES); do \
		GOOS=linux GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' \
			-o $(DIST)/yap-man-linux-$$arch ./cmd/yap-man || exit 1; \
	done

## echo: yap-echo, which takes what the computer plays out of the microphone, and its
## models. It is C++, which zig compiles for each processor type: see the folder echo.
echo:
	@for target in amd64:x86_64 arm64:aarch64; do \
		build=$(ECHO)/build-$${target%:*}; \
		[ -f $$build/build.ninja ] || cmake -G Ninja -S echo -B $$build --log-level=WARNING \
			--toolchain $(CURDIR)/echo/zig.cmake -DYAP_TARGET=$${target#*:}-linux-musl \
			-DFETCHCONTENT_BASE_DIR=$(ECHO)/source -DYAP_MODELS=$(ECHO) || exit 1; \
		ninja --quiet -C $$build yap-echo || exit 1; \
		cp $$build/yap-echo $(ECHO)/yap-echo-linux-$${target%:*}; \
	done
	@cp $(ECHO)/source/localvqe-src/LICENSE $(ECHO)/LICENSE-LocalVQE
	@cp $(ECHO)/source/localvqe-src/ggml/vendor/ggml/LICENSE $(ECHO)/LICENSE-ggml

## extension: the GNOME extension with the programs in it, ready to install.
extension: build echo
	@rm -rf $(DIST)/extension $(DIST)/yap-man-gnome-extension.zip
	@cp -R extension/src $(DIST)/extension
	@cp $(ARCHES:%=$(DIST)/yap-man-linux-%) $(DIST)/extension/bin/
	@mkdir $(DIST)/extension/echo
	@cp $(ARCHES:%=$(ECHO)/yap-echo-linux-%) $(ECHO)/*.gguf $(ECHO)/LICENSE-* $(DIST)/extension/echo/
	@# GNOME does not allow a dash in the name of a version.
	@jq --arg version '$(subst -, ,$(VERSION))' '."version-name" = $$version' \
		extension/src/metadata.json > $(DIST)/extension/metadata.json
	@cd $(DIST)/extension && zip -qrX ../yap-man-gnome-extension.zip .

## test: lint, then the unit tests.
test: lint
	go test ./...
	node --test $(wildcard extension/test/*/*.test.js)

lint:
	golangci-lint run ./...
	shellcheck install.sh extension/src/bin/yap-man testdesktop/session/*.sh testdesktop/session/bin/*
	@jq -e --arg gnome "$$(sed -n 's/^readonly GNOME=//p' install.sh)" '."shell-version" == [$$gnome]' \
		extension/src/metadata.json > /dev/null || { echo "install.sh and metadata.json name other versions of GNOME"; exit 1; }

## check-static: fail if a built binary depends on the system's libraries.
check-static:
	@for program in $(ARCHES:%=$(DIST)/yap-man-linux-%) $(wildcard $(ECHO)/yap-echo-linux-*); do \
		file $$program | grep -q 'statically linked' \
			|| { echo "$$program is not static"; exit 1; }; \
	done; echo "all binaries are static"

## desktop: build yap-man and (re)start it in the test desktop, a GNOME on a web page.
desktop: extension
	@go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/yap-server ./cmd/yap-server
	@testdesktop/session/desktop.sh start

desktop-stop:
	@testdesktop/session/desktop.sh stop
