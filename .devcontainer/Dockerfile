# Go toolchain (with gopls, delve and golangci-lint) plus everything needed to build and test
# yap-man: audio, clipboard and D-Bus tools, so desktop features can be tested
# without a desktop.
FROM mcr.microsoft.com/devcontainers/go:2-1.27-trixie

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        # Audio: a virtual microphone, and tools to make and inspect clips
        ffmpeg \
        pipewire \
        pipewire-pulse \
        pulseaudio-utils \
        wireplumber \
        # Desktop services: a private D-Bus and mocks of the desktop portals
        dbus \
        dbus-x11 \
        python3-dbusmock \
        wl-clipboard \
        # Shell tools
        file \
        jq \
        shellcheck \
    && rm -rf /var/lib/apt/lists/*
