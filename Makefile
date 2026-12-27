# yap-man Makefile.
#
# Every binary is static (CGO_ENABLED=0), so one file runs on any Linux distro
# with the same processor type. Do not add a dependency that needs cgo.

export CGO_ENABLED := 0

VERSION ?= dev
LDFLAGS := -s -w -X github.com/BenjaminBenetti/yap-man/internal/version.Version=$(VERSION)
DIST    ?= dist
ARCHES  := amd64 arm64

.PHONY: build extension test lint check-static desktop desktop-stop

## build: one static binary per processor type, in dist/.
build:
	@for arch in $(ARCHES); do \
		GOOS=linux GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' \
			-o $(DIST)/yap-man-linux-$$arch ./cmd/yap-man || exit 1; \
	done

## extension: the GNOME extension with the programs in it, ready to install.
extension: build
	@rm -rf $(DIST)/extension $(DIST)/yap-man-gnome-extension.zip
	@cp -R extension/src $(DIST)/extension
	@cp $(ARCHES:%=$(DIST)/yap-man-linux-%) $(DIST)/extension/bin/
	@# GNOME does not allow a dash in the name of a version.
	@jq --arg version '$(subst -, ,$(VERSION))' '."version-name" = $$version' \
		extension/src/metadata.json > $(DIST)/extension/metadata.json
	@cd $(DIST)/extension && zip -qrX ../yap-man-gnome-extension.zip .

## test: lint, then the unit tests.
test: lint
	go test ./...

lint:
	golangci-lint run ./...
	shellcheck extension/src/bin/yap-man testdesktop/session/*.sh testdesktop/session/bin/*

## check-static: fail if a built binary depends on the system's libraries.
check-static:
	@for arch in $(ARCHES); do \
		file $(DIST)/yap-man-linux-$$arch | grep -q 'statically linked' \
			|| { echo "yap-man-linux-$$arch is not static"; exit 1; }; \
	done; echo "all binaries are static"

## desktop: build yap-man and (re)start it in the test desktop, a GNOME on a web page.
desktop: extension
	@go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/yap-server ./cmd/yap-server
	@testdesktop/session/desktop.sh start

desktop-stop:
	@testdesktop/session/desktop.sh stop
